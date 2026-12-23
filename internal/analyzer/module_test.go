package analyzer

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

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

func TestNamedArrayAcrossFiles(t *testing.T) {
	dir := t.TempDir()
	writeSource(t, dir, "names.go", "package sample\ntype Names [2]string")
	file := writeSource(t, dir, "use.go", "package sample\nvar names=Names{first:\"a\",second:\"b\"}\nvar point=Point{X:1,Y:2}")
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-struct-literal-multiline"}
	violations, err := New(cfg, rules.NewRegistry()).AnalyzeFiles([]string{file})
	assert.NoError(t, err)
	assert.Len(t, violations, 1)
	assert.Equal(t, 3, violations[0].Position.Line)
}

func TestLiteralTypesUseActiveBuildFiles(t *testing.T) {
	dir := t.TempDir()
	inactiveOS := "windows"
	if build.Default.GOOS == inactiveOS {
		inactiveOS = "linux"
	}

	writeSource(t, dir, "a_active.go", "//go:build "+build.Default.GOOS+"\n\npackage sample\ntype Names struct { First, Second string }")
	writeSource(t, dir, "z_inactive_"+inactiveOS+".go", "package sample\ntype Names [2]string")
	file := writeSource(t, dir, "use.go", "package sample\nconst (First = iota; Second)\nvar names = Names{First: \"a\", Second: \"b\"}")

	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-struct-literal-multiline"}
	reports, err := New(cfg, rules.NewRegistry()).AnalyzeFiles([]string{file})
	assert.NoError(t, err)
	assert.Len(t, reports, 1)
	assert.Equal(t, 3, reports[0].Position.Line)
}

func TestLoggerWithCustomName(t *testing.T) {
	source := `package demo
import telemetry "github.com/retroenv/retrogolib/app/log"

func run(audit *telemetry.Logger) {
	if audit != nil {
		audit.Info("lowercase")
	}
	trace := telemetry.New()
	trace.Info("lowercase")
	audit.With().Info("lowercase")
}
`
	checkReports(t, "logging-capitalization", source, 3)
	checkReports(t, "logging-nil-check", source, 1)
}

func TestAuditCases(t *testing.T) {
	for _, tc := range []struct {
		rule, source string
		count        int
	}{
		{"logging-capitalization", "tb.Fatal(\"lower\");c.Login(\"name\",\"secret\");Logout(\"user\");logger.Trace(\"lower\");logger.InfoContext(ctx,\"lower\")", 2},
		{"logging-field-casing", "logger.Info(\"Msg\",log.Uint8(\"badKey\",v))", 1},
		{"logging-efficiency", "logger.Info(\"Msg\",log.Duration(\"d\",time.Duration(n)),log.Int(\"m\",min(1,2)))", 0},
		{"assert-usage", "if err!=nil{s.logger.Error(\"failed\")}", 0},
		{"codequality-statement-separation", "loop: for {\nbreak loop\n}\nfinish()", 1},
		{"codequality-statement-separation", "for {\nbreak\n}\nfinish()", 1},
		{"codequality-statement-separation", "work()\nwork()\nwork()\ndone: return", 1},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			checkReports(t, tc.rule, "package demo\nfunc run(){\n"+tc.source+"\n}", tc.count)
		})
	}
}

func TestLocalParameterTypes(t *testing.T) {
	checkReports(t, "codequality-param-priority", "package demo\ntype Context struct{}\ntype Logger struct{}\nfunc Render(w io.Writer,c *Context,l *Logger){}", 0)
}

func TestSourceColumns(t *testing.T) {
	prefix := "func run(x struct{ a int }, "
	checkReports(t, "codequality-func-signature-layout", "package demo\n"+prefix+"\n"+strings.Repeat("v", 122-len(prefix)-len(" int) {"))+" int) {\n}", 0)
	for _, width := range []int{120, 121, 160, 161} {
		for _, tc := range []struct {
			rule, prefix, suffix string
			limit                int
		}{
			{"codequality-func-signature-layout", "func run(x struct{ a int }, ", " int) {", 120},
			{"codequality-range-literal", "func run(){\nfor range []string{\n" + strings.Repeat("\"x\",", 10) + "\"", "\",\n} {}", 120},
			{"codequality-range-literal", "func run(){\nfor range []string{\"x\",\"", "\"} {}", 160},
		} {
			start := strings.LastIndex(tc.prefix, "\n") + 1
			end, _, _ := strings.Cut(tc.suffix, "\n")
			if tc.limit == 120 && width > 121 {
				continue
			}
			padding := width - utf8.RuneCountInString(tc.prefix[start:]+end)
			count := 0
			if width > tc.limit {
				count = 1
			}
			checkReports(t, tc.rule, "package demo\n"+tc.prefix+strings.Repeat("я", padding)+tc.suffix+"\n}", count)
		}
	}
}

func checkReports(t *testing.T, rule, source string, count int) {
	t.Helper()
	name := "sample.go"
	if rule == "assert-usage" {
		name = "sample_test.go"
	}
	file := writeSource(t, t.TempDir(), name, source)
	cfg := linterconfig.DefaultConfig()
	cfg.Severity = "info"
	cfg.Rules = []string{rule}
	reports, err := New(cfg, rules.NewRegistry()).AnalyzeFiles([]string{file})
	assert.NoError(t, err)
	assert.Len(t, reports, count, source)
}
