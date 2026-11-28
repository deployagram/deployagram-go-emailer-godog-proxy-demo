package emailer_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/deployagram/deployagram-go-emailer-godog-proxy-demo/emailer"
	"github.com/deployagram/deployagram-go/core"
	godogdeployagram "github.com/deployagram/deployagram-go/godog"
	"github.com/deployagram/deployagram-go/gotest"
)

// proxyConfig routes ORG_ctm_01m33xaqvq0975h46w6bb18098:DontForget -> Emailer through the Proxy, which reaches the Emailer on the host.
var proxyConfig = core.Route("ORG_ctm_01m33xaqvq0975h46w6bb18098:DontForget", "Emailer", "Emailer/email", "http://host.docker.internal:8080/Emailer/email")

const emailPath = "/Emailer/email"

const validEmailJSON = `{
  "email": "eddie@eddie.com",
  "subject": "Test email subject in here",
  "body": "Simple text email body"
}`

const malformedEmailJSON = `{"email": "eddie@eddie.com"`

// TestEmailerFeatures runs the Gherkin scenarios in features/.
func TestEmailerFeatures(t *testing.T) {
	suite := godog.TestSuite{
		Name:                "emailer",
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../features"},
			Strict:   true,
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("the Emailer feature scenarios failed")
	}
}

// emailerScenario is the state of one scenario: the running Emailer and the last response.
type emailerScenario struct {
	app      *emailer.Application
	baseURL  string
	response *http.Response
}

func initializeScenario(sc *godog.ScenarioContext) {
	s := &emailerScenario{}
	godogdeployagram.Instrument(sc, godogdeployagram.Config{
		Name:        "ReceiveEmailFeatures",
		ProxyConfig: func() map[string]string { return proxyConfig },
	})
	sc.Step(`^the Emailer is running$`, s.theEmailerIsRunning)
	sc.Step(`^an email is posted with the subject "([^"]*)"$`, s.anEmailIsPosted)
	sc.Step(`^malformed JSON is posted$`, s.malformedJSONIsPosted)
	sc.Step(`^the email path is requested with GET$`, s.theEmailPathIsRequestedWithGET)
	sc.Step(`^the response is (\d+)$`, s.theResponseIs)
	sc.Step(`^the response is JSON$`, s.theResponseIsJSON)
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if s.app != nil {
			return ctx, s.app.Stop()
		}
		return ctx, nil
	})
}

func (s *emailerScenario) theEmailerIsRunning() error {
	s.app = emailer.New(":8080")
	s.baseURL = gotest.Environment().ProxyURL
	return s.app.Start()
}

func (s *emailerScenario) anEmailIsPosted(subject string) error {
	body := strings.Replace(validEmailJSON, "Test email subject in here", subject, 1)
	return s.post(body)
}

func (s *emailerScenario) malformedJSONIsPosted() error {
	return s.post(malformedEmailJSON)
}

func (s *emailerScenario) theEmailPathIsRequestedWithGET() error {
	req, err := http.NewRequest(http.MethodGet, s.baseURL+emailPath, nil)
	if err != nil {
		return err
	}
	return s.send(req)
}

func (s *emailerScenario) theResponseIs(status int) error {
	if s.response.StatusCode != status {
		return fmt.Errorf("expected %d, got %d", status, s.response.StatusCode)
	}
	return nil
}

func (s *emailerScenario) theResponseIsJSON() error {
	if !strings.Contains(s.response.Header.Get("Content-Type"), "application/json") {
		return fmt.Errorf("expected a JSON content type, got %q", s.response.Header.Get("Content-Type"))
	}
	return nil
}

func (s *emailerScenario) post(body string) error {
	req, err := http.NewRequest(http.MethodPost, s.baseURL+emailPath, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	return s.send(req)
}

func (s *emailerScenario) send(req *http.Request) error {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	s.response = resp
	return nil
}
