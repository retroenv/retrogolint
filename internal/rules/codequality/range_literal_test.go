package codequality

import (
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/retroenv/retrogolib/assert"
)

func TestRangeLiteralRule_Check(t *testing.T) {
	// 21 four-digit values make a line wider than 120 columns.
	wide := rangeLiteralValues(21, 4)

	tests := []struct {
		name           string
		code           string
		wantViolations int
	}{
		{name: "many elements past column 120", code: "for _, v := range []int{" + rangeLiteralValues(11, 9) + "} { _ = v }", wantViolations: 1},
		{name: "many elements before column 120", code: "for _, v := range []int{" + rangeLiteralValues(11, 3) + "} { _ = v }"},
		{name: "ten elements before column 160", code: "for _, v := range []int{" + rangeLiteralValues(10, 10) + "} { _ = v }"},
		{name: "few elements past column 160", code: "for _, v := range []int{" + rangeLiteralValues(3, 60) + "} { _ = v }", wantViolations: 1},
		{name: "single element past column 160", code: "for _, v := range []int{" + rangeLiteralValues(1, 160) + "} { _ = v }"},
		{name: "array literal", code: "for _, v := range [...]int{" + wide + "} { _ = v }", wantViolations: 1},
		{name: "map literal", code: "for k := range map[int]int{" + rangeLiteralEntries(21) + "} { _ = k }", wantViolations: 1},
		{name: "parenthesized literal", code: "for _, v := range ([]int{" + wide + "}) { _ = v }", wantViolations: 1},
		{name: "array pointer literal", code: "for _, v := range &[...]int{" + wide + "} { _ = v }", wantViolations: 1},
		{name: "literal in append call", code: "for _, v := range append([]int{" + wide + "}, 1) { _ = v }", wantViolations: 1},
		{
			name:           "literals in nested calls",
			code:           "for _, v := range append(append([]int{" + wide + "}), []int{" + wide + "}...) { _ = v }",
			wantViolations: 2,
		},
		{
			name:           "elements on one line inside multiline braces",
			code:           "for _, v := range []int{\n" + wide + ",\n} { _ = v }",
			wantViolations: 1,
		},
		{name: "one element per line", code: "for _, v := range []int{\n" + strings.ReplaceAll(wide, " ", "\n") + ",\n} { _ = v }"},
		{name: "elements wrapped on two lines", code: "for _, v := range []int{" + wide + ",\n" + wide + "} { _ = v }"},
		{
			name: "table-driven test cases",
			code: "for _, tt := range []struct{ v int }{\n" + strings.Repeat("{v: 1},\n", 21) + "} { _ = tt }",
		},
		{
			name: "literal in function literal",
			code: "for _, v := range collect(func() []int { return []int{" + wide + "} }) { _ = v }",
		},
		{
			name: "literal in table-driven test case field",
			code: "for _, tt := range []struct{ v []int }{\n{v: []int{" + wide + "}},\n{v: nil},\n} { _ = tt }",
		},
		{name: "named variable", code: "values := []int{" + wide + "}\nfor _, v := range values { _ = v }"},
		{name: "function call", code: "for _, v := range make([]int, 30) { _ = v }"},
		{
			name:           "nested range statements",
			code:           "for range []int{" + wide + "} {\nfor range []int{" + wide + "} {}\n}",
			wantViolations: 2,
		},
	}

	rule := NewRangeLiteralRule()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			code := "package test\n\nfunc run() {\n" + tt.code + "\n}\n"
			file, err := parser.ParseFile(fset, "test.go", code, 0)
			assert.NoError(t, err)

			violations := rule.Check(fset, file)
			assert.Len(t, violations, tt.wantViolations)
			if len(violations) > 0 {
				assert.Equal(t, 4, violations[0].Position.Line)
			}
		})
	}
}

func TestRangeLiteralRule_Metadata(t *testing.T) {
	rule := NewRangeLiteralRule()
	assert.Equal(t, "codequality-range-literal", rule.Name())
	assert.Equal(t, "codequality", rule.Category())
}

// rangeLiteralValues returns count integer values with digits digits each, separated by commas.
func rangeLiteralValues(count, digits int) string {
	values := make([]string, count)
	for i := range values {
		value := strconv.Itoa(i)
		values[i] = "1" + strings.Repeat("0", digits-1-len(value)) + value
	}

	return strings.Join(values, ", ")
}

// rangeLiteralEntries returns count map entries with four-digit keys and values, separated by commas.
func rangeLiteralEntries(count int) string {
	entries := make([]string, count)
	for i := range entries {
		value := strconv.Itoa(1000 + i)
		entries[i] = value + ": " + value
	}

	return strings.Join(entries, ", ")
}
