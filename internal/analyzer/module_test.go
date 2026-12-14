package analyzer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/retroenv/retrogolib/assert"
	"github.com/retroenv/retrogolint/internal/linterconfig"
	"github.com/retroenv/retrogolint/internal/rules"
)

func TestAnalyzeFiles_ModuleRuleReadsUnselectedFiles(t *testing.T) {
	dir := t.TempDir()
	wrapper := writeSource(t, dir, "wrapper.go", `package sample

func forward(v int) { store(v) }

func record(v int) { store(v) }
`)
	writeSource(t, dir, "user.go", `package sample

var hook = forward
`)

	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-forwarding-wrapper"}
	analyzer := New(cfg, rules.NewRegistry())

	violations, err := analyzer.AnalyzeFiles([]string{wrapper})

	assert.NoError(t, err)
	assert.Len(t, violations, 1)
	assert.Equal(t, 5, violations[0].Position.Line)
}

func writeSource(t *testing.T, dir, name, source string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	assert.NoError(t, os.WriteFile(path, []byte(source), 0o600))

	return path
}
