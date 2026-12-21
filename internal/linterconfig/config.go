// Package linterconfig provides configuration management for the linter.
package linterconfig

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/retroenv/retrogolib/app/config"
)

const (
	defaultFormat   = "text"
	defaultSeverity = "warning"

	// GoFileExtension is the extension of analyzed Go source files.
	GoFileExtension = ".go"
	// MarkdownFileExtension is the extension of analyzed markdown documents.
	MarkdownFileExtension = ".md"
)

// Config holds the linter configuration.
type Config struct {
	// Output configuration
	Format   string // Output format: text, json
	Severity string // Minimum severity to report: error, warning, info

	// Rule configuration
	Rules         []string // Comma-separated rule categories or specific rules
	DisabledRules []string // Rules to disable

	// File filtering (embedded for shared ShouldExcludeFile logic)
	RuleExclusions

	// Per-rule exclusions (key is rule name or category)
	PerRuleExclusions map[string]*RuleExclusions

	// MaxPerRule limits the number of violations reported per rule (0 = unlimited)
	MaxPerRule int
}

// FileConfig describes configuration values loaded from a file.
type FileConfig struct {
	Format        string `config:"format"`
	Severity      string `config:"severity"`
	Rules         string `config:"rules"`
	DisabledRules string `config:"disabled-rules"`
	MaxPerRule    int    `config:"max-per-rule"`
	ExcludeTests  bool   `config:"exclude-tests"`
	ExcludeDirs   string `config:"exclude-dirs"`
	ExcludeFiles  string `config:"exclude-files"`

	// Per-rule exclusions (key is rule name or category)
	RuleExclusions map[string]RuleFileConfig
}

// ShouldSkipPath checks if a path should be skipped (doesn't exist or is excluded).
func (c *Config) ShouldSkipPath(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return true
	}

	if info.IsDir() {
		return false
	}

	if !IsAnalyzableFile(path) {
		return true
	}

	return c.ShouldExcludeFile(path)
}

// IsAnalyzableFile reports whether the file path has an extension the analyzer processes.
func IsAnalyzableFile(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))
	return extension == GoFileExtension || extension == MarkdownFileExtension
}

// ValidateFormat checks whether an output format is supported.
func ValidateFormat(format string) error {
	switch format {
	case "text", "json":
		return nil
	case "":
		return errors.New("format cannot be empty")
	default:
		return fmt.Errorf("invalid format %q", format)
	}
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Format:            defaultFormat,
		Severity:          defaultSeverity,
		Rules:             []string{}, // Empty means all rules enabled
		MaxPerRule:        0,
		PerRuleExclusions: make(map[string]*RuleExclusions),
	}
}

// DefaultFileConfig returns default values for file-based configuration.
func DefaultFileConfig() FileConfig {
	return FileConfig{
		Format:         defaultFormat,
		Severity:       defaultSeverity,
		Rules:          defaultRules,
		MaxPerRule:     0,
		RuleExclusions: make(map[string]RuleFileConfig),
	}
}

// LoadFileConfig loads configuration values from a file.
func LoadFileConfig(path string) (FileConfig, error) {
	if path == "" {
		return DefaultFileConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return FileConfig{}, fmt.Errorf("failed to read config file: %w", err)
	}

	return loadFileConfigBytes(data, path)
}

