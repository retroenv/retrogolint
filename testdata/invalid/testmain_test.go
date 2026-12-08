package invalid

import (
	"os"
	"testing"
)

// TestMain runs hidden code for all tests of the package.
func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
