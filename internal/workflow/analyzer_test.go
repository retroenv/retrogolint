package workflow

import (
	"os"
	"testing"

	"github.com/retroenv/retrogolib/assert"
	"github.com/retroenv/retrogolint/internal/analyzer"
	"github.com/retroenv/retrogolint/internal/linterconfig"
	"github.com/retroenv/retrogolint/internal/rules"
)

func TestAnalyze(t *testing.T) {
	t.Chdir(t.TempDir())
	a := analyzer.New(linterconfig.DefaultConfig(), rules.NewRegistry())
	assert.NoError(t, os.WriteFile("input.go", []byte("package sample"), 0600))
	violations, err := Analyze(a, nil)
	assert.NoError(t, err)
	assert.Len(t, violations, 0)
	assert.NoError(t, os.WriteFile("input.go", []byte("package"), 0600))
	_, err = Analyze(a, []string{"input.go"})
	assert.Error(t, err)
}
