package codequality

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/retroenv/retrogolint/internal/rules/api"
	"github.com/retroenv/retrogolint/internal/violation"
)

const (
	// maxRangeLiteralElements is the highest number of elements that a single-line range literal
	// can have when it ends after column maxRangeLiteralColumns.
	maxRangeLiteralElements = 10
	// maxRangeLiteralColumns is the last column where a single-line range literal with more than
	// maxRangeLiteralElements elements can end.
	maxRangeLiteralColumns = 120
	// maxRangeLiteralWideColumns is the last column where a single-line range literal can end.
	maxRangeLiteralWideColumns = 160
)

// RangeLiteralRule detects range statements that loop over a large composite literal on one line.
type RangeLiteralRule struct{}

// NewRangeLiteralRule creates a new RangeLiteralRule.
func NewRangeLiteralRule() *RangeLiteralRule {
	return &RangeLiteralRule{}
}

// Name returns the rule name.
func (r *RangeLiteralRule) Name() string {
	return "codequality-range-literal"
}

// Description returns the rule description.
func (r *RangeLiteralRule) Description() string {
	return fmt.Sprintf("Range expressions should not be single-line composite literals that end after column %d, "+
		"or that have more than %d elements and end after column %d",
		maxRangeLiteralWideColumns, maxRangeLiteralElements, maxRangeLiteralColumns)
}

// Severity returns the default severity.
func (r *RangeLiteralRule) Severity() violation.Severity {
	return violation.SeverityWarning
}

// Category returns the rule category.
func (r *RangeLiteralRule) Category() string {
	return api.CategoryCodeQuality
}

// Check reports range statements that loop over a composite literal that is too large for one line.
func (r *RangeLiteralRule) Check(fset *token.FileSet, file *ast.File) []violation.Violation {
	var violations []violation.Violation

	ast.Inspect(file, func(node ast.Node) bool {
		statement, ok := node.(*ast.RangeStmt)
		if !ok {
			return true
		}

		for _, literal := range rangeLiterals(statement.X) {
			if !isLargeSingleLineLiteral(fset, literal) {
				continue
			}

			violations = append(violations, violation.Violation{
				Rule: r.Name(),
				Message: fmt.Sprintf("range literal has %d elements on one line that ends at column %d; "+
					"declare the elements in a named variable", len(literal.Elts), singleLineEndColumn(fset, literal)),
				Position: fset.Position(literal.Pos()),
				Severity: r.Severity(),
			})
		}

		return true
	})

	return violations
}

// rangeLiterals returns the composite literals that supply the values of a range expression.
// The function removes parentheses and the address operator, and it examines the arguments of calls,
// such as append. It does not examine function literals or the elements of a composite literal.
func rangeLiterals(expr ast.Expr) []*ast.CompositeLit {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.CompositeLit:
		return []*ast.CompositeLit{expr}

	case *ast.UnaryExpr:
		if expr.Op == token.AND {
			return rangeLiterals(expr.X)
		}

	case *ast.CallExpr:
		var literals []*ast.CompositeLit
		for _, arg := range expr.Args {
			literals = append(literals, rangeLiterals(arg)...)
		}

		return literals
	}

	return nil
}

// isLargeSingleLineLiteral reports whether a composite literal has all elements on one line
// and is too wide or has too many elements for that line.
func isLargeSingleLineLiteral(fset *token.FileSet, literal *ast.CompositeLit) bool {
	if len(literal.Elts) < 2 {
		return false
	}

	first := literal.Elts[0]
	last := literal.Elts[len(literal.Elts)-1]
	if fset.Position(first.Pos()).Line != fset.Position(last.End()).Line {
		return false
	}

	endColumn := singleLineEndColumn(fset, literal)
	if endColumn > maxRangeLiteralWideColumns {
		return true
	}

	return len(literal.Elts) > maxRangeLiteralElements && endColumn > maxRangeLiteralColumns
}

// singleLineEndColumn returns the column where the line of the literal elements ends.
// The column of the closing brace is used when the brace is on the line of the elements.
func singleLineEndColumn(fset *token.FileSet, literal *ast.CompositeLit) int {
	end := fset.Position(literal.Elts[len(literal.Elts)-1].End())
	closing := fset.Position(literal.Rbrace)
	if closing.Line == end.Line {
		return closing.Column
	}

	return end.Column - 1
}
