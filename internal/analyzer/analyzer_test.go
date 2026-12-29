package analyzer

import (
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/retroenv/retrogolib/assert"
	"github.com/retroenv/retrogolint/internal/linterconfig"
	"github.com/retroenv/retrogolint/internal/rules"
	"github.com/retroenv/retrogolint/internal/violation"
)

func TestAnalyzer_AnalyzeFiles(t *testing.T) {
	// Create test config
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"logging"}

	// Create analyzer
	registry := rules.NewRegistry()
	a := New(cfg, registry)

	tests := []struct {
		name           string
		files          []string
		wantViolations int
	}{
		{
			name:           "analyze valid file",
			files:          []string{"../../testdata/valid/correct.go"},
			wantViolations: 0,
		},
		{
			name:           "analyze file with violations",
			files:          []string{"../../testdata/invalid/capitalization.go"},
			wantViolations: 3,
		},
		{
			name:           "analyze multiple files",
			files:          []string{"../../testdata/valid/correct.go", "../../testdata/invalid/field_casing.go"},
			wantViolations: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations, err := a.AnalyzeFiles(tt.files)

			assert.NoError(t, err)
			assert.Len(t, violations, tt.wantViolations)
		})
	}
}

// TestAnalyzer_AnalyzeFiles_InvalidFixtures makes sure that each invalid fixture
// continues to cause violations of its target rule.
func TestAnalyzer_AnalyzeFiles_InvalidFixtures(t *testing.T) {
	tests := []struct {
		file           string
		rule           string
		wantViolations int
	}{
		{file: "block_padding.go", rule: "codequality-block-padding", wantViolations: 1},
		{file: "funcorder.go", rule: "codequality-funcorder", wantViolations: 1},
		{file: "func_signature_layout.go", rule: "codequality-func-signature-layout", wantViolations: 1},
		{file: "forwarding_wrapper.go", rule: "codequality-forwarding-wrapper", wantViolations: 1},
		{file: "inline_interface.go", rule: "codequality-inline-interface", wantViolations: 1},
		{file: "param_priority.go", rule: "codequality-param-priority", wantViolations: 1},
		{file: "param_type_combine.go", rule: "codequality-param-type-combine", wantViolations: 1},
		{file: "statement_separation.go", rule: "codequality-statement-separation", wantViolations: 1},
		{file: "switch_case_separation.go", rule: "codequality-switch-case-separation", wantViolations: 1},
		{file: "type_stutter.go", rule: "codequality-type-stutter", wantViolations: 1},
		{file: "func_literal_multiline.go", rule: "codequality-func-literal-multiline", wantViolations: 4},
		{file: "multi_assign.go", rule: "codequality-multi-assign", wantViolations: 1},
		{file: "range_literal.go", rule: "codequality-range-literal", wantViolations: 1},
		{file: "interface_multiline.go", rule: "codequality-interface-multiline", wantViolations: 1},
		{file: "nested_literal.go", rule: "codequality-struct-literal-multiline", wantViolations: 1},
		{file: "zero_value.go", rule: "logging-zero-value", wantViolations: 1},
		{file: "map_literal_multiline.go", rule: "codequality-struct-literal-multiline", wantViolations: 3},
		{file: "assert_equal_len_test.go", rule: "assert-usage", wantViolations: 3},
		{file: "assert_usage_test.go", rule: "assert-usage", wantViolations: 13},
		{file: "capitalization.go", rule: "logging-capitalization", wantViolations: 3},
		{file: "efficiency.go", rule: "logging-efficiency", wantViolations: 1},
		{file: "field_casing.go", rule: "logging-field-casing", wantViolations: 3},
		{file: "hex_formatting.go", rule: "logging-hex-formatting", wantViolations: 2},
		{file: "method_calls.go", rule: "logging-method-calls", wantViolations: 1},
		{file: "nil_check.go", rule: "logging-nil-check", wantViolations: 3},
		{file: "set_projection.go", rule: "collections-set-projection", wantViolations: 3},
		{file: "testmain_test.go", rule: "testing-testmain", wantViolations: 1},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			cfg := linterconfig.DefaultConfig()
			cfg.Severity = "info"
			cfg.Rules = []string{tt.rule}
			a := New(cfg, rules.NewRegistry())

			violations, err := a.AnalyzeFiles([]string{filepath.Join("../../testdata/invalid", tt.file)})

			assert.NoError(t, err)
			assert.Len(t, violations, tt.wantViolations)
		})
	}
}

