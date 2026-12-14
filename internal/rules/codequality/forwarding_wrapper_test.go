package codequality

import (
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"testing"

	"github.com/retroenv/retrogolib/assert"
	"github.com/retroenv/retrogolint/internal/rules/api"
)

func TestForwardingWrapperRule_CheckModule_SingleFile(t *testing.T) {
	tests := []struct {
		name string
		code string
		want int
	}{
		{name: "imported function", code: `import "go/ast"
func isExported(name string) bool { return ast.IsExported(name) }`, want: 1},
		{name: "local function", code: `func record(a, b int) { store(a, b) }`, want: 1},
		{name: "variadic", code: `func join(parts ...string) string { return concat(parts...) }`, want: 1},
		{name: "versioned import path", code: `import "math/rand/v2"
func random(n int) int { return rand.IntN(n) }`, want: 1},
		{name: "reordered arguments", code: `func less(a, b int) bool { return greater(b, a) }`, want: 1},
		{name: "dropped parameter", code: `func parse(s string, _ int) int { return atoi(s) }`, want: 1},
		{name: "assigned and returned", code: `func split(s string) (int, int) { a, b := cut(s); return a, b }`, want: 1},
		{name: "method on parameter", code: `func text(v value) string { return v.render() }`, want: 1},
		{name: "method on package variable", code: `func isCell(s string) bool { return pattern.MatchString(s) }`, want: 1},
		{name: "unexported method", code: `func (t target) isShift(op int) bool { return isShiftOp(op) }`, want: 1},
		{name: "field method", code: `func (s *store) size() int { return s.items.count() }`, want: 1},
		{name: "receiver as argument", code: `func (s *store) size() int { return count(s.items) }`, want: 1},
		{name: "method rename", code: `func (s *store) size() int { return s.count() }`, want: 1},
		{name: "called by a caller", code: `func record(v int) { store(v) }
func run() { record(1) }`, want: 1},
		{name: "value with the callee type", code: `func a(v int) int { return b(v) }
func b(v int) int { return v }
var hook = a`, want: 1},
		{name: "value with another type", code: `import "reflect"
func equal(a, b node) bool { return reflect.DeepEqual(a, b) }
var hooks = table{compare: equal}`},
		{name: "method value", code: `func (t target) emit(v int) { write(v) }
var hook = x.emit`},
		{name: "interface method", code: `type sizer interface{ size() int }
func (s *store) size() int { return s.count() }`},
		{name: "standard interface method", code: `func (s *store) String() string { return s.render() }`},
		{name: "test entry point outside a test file", code: `func TestValue(v int) { Check(v) }`, want: 1},
		{name: "local callee with another result type", code: `func node(v int) Node { return instruction(v) }
func instruction(v int) Instruction { return Instruction{} }`},
		{name: "local type conversion", code: `type id int
func toID(v int) id { return id(v) }`},
		{name: "additional argument", code: `func parse(s string) int { return parseBase(s, 10) }`},
		{name: "repeated argument", code: `func square(v int) int { return mul(v, v) }`},
		{name: "converted argument", code: `func pow(v int) bool { return isPow(uint64(v)) }`},
		{name: "builtin", code: `func count(s []int) int { return len(s) }`},
		{name: "call chain", code: `func refs(n []int) int { return newIndex(n).count() }`},
		{name: "parameter is the callee", code: `func apply(f func()) { f() }`},
		{name: "recursion", code: `func (s *store) walk() { s.walk() }`},
		{name: "generic function", code: `func first[T any](v []T) T { return head(v) }`},
		{name: "generic instantiation", code: `func ints(v []int) int { return head[int](v) }`},
		{name: "additional statement", code: `func run(v int) { check(v); apply(v) }`},
		{name: "discarded result", code: `func run(v int) (err error) { apply(v); return }`},
		{name: "compiler directive", code: `//go:noinline
func run(v int) { apply(v) }`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations := checkModule(t, map[string]string{"internal/p/p.go": "package p\n" + tt.code})
			assert.Len(t, violations, tt.want)
		})
	}
}

