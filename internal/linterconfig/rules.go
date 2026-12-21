package linterconfig

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/retroenv/retrogolib/app/config"
	"github.com/retroenv/retrogolint/internal/rules"
)

const defaultRules = "" // Empty means all rules enabled

// RuleExclusions holds exclusion settings for a specific rule.
type RuleExclusions struct {
	ExcludeTests bool
	ExcludeDirs  []string
	ExcludeFiles []string
}

// RuleFileConfig represents per-rule exclusions from INI file.
type RuleFileConfig struct {
	ExcludeTests bool   `config:"exclude-tests"`
	ExcludeDirs  string `config:"exclude-dirs"`
	ExcludeFiles string `config:"exclude-files"`
}

// ShouldExcludeFile checks if a file should be excluded based on exclusion settings.
func (re *RuleExclusions) ShouldExcludeFile(filePath string) bool {
	if re.ExcludeTests && strings.HasSuffix(filePath, "_test.go") {
		return true
	}

	for _, dir := range re.ExcludeDirs {
		if strings.Contains(filePath, string(filepath.Separator)+dir+string(filepath.Separator)) ||
			strings.HasPrefix(filePath, dir+string(filepath.Separator)) {

			return true
		}
	}

	for _, pattern := range re.ExcludeFiles {
		if filePatternMatches(pattern, filePath) {
			return true
		}
	}

	return false
}

// ParseRules parses a comma-separated string of rules into a slice.
func ParseRules(s string) []string {
	if s == "" {
		return nil
	}

	parts := strings.Split(s, ",")
	rules := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			rules = append(rules, trimmed)
		}
	}

	return rules
}

func filePatternMatches(pattern, filePath string) bool {
	pattern = filepath.ToSlash(pattern)
	filePath = filepath.ToSlash(filePath)

	if !strings.Contains(pattern, "/") {
		matched, err := path.Match(pattern, path.Base(filePath))
		return err == nil && matched
	}

	pattern = path.Clean(pattern)
	filePath = path.Clean(filePath)
	for {
		matched, err := path.Match(pattern, filePath)
		if err == nil && matched {
			return true
		}

		trimmed := strings.TrimPrefix(filePath, "/")
		if trimmed == filePath {
			break
		}

		filePath = trimmed
	}

	for {
		idx := strings.IndexByte(filePath, '/')
		if idx == -1 {
			return false
		}

		filePath = filePath[idx+1:]

		matched, err := path.Match(pattern, filePath)
		if err == nil && matched {
			return true
		}
	}
}

func extractRuleExclusions(parsed *config.Config) (map[string]RuleFileConfig, error) {
	result := make(map[string]RuleFileConfig)
	registry := rules.NewRegistry()
	for section := range parsed.Sections() {
		name, ok := strings.CutPrefix(section.Name, "rule.")
		if !ok {
			return nil, fmt.Errorf("unknown section %q", section.Name)
		}
		if err := registry.ValidateFilters([]string{name}); err != nil {
			return nil, fmt.Errorf("line %d: %w", section.Line, err)
		}
		result[name] = RuleFileConfig{}
	}

	for entry := range parsed.Entries() {
		name := strings.TrimPrefix(entry.Section, "rule.")
		cfg := result[name]
		value := entry.Value.Raw
		switch entry.Key {
		case "exclude-tests":
			if !strings.EqualFold(value, "true") && !strings.EqualFold(value, "false") {
				return nil, fmt.Errorf("line %d: exclude-tests requires true or false", entry.Line)
			}
			cfg.ExcludeTests = strings.EqualFold(value, "true")

		case "exclude-dirs":
			cfg.ExcludeDirs = value
		case "exclude-files":
			cfg.ExcludeFiles = value
		default:
			return nil, fmt.Errorf("line %d: unknown rule key %q", entry.Line, entry.Key)
		}

		result[name] = cfg
	}

	return result, nil
}
