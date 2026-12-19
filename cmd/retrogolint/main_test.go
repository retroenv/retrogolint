package main

import (
	"os"
	"testing"

	"github.com/retroenv/retrogolib/assert"
)

func TestExitCodes(t *testing.T) {
	t.Chdir(t.TempDir())
	original := os.Args
	t.Cleanup(func() {
		os.Args = original
	})
	os.Args = []string{"retrogolint", "-rules=logging-capitalization", "input.go"}
	for code, source := range []string{"package sample", "package sample\nfunc f(){logger.Info(\"lowercase\")}", "package"} {
		assert.NoError(t, os.WriteFile("input.go", []byte(source), 0600))
		assert.Equal(t, code, exitCode(run()))
	}
	os.Args = []string{"retrogolint", "-unknown"}
	assert.Equal(t, 2, exitCode(run()))
}
