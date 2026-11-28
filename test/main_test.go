package emailer_test

import (
	"os"
	"testing"

	"github.com/deployagram/deployagram-go/gotest"
)

// TestMain starts the Collector and Proxy once for the package, and stops them after the scenarios.
func TestMain(m *testing.M) {
	os.Exit(gotest.Main(m))
}
