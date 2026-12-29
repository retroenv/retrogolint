// Package literal resolves composite literal types.
package literal

import (
	"go/ast"

	"github.com/retroenv/retrogolib/set"
)

// Resolver records types for one file. Visit each parent before its children.
type Resolver struct {
	Types    map[string]ast.Expr
	inferred map[*ast.CompositeLit]ast.Expr
}

// Resolve returns the underlying type and indicates an omitted address operator.
func (r *Resolver) Resolve(lit *ast.CompositeLit) (ast.Expr, bool) {
	typ := lit.Type
	if typ == nil {
		typ = r.inferred[lit]
	}

	typ = r.underlying(typ)
	pointer, indirect := typ.(*ast.StarExpr)
	if indirect {
		typ = r.underlying(pointer.X)
	}

	switch collection := typ.(type) {
	case *ast.ArrayType:
		for _, element := range lit.Elts {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				element = keyed.Value
			}

			r.record(element, collection.Elt)
		}

	case *ast.MapType:
		for _, element := range lit.Elts {
			if keyed, ok := element.(*ast.KeyValueExpr); ok {
				r.record(keyed.Key, collection.Key)
				r.record(keyed.Value, collection.Value)
			}
		}
	}

	return typ, indirect
}

func (r *Resolver) record(expr, typ ast.Expr) {
	child, ok := expr.(*ast.CompositeLit)
	if !ok || child.Type != nil {
		return
	}
	if r.inferred == nil {
		r.inferred = make(map[*ast.CompositeLit]ast.Expr)
	}

	r.inferred[child] = typ
}

// underlying follows type declarations in the package.
func (r *Resolver) underlying(expr ast.Expr) ast.Expr {
	seen := set.New[ast.Expr]()
	for expr != nil && !seen.Contains(expr) {
		seen.Add(expr)
		switch typ := expr.(type) {
		case *ast.Ident:
			if typ.Obj == nil {
				expr = r.Types[typ.Name]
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
