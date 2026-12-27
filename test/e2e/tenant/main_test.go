//go:build e2e

package tenant_test

import (
	"os"
	"testing"

	"github.com/wavexzore/clavis/internal/testutil"
	"github.com/wavexzore/clavis/test/e2e/harness"
)

var suite *testutil.TestSuite

func TestMain(m *testing.M) {
	os.Exit(harness.RunPackage(m, "tenant", func(ts *testutil.TestSuite) { suite = ts }))
}
