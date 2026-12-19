package cli

import (
	"os"
	"testing"

	"github.com/retroenv/retrogolib/assert"
	"github.com/retroenv/retrogolib/set"
	"github.com/retroenv/retrogolint/internal/linterconfig"
)

func TestDetectFlagOverrides_DisabledRulesFlag(t *testing.T) {
	state, err := detectFlagOverrides([]string{"-disabled-rules", "logging,collections-map-set", "./..."})
	assert.NoError(t, err)
	assert.True(t, state.setFlags.Contains("disabled-rules"))
}

func TestApplyFlagOverrides_DisabledRules(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	setFlags := set.New[string]()
	setFlags.Add("disabled-rules")

	err := applyFlagOverrides(cfg, setFlags, optionFlags{
		DisabledRules: "logging,collections-map-set",
	}, outputFlags{})

	assert.NoError(t, err)
	assert.Equal(t, []string{"logging", "collections-map-set"}, cfg.DisabledRules)
}

func TestApplyFlagOverrides_Exclusions(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	setFlags := set.New[string]()
	setFlags.Add("exclude-dirs")
	setFlags.Add("exclude-files")

	err := applyFlagOverrides(cfg, setFlags, optionFlags{
		ExcludeDirs:  "vendor,generated",
		ExcludeFiles: "assert/*_test.go,*_gen.go",
	}, outputFlags{})

	assert.NoError(t, err)
	assert.Equal(t, []string{"vendor", "generated"}, cfg.ExcludeDirs)
	assert.Equal(t, []string{"assert/*_test.go", "*_gen.go"}, cfg.ExcludeFiles)
}

func TestApplyFlagOverrides_InvalidFormat(t *testing.T) {
	cfg := linterconfig.DefaultConfig()
	setFlags := set.New[string]()
	setFlags.Add("format")

	err := applyFlagOverrides(cfg, setFlags, optionFlags{}, outputFlags{
		Format: "yaml",
	})

	assert.Error(t, err)
}

func TestParseFlags(t *testing.T) {
	t.Chdir(t.TempDir())
	original := os.Args
	t.Cleanup(func() {
		os.Args = original
	})
	os.Args = []string{"retrogolint"}
	cfg, _, err := ParseFlags("", "", "")
	assert.NoError(t, err)
	assert.Equal(t, linterconfig.DefaultConfig(), cfg)
	os.Args = []string{"retrogolint", "-config", "custom.ini"}
	_, _, err = ParseFlags("", "", "")
	assert.Error(t, err)
	data := "format = text\nseverity = info\nrules = logging\ndisabled-rules = testing\nmax-per-rule = 3\nexclude-tests = true\nexclude-dirs = old\nexclude-files = old.go\n"
	assert.NoError(t, os.WriteFile("custom.ini", []byte(data), 0600))
	cfg, _, err = ParseFlags("", "", "")
	assert.NoError(t, err)
	assert.True(t, cfg.ExcludeTests)
	assert.Equal(t, 3, cfg.MaxPerRule)
	os.Args = append(os.Args, "-format=json", "-severity=error", "-rules=codequality", "-disabled-rules=logging", "-max-per-rule=0", "-exclude-tests=false", "-exclude-dirs=new", "-exclude-files=new.go", "./pkg")
	cfg, paths, err := ParseFlags("", "", "")
	assert.NoError(t, err)
	assert.Equal(t, []string{"./pkg"}, paths)
	assert.Equal(t, "json", cfg.Format)
	assert.Equal(t, "error", cfg.Severity)
	assert.Equal(t, []string{"codequality"}, cfg.Rules)
	assert.Equal(t, []string{"logging"}, cfg.DisabledRules)
	assert.Equal(t, 0, cfg.MaxPerRule)
	assert.False(t, cfg.ExcludeTests)
	assert.Equal(t, []string{"new"}, cfg.ExcludeDirs)
	assert.Equal(t, []string{"new.go"}, cfg.ExcludeFiles)
	for _, arg := range []string{"-unknown", "-format=bad", "-severity=bad", "-max-per-rule=-1"} {
		os.Args = []string{"retrogolint", arg}
		_, _, err = ParseFlags("", "", "")
		assert.Error(t, err)
	}
}
