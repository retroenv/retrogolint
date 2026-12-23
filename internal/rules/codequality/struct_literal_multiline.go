package codequality

import (
	"go/ast"
	"go/build"
	"go/token"
	"path/filepath"

	"github.com/retroenv/retrogolib/set"
	"github.com/retroenv/retrogolint/internal/rules/api"
	"github.com/retroenv/retrogolint/internal/violation"
)

// StructLiteralMultilineRule checks the layout of struct fields and map entries.
type StructLiteralMultilineRule struct{}

// NewStructLiteralMultilineRule creates a new StructLiteralMultilineRule.
func NewStructLiteralMultilineRule() *StructLiteralMultilineRule {
	return &StructLiteralMultilineRule{}
}

// Name returns the rule name.
func (r *StructLiteralMultilineRule) Name() string {
	return "codequality-struct-literal-multiline"
}

// Description returns the rule description.
func (r *StructLiteralMultilineRule) Description() string {
	return "Struct fields and map entries should start on a new line and use one line per entry"
}

// Severity returns the default severity.
func (r *StructLiteralMultilineRule) Severity() violation.Severity {
	return violation.SeverityWarning
}

// Category returns the rule category.
func (r *StructLiteralMultilineRule) Category() string {
	return api.CategoryCodeQuality
}

// CheckModule resolves named collection types in each package.
func (r *StructLiteralMultilineRule) CheckModule(fset *token.FileSet, packages []api.Package) []violation.Violation {
	var result []violation.Violation
	for _, pkg := range packages {
		types := literalTypes{}
		active := set.New[*ast.File]()
		for _, file := range pkg.Files {
			path := fset.PositionFor(file.Package, false).Filename
			matches, err := build.Default.MatchFile(filepath.Dir(path), filepath.Base(path))
			if err != nil || !matches {
				continue
			}

			active.Add(file)
			for name, obj := range file.Scope.Objects {
				if spec, ok := obj.Decl.(*ast.TypeSpec); ok {
					types[name] = spec.Type
				}
			}
		}

		for _, file := range pkg.Files {
			fileTypes := types
			if !active.Contains(file) {
				fileTypes = nil
			}

			result = append(result, r.check(fset, file, fileTypes)...)
		}
	}

	return result
}

// Check reports struct fields and map entries that share a line.
func (r *StructLiteralMultilineRule) Check(fset *token.FileSet, file *ast.File) []violation.Violation {
	return r.check(fset, file, nil)
}

func (r *StructLiteralMultilineRule) check(fset *token.FileSet, file *ast.File,
	types literalTypes) []violation.Violation {

	var violations []violation.Violation
	inferredTypes := make(map[*ast.CompositeLit]ast.Expr)

	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		types.inferNestedLiteralTypes(literal, inferredTypes)
		if !types.isCheckedLiteral(literal, inferredTypes[literal]) {
			return true
		}

		fieldPos := sharedLineFieldPos(fset, literal)
		if !fieldPos.IsValid() {
			return true
		}

		violations = append(violations, violation.Violation{
			Rule:     r.Name(),
			Message:  "struct fields and map entries should start on a new line and use one line per entry",
			Position: fset.Position(fieldPos),
			Severity: r.Severity(),
		})

		return true
	})

	return violations
}

type literalTypes map[string]ast.Expr

func (types literalTypes) isCheckedLiteral(literal *ast.CompositeLit, inferredType ast.Expr) bool {
	if len(literal.Elts) < 2 {
		return false
	}
	if literal.Type == nil {
		_, isMap := inferredType.(*ast.MapType)
		return isMap
	}

	switch types.literalUnderlyingType(literal.Type).(type) {
	case *ast.MapType:
		return true
	case *ast.ArrayType:
		return false
	}

	for _, element := range literal.Elts {
		keyValue, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		if _, ok := keyValue.Key.(*ast.Ident); !ok {
			return false
		}
	}

	return true
}

// inferNestedLiteralTypes records omitted types before the AST visits child literals.
func (types literalTypes) inferNestedLiteralTypes(literal *ast.CompositeLit,
	inferredTypes map[*ast.CompositeLit]ast.Expr) {

	typ := literal.Type
	if typ == nil {
		typ = inferredTypes[literal]
	}

	switch typ := types.literalUnderlyingType(typ).(type) {
	case *ast.ArrayType:
		for _, element := range literal.Elts {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				element = keyed.Value
			}

			types.inferLiteralType(element, typ.Elt, inferredTypes)
		}

	case *ast.MapType:
		for _, element := range literal.Elts {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				types.inferLiteralType(keyed.Key, typ.Key, inferredTypes)
				types.inferLiteralType(keyed.Value, typ.Value, inferredTypes)
			}
		}
	}
}

func (types literalTypes) inferLiteralType(expr, typ ast.Expr, inferredTypes map[*ast.CompositeLit]ast.Expr) {
	literal, ok := expr.(*ast.CompositeLit)
	if !ok || literal.Type != nil {
		return
	}
	typ = types.literalUnderlyingType(typ)
	if pointer, ok := typ.(*ast.StarExpr); ok {
		typ = types.literalUnderlyingType(pointer.X)
	}

	inferredTypes[literal] = typ
}

// literalUnderlyingType follows type declarations in the package.
func (types literalTypes) literalUnderlyingType(expr ast.Expr) ast.Expr {
	seen := set.New[ast.Expr]()
	for expr != nil && !seen.Contains(expr) {
		seen.Add(expr)
		switch typ := expr.(type) {
		case *ast.Ident:
			if typ.Obj == nil {
				expr = types[typ.Name]
				continue
			}
			spec, ok := typ.Obj.Decl.(*ast.TypeSpec)
			if !ok {
				return nil
			}

			expr = spec.Type

		case *ast.ParenExpr:
			expr = typ.X

		case *ast.IndexExpr:
			expr = typ.X

		case *ast.IndexListExpr:
			expr = typ.X

		default:
			return expr
		}
	}

	return nil
}

// sharedLineFieldPos returns the position of a field that shares a line with the opening brace or the previous field.
func sharedLineFieldPos(fset *token.FileSet, literal *ast.CompositeLit) token.Pos {
	if fset.Position(literal.Lbrace).Line == fset.Position(literal.Elts[0].Pos()).Line {
		return literal.Elts[0].Pos()
	}

	for i := 1; i < len(literal.Elts); i++ {
		previousLine := fset.Position(literal.Elts[i-1].End()).Line
		currentLine := fset.Position(literal.Elts[i].Pos()).Line
		if previousLine == currentLine {
			return literal.Elts[i].Pos()
		}
	}

	return token.NoPos
}
