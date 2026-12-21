package codequality

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/retroenv/retrogolint/internal/rules/api"
	"github.com/retroenv/retrogolint/internal/violation"
)

// TypeStutterRule detects exported type names that stutter the package name.
// For example, in package "register", a type named "RegisterMeta" stutters
// because callers would write "register.RegisterMeta".
type TypeStutterRule struct{}

// NewTypeStutterRule creates a new TypeStutterRule.
func NewTypeStutterRule() *TypeStutterRule {
	return &TypeStutterRule{}
}

// Name returns the rule name.
func (r *TypeStutterRule) Name() string {
	return "codequality-type-stutter"
}

// Description returns the rule description.
func (r *TypeStutterRule) Description() string {
	return "Exported type name should not stutter the package name (e.g. register.RegisterMeta should be register.Meta)"
}

// Severity returns the default severity.
func (r *TypeStutterRule) Severity() violation.Severity {
	return violation.SeverityWarning
}

// Category returns the rule category.
func (r *TypeStutterRule) Category() string {
	return api.CategoryCodeQuality
}

// Check analyzes a file for type name stutter violations.
func (r *TypeStutterRule) Check(fset *token.FileSet, file *ast.File) []violation.Violation {
	var violations []violation.Violation

	pkgName := file.Name.Name
	// Strip _test suffix from external test packages.
	pkgName = strings.TrimSuffix(pkgName, "_test")
	if pkgName == "main" || len(pkgName) < 2 {
		return violations
	}

	prefixLength := utf8.RuneCountInString(pkgName)

	ast.Inspect(file, func(n ast.Node) bool {
		if _, local := n.(*ast.BlockStmt); local {
			return false
		}
		typeSpec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}

		typeName := typeSpec.Name.Name
		if !ast.IsExported(typeName) {
			return true
		}

		runes := []rune(typeName)
		if len(runes) <= prefixLength || !strings.EqualFold(string(runes[:prefixLength]), pkgName) {
			return true
		}

		rest := string(runes[prefixLength:])
		if !token.IsIdentifier(rest) || unicode.IsLower(runes[prefixLength]) {
			return true
		}

		violations = append(violations, violation.Violation{
			Rule:     r.Name(),
			Message:  "type \"" + typeName + "\" stutters the package name \"" + pkgName + "\"; consider \"" + rest + "\"",
			Position: fset.Position(typeSpec.Pos()),
			Severity: r.Severity(),
		})

		return true
	})

	return violations
}