// TestAnalyzer_AnalyzePackages_ValidFixtures makes sure that the valid fixtures
// cause no violations of any rule.
func TestAnalyzer_AnalyzePackages_ValidFixtures(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Severity = "info"
	a := New(cfg, rules.NewRegistry())

	files, err := a.expandPath("../../testdata/valid")
	assert.NoError(t, err)
	assert.True(t, len(files) > 0)

	violations, err := a.AnalyzeFiles(files)

	assert.NoError(t, err)
	assert.Len(t, violations, 0)
}

func TestAnalyzer_AnalyzePackages_SkipsDuplicateFiles(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"logging-capitalization"}
	a := New(cfg, rules.NewRegistry())

	violations, err := a.AnalyzePackages([]string{
		"../../testdata/invalid/capitalization.go",
		"../../testdata/invalid",
		"../../testdata/invalid/...",
		"../../testdata/invalid/./capitalization.go",
	})

	assert.NoError(t, err)
	assert.Len(t, violations, 3)
}

func TestAnalyzer_FindSourceFiles_WalksRoot(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"sub/visible.go", ".hidden/hidden.go"} {
		path := filepath.Join(root, name)
		assert.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
		assert.NoError(t, os.WriteFile(path, []byte("package fixture\n"), 0644))
	}

	a := New(linterconfig.DefaultConfig(), rules.NewRegistry())

	// A parent directory root must not be skipped as a hidden directory.
	parent := filepath.Join(root, "sub") + string(filepath.Separator) + ".."
	files, err := a.findSourceFiles(parent)
	assert.NoError(t, err)
	assert.Len(t, files, 1)
	if len(files) == 1 {
		assert.Equal(t, "visible.go", filepath.Base(files[0]))
	}

	// A hidden directory that the caller names as the root is analyzed.
	files, err = a.findSourceFiles(filepath.Join(root, ".hidden"))
	assert.NoError(t, err)
	assert.Len(t, files, 1)
}

func TestAnalyzer_AnalyzeFiles_MultiAssign(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-multi-assign"}
	a := New(cfg, rules.NewRegistry())

	invalid, err := a.AnalyzeFiles([]string{"../../testdata/invalid/multi_assign.go"})
	assert.NoError(t, err)
	assert.Len(t, invalid, 1)
	if len(invalid) > 0 {
		assert.Equal(t, "codequality-multi-assign", invalid[0].Rule)
		assert.Equal(t, 9, invalid[0].Position.Line)
		assert.Equal(t, 2, invalid[0].Position.Column)
	}

	valid, err := a.AnalyzeFiles([]string{"../../testdata/valid/multi_assign.go"})
	assert.NoError(t, err)
	assert.Len(t, valid, 0)
}

func TestAnalyzer_AnalyzeFiles_InterfaceMultiline(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-interface-multiline"}
	a := New(cfg, rules.NewRegistry())

	invalid, err := a.AnalyzeFiles([]string{"../../testdata/invalid/interface_multiline.go"})
	assert.NoError(t, err)
	assert.Len(t, invalid, 1)
	if len(invalid) > 0 {
		assert.Equal(t, "codequality-interface-multiline", invalid[0].Rule)
		assert.Equal(t, 7, invalid[0].Position.Line)
	}

	valid, err := a.AnalyzeFiles([]string{"../../testdata/valid/interface_multiline.go"})
	assert.NoError(t, err)
	assert.Len(t, valid, 0)
}

func TestAnalyzer_AnalyzeFiles_MapLiteralMultiline(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-struct-literal-multiline"}
	a := New(cfg, rules.NewRegistry())

	invalid, err := a.AnalyzeFiles([]string{"../../testdata/invalid/map_literal_multiline.go"})
	assert.NoError(t, err)
	assert.Len(t, invalid, 3)
	if len(invalid) > 0 {
		assert.Equal(t, "codequality-struct-literal-multiline", invalid[0].Rule)
		assert.Equal(t, 3, invalid[0].Position.Line)
	}
	if len(invalid) == 3 {
		assert.Equal(t, 6, invalid[1].Position.Line)
		assert.Equal(t, 10, invalid[2].Position.Line)
	}

	valid, err := a.AnalyzeFiles([]string{"../../testdata/valid/map_literal_multiline.go"})
	assert.NoError(t, err)
	assert.Len(t, valid, 0)
}

