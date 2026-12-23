package valid

import "testing"

// Each test calls its setup explicitly.
func TestExplicitSetup(t *testing.T) {
	setup(t)
}

func setup(t *testing.T) {
	t.Helper()
	t.Setenv("TEST_MODE", "local")
}
