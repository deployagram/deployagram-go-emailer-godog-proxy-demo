# Deployagram Go Emailer Demo (godog, Gherkin, Proxy)

The Emailer from `deployagram-go-emailer-gotest-httptest-proxy-demo`, tested with **Godog** (Cucumber for Go). The
scenarios are Gherkin in `features/receive_email.feature`; the step definitions are in `test/support_test.go`.

## What it does

The Emailer accepts `POST /Emailer/email` with a JSON email. It answers `204 No Content` for a valid email, `400` for
malformed JSON, and `405` for any method but POST. See the feature file for the three scenarios.

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The scenarios need Docker, the Deployagram Collector and Proxy images, and the licence files `.env` and `.deployagram`
(kept out of git). Copy them from the Node Emailer demo, which is the same application and user. Licences expire, so
check the date first.

```bash
set -a; source .env; set +a
go test ./test -v
```

## Git history

1. `Add failing Gherkin scenarios for the Emailer`: the feature file and the step definitions, before the application.
2. `Add the Emailer application; the Gherkin scenarios pass`: the application, with the steps calling it directly.
3. `Instrument the Emailer tests with Deployagram`: the scenarios go through the Proxy. `gotest.Main` starts the Collector
   and Proxy, and `deployagram-go/godog`'s `Instrument` posts the routing before each scenario and marks each scenario's
   end as `ReceiveEmailFeatures.<scenario name>`.

## Known limits

* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
