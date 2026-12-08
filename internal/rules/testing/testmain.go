package testing

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/retroenv/retrogolint/internal/violation"
)

// TestMainRule detects TestMain functions, which run hidden code for all tests of a test binary.
type TestMainRule struct{}

// NewTestMainRule creates a new TestMainRule.
func NewTestMainRule() *TestMainRule {
	return &TestMainRule{}
}

// Name returns the rule name.
func (r *TestMainRule) Name() string {
	return "testing-testmain"
}

// Description returns the rule description.
func (r *TestMainRule) Description() string {
	return "Do not use TestMain, it adds hidden execution to all tests in a directory"
}

// Severity returns the default severity.
func (r *TestMainRule) Severity() violation.Severity {
	return violation.SeverityWarning
}

// Category returns the rule category.
func (r *TestMainRule) Category() string {
	return "testing"
}

// Check analyzes a file for violations.
func (r *TestMainRule) Check(fset *token.FileSet, file *ast.File) []violation.Violation {
	if !strings.HasSuffix(fset.Position(file.Pos()).Filename, "_test.go") {
		return nil
	}

	testingName := testingImportName(file)
	if testingName == "" {
		return nil
	}

	var violations []violation.Violation

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isTestMain(fn, testingName) {
			continue
		}

		violations = append(violations, violation.Violation{
			Rule:     r.Name(),
			Message:  "Do not use TestMain, call the setup explicitly in each test that needs it",
			Position: fset.Position(fn.Pos()),
			Severity: r.Severity(),
		})
	}

	return violations
}

// testingImportName returns the local name of the testing package import.
// Returns an empty string if the file does not import the package by a usable name.
func testingImportName(file *ast.File) string {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != "testing" {
			continue
		}

		if spec.Name == nil {
			return "testing"
		}
		if spec.Name.Name != "_" {
			return spec.Name.Name
		}
	}

	return ""
}

// isTestMain checks if a function is the TestMain hook of the go test command.
// A function with the name TestMain and a *testing.T parameter is a usual test.
func isTestMain(fn *ast.FuncDecl, testingName string) bool {
	if fn.Recv != nil || fn.Name.Name != "TestMain" {
		return false
	}

	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}

	star, ok := params[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}

	// A dot import gives the type without a package selector.
	if testingName == "." {
		ident, ok := star.X.(*ast.Ident)
		return ok && ident.Name == "M"
	}

	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "M" {
		return false
	}

	ident, ok := sel.X.(*ast.Ident)

	return ok && ident.Name == testingName
}
