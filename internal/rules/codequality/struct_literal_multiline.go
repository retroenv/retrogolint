package codequality

import (
	"go/ast"
	"go/build"
	"go/token"
	"path/filepath"

	"github.com/retroenv/retrogolib/set"
	"github.com/retroenv/retrogolint/internal/literal"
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
		types := map[string]ast.Expr{}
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
	types map[string]ast.Expr) []violation.Violation {

	var violations []violation.Violation
	resolver := literal.Resolver{Types: types}
	rows := set.New[*ast.CompositeLit]()

	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		typ, _ := resolver.Resolve(literal)
		switch typ.(type) {
		case *ast.ArrayType, *ast.MapType:
			collectTableRows(fset, literal, rows)
		}

		if !isCheckedLiteral(literal, typ, rows) {
			return true
		}

		fieldPos := sharedLineFieldPos(fset, literal)
		if !fieldPos.IsValid() {
			return true
		}

		message := "struct fields and map entries should start on a new line and use one line per entry"
		if _, isMap := typ.(*ast.MapType); literal.Type == nil && !isMap {
			message = "put the collection entry on a separate line or use one line per struct field"
		}

		violations = append(violations, violation.Violation{
			Rule:     r.Name(),
			Message:  message,
			Position: fset.Position(fieldPos),
			Severity: r.Severity(),
		})

		return true
	})

	return violations
}

// collectTableRows finds elements that share no line with a sibling or the outer braces.
func collectTableRows(fset *token.FileSet, parent *ast.CompositeLit, rows set.Set[*ast.CompositeLit]) {
	previous := parent.Lbrace
	for i, element := range parent.Elts {
		next := parent.Rbrace
		if i+1 < len(parent.Elts) {
			next = parent.Elts[i+1].Pos()
		}

		separate := fset.Position(previous).Line < fset.Position(element.Pos()).Line &&
			fset.Position(element.End()).Line < fset.Position(next).Line
		previous = element.End()
		if !separate {
			continue
		}
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			if key, ok := keyed.Key.(*ast.CompositeLit); ok && key.Type == nil {
				rows.Add(key)
			}

			element = keyed.Value
		}

		if row, ok := element.(*ast.CompositeLit); ok && row.Type == nil {
			rows.Add(row)
		}
	}
}

func isCheckedLiteral(literal *ast.CompositeLit, typ ast.Expr, rows set.Set[*ast.CompositeLit]) bool {
	if len(literal.Elts) < 2 {
		return false
	}
	switch typ.(type) {
	case *ast.MapType:
		return true
	case *ast.ArrayType:
		return false
	}

	if rows.Contains(literal) {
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