func TestForwardingWrapperRule_CheckModule(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  int
	}{
		{name: "exported facade of a public package", want: 1, files: map[string]string{
			"p/a.go": `package p
func (s *Store) Size() int { return s.size() }
func (s *Store) size() int { return 0 }`,
		}},
		{name: "exported facade that is an interface method", want: 1, files: map[string]string{
			"internal/p/a.go": `package p
type Sizer interface{ Size() int }
func (s *Store) Size() int { return s.size() }
func (s *Store) size() int { return 0 }`,
		}},
		{name: "two facades of one method", files: map[string]string{
			"p/a.go": `package p
func (s *Store) Size() int { return s.size() }
func (s *Store) Len() int { return s.size() }
func (s *Store) size() int { return 0 }`,
		}},
		{name: "facade with another receiver kind", files: map[string]string{
			"p/a.go": `package p
func (s Store) Size() int { return s.size() }
func (s *Store) size() int { return 0 }`,
		}},
		{name: "generic instantiation of a module function", want: 1, files: map[string]string{
			"internal/p/a.go": `package p
func (s *seq) lines() []string { return render[item](s) }
func render[T any](s *seq) []string { return nil }`,
		}},
		{name: "value in another file", files: map[string]string{
			"internal/p/a.go": `package p
import "reflect"
func equal(a, b node) bool { return reflect.DeepEqual(a, b) }`,
			"internal/p/b.go": `package p
func run() { compare(equal) }`,
		}},
		{name: "exported method of an internal package", want: 1, files: map[string]string{
			"internal/p/a.go": `package p
func (s *Store) Size() int { return s.Count() }`,
		}},
		{name: "interface in another package", files: map[string]string{
			"internal/p/a.go": `package p
func (s *Store) Size() int { return s.Count() }`,
			"internal/q/a.go": `package q
type Sizer interface{ Size() int }`,
		}},
		{name: "method value in another package", files: map[string]string{
			"internal/p/a.go": `package p
func (s *Store) Size() int { return s.Count() }`,
			"internal/q/a.go": `package q
var hook = store.Size`,
		}},
		{name: "exported function of an internal package", want: 1, files: map[string]string{
			"internal/p/a.go": `package p
import "strings"
func Upper(s string) string { return strings.ToUpper(s) }`,
		}},
		{name: "public API", files: map[string]string{
			"p/a.go": `package p
import "strings"
func Upper(s string) string { return strings.ToUpper(s) }`,
		}},
		{name: "callee not accessible to other packages", files: map[string]string{
			"internal/p/a.go": `package p
func Upper(s string) string { return upper(s) }`,
		}},
		{name: "conversion to a type of another package", files: map[string]string{
			"internal/p/a.go": `package p
import "example.com/m/internal/q"
func toID(v int) q.ID { return q.ID(v) }`,
			"internal/q/a.go": `package q
type ID int`,
		}},
		{name: "test entry point", files: map[string]string{
			"internal/p/a_test.go": `package p
func TestValue(t *testing.T) { checkValue(t) }`,
		}},
		{name: "build constraint", files: map[string]string{
			"internal/p/a.go": `//go:build linux

package p
func run(v int) { apply(v) }`,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations := checkModule(t, tt.files)
			assert.Len(t, violations, tt.want)
		})
	}
}

func TestForwardingWrapperRule_Metadata(t *testing.T) {
	rule := NewForwardingWrapperRule()

	assert.Equal(t, "codequality-forwarding-wrapper", rule.Name())
	assert.Equal(t, "codequality", rule.Category())
}

// checkModule runs the rule on the module "example.com/m" with the given files.
func checkModule(t *testing.T, sources map[string]string) []string {
	t.Helper()

	fset := token.NewFileSet()
	packages := map[string]*api.Package{}

	for _, name := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, name, sources[name], parser.ParseComments)
		assert.NoError(t, err)

		dir := path.Dir(name)
		pkg, ok := packages[dir]
		if !ok {
			pkg = &api.Package{
				Dir:        dir,
				ImportPath: path.Join("example.com/m", dir),
				Name:       file.Name.Name,
			}
			packages[dir] = pkg
		}
		pkg.Files = append(pkg.Files, file)
	}

	module := make([]api.Package, 0, len(packages))
	for _, dir := range slices.Sorted(maps.Keys(packages)) {
		module = append(module, *packages[dir])
	}

	violations := NewForwardingWrapperRule().CheckModule(fset, module)
	messages := make([]string, 0, len(violations))

	for _, v := range violations {
		messages = append(messages, v.Message)
	}

	return messages
}