func TestAnalyzer_AnalyzeFiles_FuncLiteralMultiline(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-func-literal-multiline"}
	a := New(cfg, rules.NewRegistry())

	invalid, err := a.AnalyzeFiles([]string{"../../testdata/invalid/func_literal_multiline.go"})
	assert.NoError(t, err)
	assert.Len(t, invalid, 4)
	if len(invalid) == 4 {
		assert.Equal(t, "codequality-func-literal-multiline", invalid[0].Rule)
		assert.Equal(t, 10, invalid[0].Position.Line)
		assert.Equal(t, 14, invalid[1].Position.Line)
		assert.Equal(t, 18, invalid[2].Position.Line)
		assert.Equal(t, 22, invalid[3].Position.Line)
	}

	valid, err := a.AnalyzeFiles([]string{"../../testdata/valid/func_literal_multiline.go"})
	assert.NoError(t, err)
	assert.Len(t, valid, 0)
}

func TestAnalyzer_AnalyzeFiles_RangeLiteral(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"codequality-range-literal"}
	a := New(cfg, rules.NewRegistry())

	invalid, err := a.AnalyzeFiles([]string{"../../testdata/invalid/range_literal.go"})
	assert.NoError(t, err)
	assert.Len(t, invalid, 1)
	if len(invalid) == 1 {
		assert.Equal(t, "codequality-range-literal", invalid[0].Rule)
		assert.Equal(t, 32, invalid[0].Position.Line)
	}

	valid, err := a.AnalyzeFiles([]string{"../../testdata/valid/range_literal.go"})
	assert.NoError(t, err)
	assert.Len(t, valid, 0)
}

func TestAnalyzer_AnalyzeFiles_ReturnsParseError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.go")
	err := os.WriteFile(path, []byte("package broken\nfunc nope("), 0644)
	assert.NoError(t, err)

	cfg := linterconfig.DefaultConfig()
	registry := rules.NewRegistry()
	a := New(cfg, registry)

	violations, err := a.AnalyzeFiles([]string{path})

	assert.Error(t, err)
	assert.Len(t, violations, 0)
}

func TestAnalyzer_AnalyzeFiles_SkipsGeneratedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "generated.go")
	source := `// Code generated by github.com/oapi-codegen/oapi-codegen/v2 version v2.8.0 DO NOT EDIT.

package generated

type Logger struct{}

func (l *Logger) Info(message string) {}

func example() {
	logger := &Logger{}
	logger.Info("lowercase message")
}
`
	err := os.WriteFile(path, []byte(source), 0644)
	assert.NoError(t, err)

	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"logging"}
	a := New(cfg, rules.NewRegistry())

	violations, err := a.AnalyzeFiles([]string{path})

	assert.NoError(t, err)
	assert.Len(t, violations, 0)
}

func TestAnalyzer_AnalyzeFiles_Markdown(t *testing.T) {
	tests := []struct {
		name          string
		files         []string
		wantViolation int
	}{
		{
			name:          "markdown file with malformed tables",
			files:         []string{"../../testdata/invalid/tables.md"},
			wantViolation: 3,
		},
		{
			name:          "markdown file with valid tables",
			files:         []string{"../../testdata/valid/tables.md"},
			wantViolation: 0,
		},
		{
			name:          "markdown file with uppercase extension",
			files:         []string{"../../testdata/invalid/tables_upper.MD"},
			wantViolation: 3,
		},
	}

	cfg := linterconfig.DefaultConfig()
	cfg.Rules = []string{"markdown"}
	a := New(cfg, rules.NewRegistry())

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations, err := a.AnalyzeFiles(tt.files)

			assert.NoError(t, err)
			assert.Len(t, violations, tt.wantViolation)
		})
	}
}

func TestAnalyzer_ExpandPath(t *testing.T) {
	// Create test config
	cfg := linterconfig.DefaultConfig()
	registry := rules.NewRegistry()
	a := New(cfg, registry)

	tests := []struct {
		name      string
		path      string
		wantError bool
		checkFunc func([]string) bool
	}{
		{
			name:      "single go file",
			path:      "../../testdata/valid/correct.go",
			wantError: false,
			checkFunc: func(files []string) bool {
				return len(files) == 1 && filepath.Ext(files[0]) == linterconfig.GoFileExtension
			},
		},
		{
			name:      "directory pattern",
			path:      "../../testdata/valid",
			wantError: false,
			checkFunc: func(files []string) bool {
				return len(files) > 0
			},
		},
		{
			name:      "non-existent file",
			path:      "../../testdata/nonexistent.go",
			wantError: true,
			checkFunc: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, err := a.expandPath(tt.path)

			if tt.wantError {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			if tt.checkFunc != nil {
				assert.True(t, tt.checkFunc(files))
			}
		})
	}
}