// ApplyFileConfig applies file-based configuration values to the runtime config.
func ApplyFileConfig(cfg *Config, fileCfg FileConfig) error {
	if err := ValidateFormat(fileCfg.Format); err != nil {
		return err
	}

	cfg.Format = fileCfg.Format

	switch fileCfg.Severity {
	case "info", "warning", "error":
		cfg.Severity = fileCfg.Severity
	default:
		return fmt.Errorf("invalid severity %q", fileCfg.Severity)
	}

	cfg.Rules = ParseRules(fileCfg.Rules)
	cfg.DisabledRules = ParseRules(fileCfg.DisabledRules)

	if fileCfg.MaxPerRule < 0 {
		return fmt.Errorf("max-per-rule must be >= 0, got %d", fileCfg.MaxPerRule)
	}

	cfg.MaxPerRule = fileCfg.MaxPerRule
	cfg.ExcludeTests = fileCfg.ExcludeTests
	cfg.ExcludeDirs = ParseRules(fileCfg.ExcludeDirs)
	cfg.ExcludeFiles = ParseRules(fileCfg.ExcludeFiles)

	if len(fileCfg.RuleExclusions) > 0 {
		cfg.PerRuleExclusions = make(map[string]*RuleExclusions)
		for ruleName, ruleFileCfg := range fileCfg.RuleExclusions {
			cfg.PerRuleExclusions[ruleName] = &RuleExclusions{
				ExcludeTests: ruleFileCfg.ExcludeTests,
				ExcludeDirs:  ParseRules(ruleFileCfg.ExcludeDirs),
				ExcludeFiles: ParseRules(ruleFileCfg.ExcludeFiles),
			}
		}
	}

	return nil
}

func loadFileConfigBytes(data []byte, source string) (FileConfig, error) {
	fileCfg := DefaultFileConfig()
	global, sections := splitConfigData(data)
	parsed, err := config.Parse(bytes.NewReader(global), config.Options{})
	if err != nil {
		return FileConfig{}, fmt.Errorf("failed to parse config file %s: %w", source, err)
	}
	for entry := range parsed.Entries() {
		switch entry.Key {
		case "format", "severity", "rules", "disabled-rules", "max-per-rule", "exclude-tests", "exclude-dirs", "exclude-files", "enable-all":
		default:
			return FileConfig{}, fmt.Errorf("%s:%d: unknown key %q", source, entry.Line, entry.Key)
		}
	}

	if err := parsed.Unmarshal(&fileCfg); err != nil {
		return FileConfig{}, fmt.Errorf("failed to read config file %s: %w", source, err)
	}

	ruleData, err := config.Parse(bytes.NewReader(sections), config.Options{})
	if err != nil {
		return FileConfig{}, fmt.Errorf("failed to parse config file %s: %w", source, err)
	}

	fileCfg.RuleExclusions, err = extractRuleExclusions(ruleData)
	if err != nil {
		return FileConfig{}, fmt.Errorf("%s: %w", source, err)
	}

	return fileCfg, nil
}

// splitConfigData normalizes the configuration data and divides it into the global
// settings and the other sections. The global settings are the keys at the start of
// the file and the keys below a global section header. A global section can follow
// another section. Each result keeps the line count of the input, thus a parse error
// reports the correct line number.
func splitConfigData(data []byte) (global, sections []byte) {
	lines := strings.Split(string(data), "\n")
	globalLines := make([]string, len(lines))
	sectionLines := make([]string, len(lines))
	inSection := false

	for i, line := range lines {
		line = normalizeConfigLine(line)
		trimmed := strings.TrimSpace(line)
		if isGlobalSectionHeader(trimmed) {
			inSection = false
			continue
		}

		if strings.HasPrefix(trimmed, "[") {
			inSection = true
		}

		if inSection {
			sectionLines[i] = line
		} else {
			globalLines[i] = line
		}
	}

	return []byte(strings.Join(globalLines, "\n")), []byte(strings.Join(sectionLines, "\n"))
}

// normalizeConfigLine changes a ";" comment prefix to "#" and changes the "_"
// separators of a key to "-".
func normalizeConfigLine(line string) string {
	trimmedLeft := strings.TrimLeft(line, " \t")
	if strings.HasPrefix(trimmedLeft, ";") {
		prefixLen := len(line) - len(trimmedLeft)
		line = line[:prefixLen] + "#" + trimmedLeft[1:]
	}

	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "#") {
		return line
	}

	eq := strings.Index(line, "=")
	if eq == -1 {
		return line
	}

	return strings.ReplaceAll(line[:eq], "_", "-") + line[eq:]
}

func isGlobalSectionHeader(line string) bool {
	switch strings.TrimSpace(line) {
	case "[output]", "[rules]", "[integration]":
		return true
	default:
		return false
	}
}
