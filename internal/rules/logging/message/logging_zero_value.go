package loggingmessage

import (
	"go/ast"
	"go/token"

	"github.com/retroenv/retrogolint/internal/literal"
	"github.com/retroenv/retrogolint/internal/rules/api"
	"github.com/retroenv/retrogolint/internal/violation"
)

// LoggingZeroValueRule detects usage of &log.Logger{} which creates a zero-value logger.
type LoggingZeroValueRule struct{}

// NewLoggingZeroValueRule creates a new LoggingZeroValueRule.
func NewLoggingZeroValueRule() *LoggingZeroValueRule {
	return &LoggingZeroValueRule{}
}

// Name returns the rule name.
func (r *LoggingZeroValueRule) Name() string {
	return "logging-zero-value"
}

// Description returns the rule description.
func (r *LoggingZeroValueRule) Description() string {
	return "Prefer nil to &log.Logger{} for a disabled logger"
}

// Severity returns the default severity.
func (r *LoggingZeroValueRule) Severity() violation.Severity {
	return violation.SeverityWarning
}

// Category returns the rule category.
func (r *LoggingZeroValueRule) Category() string {
	return api.CategoryLogging
}

// Check analyzes a file for violations.
func (r *LoggingZeroValueRule) Check(fset *token.FileSet, file *ast.File) []violation.Violation {
	var violations []violation.Violation

	var resolver literal.Resolver
	ast.Inspect(file, func(n ast.Node) bool {
		var typ ast.Expr
		switch expr := n.(type) {
		case *ast.UnaryExpr:
			if expr.Op != token.AND {
				return true
			}
			lit, ok := ast.Unparen(expr.X).(*ast.CompositeLit)
			if !ok || len(lit.Elts) != 0 {
				return true
			}
			typ = lit.Type

		case *ast.CompositeLit:
			resolved, indirect := resolver.Resolve(expr)
			if !indirect || len(expr.Elts) != 0 {
				return true
			}
			typ = resolved

		default:
			return true
		}

		if !r.isLogLogger(typ) {
			return true
		}

		pos := fset.Position(n.Pos())

		violations = append(violations, violation.Violation{
			Rule:     r.Name(),
			Message:  "Prefer nil to &log.Logger{} for a disabled logger",
			Position: pos,
			Severity: r.Severity(),
		})

		return true
	})

	return violations
}

// isLogLogger checks if a type expression is log.Logger.
func (r *LoggingZeroValueRule) isLogLogger(typ ast.Expr) bool {
	sel, ok := typ.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	if sel.Sel.Name != "Logger" {
		return false
	}

	ident, ok := sel.X.(*ast.Ident)

	return ok && ident.Name == "log"
}
