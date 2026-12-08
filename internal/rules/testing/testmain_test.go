package testing

import (
	"go/parser"
	"go/token"
	"testing"

	"github.com/retroenv/retrogolib/assert"
	"github.com/retroenv/retrogolint/internal/violation"
)

func TestTestMainRule_Check(t *testing.T) {
	rule := NewTestMainRule()

	tests := []struct {
		name     string
		filename string
		code     string
		want     int
	}{
		{
			name:     "TestMain hook",
			filename: "foo_test.go",
			code: `package test
import "testing"
func TestMain(m *testing.M) {
	m.Run()
}`,
			want: 1,
		},
		{
			name:     "aliased testing import",
			filename: "foo_test.go",
			code: `package test
import tt "testing"
func TestMain(m *tt.M) {}`,
			want: 1,
		},
		{
			name:     "dot testing import",
			filename: "foo_test.go",
			code: `package test
import . "testing"
func TestMain(m *M) {}`,
			want: 1,
		},
		{
			name:     "unnamed parameter",
			filename: "foo_test.go",
			code: `package test
import "testing"
func TestMain(*testing.M) {}`,
			want: 1,
		},
		{
			name:     "usual test with the name TestMain",
			filename: "foo_test.go",
			code: `package test
import "testing"
func TestMain(t *testing.T) {}`,
		},
		{
			name:     "method with the name TestMain",
			filename: "foo_test.go",
			code: `package test
import "testing"
type suite struct{}
func (s suite) TestMain(m *testing.M) {}`,
		},
		{
			name:     "other function with a testing.M parameter",
			filename: "foo_test.go",
			code: `package test
import "testing"
func run(m *testing.M) {}`,
		},
		{
			name:     "non-test file",
			filename: "foo.go",
			code: `package test
import "testing"
func TestMain(m *testing.M) {}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, tt.filename, tt.code, 0)
			assert.NoError(t, err)

			violations := rule.Check(fset, file)
			assert.Len(t, violations, tt.want)
		})
	}
}

func TestTestMainRule_Metadata(t *testing.T) {
	rule := NewTestMainRule()

	assert.Equal(t, "testing-testmain", rule.Name())
	assert.Equal(t, "testing", rule.Category())
	assert.Equal(t, violation.SeverityWarning, rule.Severity())
	assert.NotEmpty(t, rule.Description())
}