func TestAnalyzer_ShouldExcludeFile(t *testing.T) {
	tests := []struct {
		name   string
		config *linterconfig.Config
		path   string
		want   bool
	}{
		{
			name: "exclude test files",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{ExcludeTests: true},
			},
			path: "test_file_test.go",
			want: true,
		},
		{
			name: "include test files",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{ExcludeTests: false},
			},
			path: "test_file_test.go",
			want: false,
		},
		{
			name: "exclude directory",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{ExcludeDirs: []string{"vendor"}},
			},
			path: "vendor/package/file.go",
			want: true,
		},
		{
			name: "include regular file",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{
					ExcludeTests: false,
					ExcludeDirs:  []string{}},
			},
			path: "pkg/file.go",
			want: false,
		},
		{
			name: "exclude file by path pattern (relative)",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{ExcludeFiles: []string{"assert/assert_test.go"}},
			},
			path: "assert/assert_test.go",
			want: true,
		},
		{
			name: "exclude file by path pattern (absolute)",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{ExcludeFiles: []string{"assert/assert_test.go"}},
			},
			path: "/home/user/go/src/github.com/retroenv/retrogolib/assert/assert_test.go",
			want: true,
		},
		{
			name: "no match for different subdir with path pattern",
			config: &linterconfig.Config{
				RuleExclusions: linterconfig.RuleExclusions{ExcludeFiles: []string{"assert/assert_test.go"}},
			},
			path: "other/assert_test.go",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.ShouldExcludeFile(tt.path)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAnalyzer_LimitViolationsPerRule(t *testing.T) {
	cfg := &linterconfig.Config{
		MaxPerRule: 2,
	}
	registry := rules.NewRegistry()
	a := New(cfg, registry)

	// Create test violations
	violations := []violation.Violation{
		{Rule: "rule1"},
		{Rule: "rule1"},
		{Rule: "rule1"}, // Should be excluded
		{Rule: "rule2"},
		{Rule: "rule2"},
		{Rule: "rule2"}, // Should be excluded
	}

	filtered := a.limitViolationsPerRule(violations)

	assert.Len(t, filtered, 4)

	// Count violations per rule
	counts := make(map[string]int)
	for _, v := range filtered {
		counts[v.Rule]++
	}

	for rule, count := range counts {
		assert.True(t, count <= cfg.MaxPerRule, "rule %s has %d violations", rule, count)
	}
}

func TestAnalyzer_FilterViolations_DeterministicBeforeLimit(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	cfg.Severity = "info"
	cfg.MaxPerRule = 1

	registry := rules.NewRegistry()
	a := New(cfg, registry)

	violations := []violation.Violation{
		{
			Rule:     "logging-capitalization",
			Severity: violation.SeverityWarning,
			Position: token.Position{
				Filename: "b.go",
				Line:     10,
				Column:   1},
		},
		{
			Rule:     "logging-capitalization",
			Severity: violation.SeverityWarning,
			Position: token.Position{
				Filename: "a.go",
				Line:     20,
				Column:   1},
		},
		{
			Rule:     "logging-capitalization",
			Severity: violation.SeverityWarning,
			Position: token.Position{
				Filename: "a.go",
				Line:     5,
				Column:   1},
		},
	}

	filtered := a.filterViolations(violations)
	assert.Len(t, filtered, 1)
	assert.Equal(t, "a.go", filtered[0].Position.Filename)
	assert.Equal(t, 5, filtered[0].Position.Line)
}

func TestAnalyzer_FilterByRuleExclusions(t *testing.T) {
	violations := []violation.Violation{
		{
			Rule:     "logging-capitalization",
			Position: token.Position{Filename: "/repo/assert/assert_test.go"},
		},
		{
			Rule:     "logging-field-casing",
			Position: token.Position{Filename: "/repo/internal/logging.go"},
		},
		{
			Rule:     "logging-efficiency",
			Position: token.Position{Filename: "/repo/internal/other.go"},
		},
	}

	cfg := linterconfig.DefaultConfig()
	cfg.PerRuleExclusions = map[string]*linterconfig.RuleExclusions{
		"logging-capitalization": {
			ExcludeFiles: []string{"assert/*_test.go"},
		},
		"logging": {
			ExcludeFiles: []string{"internal/logging.go"},
		},
	}
	registry := rules.NewRegistry()
	a := New(cfg, registry)

	filtered := a.filterByRuleExclusions(violations)

	assert.Len(t, filtered, 1)
	assert.Equal(t, "logging-efficiency", filtered[0].Rule)
}
