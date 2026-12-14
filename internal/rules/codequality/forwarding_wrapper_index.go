package codequality

import (
	"go/ast"
	"go/types"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/retroenv/retrogolib/set"
	"github.com/retroenv/retrogolint/internal/rules/api"
)

// standardInterfaceMethods are methods of common interfaces that a module does not declare.
var standardInterfaceMethods = set.NewFromSlice([]string{
	"As", "Close", "Error", "Format", "GoString", "Is", "Len", "Less", "MarshalBinary", "MarshalJSON",
	"MarshalText", "Pop", "Push", "Read", "ReadFrom", "Scan", "Seek", "ServeHTTP", "Set", "String", "Swap",
	"Unwrap", "UnmarshalBinary", "UnmarshalJSON", "UnmarshalText", "Visit", "Write", "WriteTo",
})

// wrapperIndex holds the facts of a module that decide whether a wrapper is necessary.
type wrapperIndex struct {
	// local holds the facts that unexported names depend on, for each package.
	local map[string]*nameUses
	// module holds the facts that exported names depend on.
	module *nameUses
	// declared maps an import path or package key to its top-level declarations.
	declared map[string]map[string]*packageDeclaration
}

type nameUses struct {
	interfaceMethods set.Set[string]
	// values are names that are used other than as the function of a call.
	values set.Set[string]
	// members are selected names that are used other than as the function of a call.
	members set.Set[string]
}

type packageDeclaration struct {
	// function is nil for a type declaration.
	function *ast.FuncDecl
	// wrappers counts the exported functions that only call this unexported one.
	wrappers int
}

func newNameUses() *nameUses {
	return &nameUses{
		interfaceMethods: set.New[string](),
		values:           set.New[string](),
		members:          set.New[string](),
	}
}

func newWrapperIndex(packages []api.Package) *wrapperIndex {
	index := &wrapperIndex{
		local:    map[string]*nameUses{},
		module:   newNameUses(),
		declared: map[string]map[string]*packageDeclaration{},
	}

	for _, pkg := range packages {
		uses := newNameUses()
		index.local[packageKey(pkg)] = uses

		declared := packageDeclarations(pkg.Files)
		index.declared[packageKey(pkg)] = declared
		if pkg.ImportPath != "" {
			index.declared[pkg.ImportPath] = declared
		}

		for _, file := range pkg.Files {
			collectUses(file, uses, index.module)
			countFacades(file, declared)
		}
	}

	return index
}

// replacement returns how to remove the wrapper, if the module does not need it.
func (x *wrapperIndex) replacement(pkg api.Package, funcDecl *ast.FuncDecl, to target) (string, bool) {
	// An instantiation is only certain for a generic function of the module.
	callee := x.callee(pkg, to)
	if to.generic && (callee == nil || callee.function == nil || callee.function.Type.TypeParams == nil ||
		ast.IsExported(funcDecl.Name.Name)) {

		return "", false
	}

	if !x.isNeeded(pkg, funcDecl, to) {
		return "use it directly", true
	}
	if x.canRename(pkg, funcDecl, to) {
		return "rename \"" + to.name + "\" to \"" + funcDecl.Name.Name + "\" and remove the wrapper", true
	}

	return "", false
}

// canRename reports whether the unexported callee can take the name of the exported wrapper.
// All uses of the wrapper then stay valid, because the callee has the same type.
func (x *wrapperIndex) canRename(pkg api.Package, funcDecl *ast.FuncDecl, to target) bool {
	if !isFacade(funcDecl, to) {
		return false
	}

	// An interface can need the old name of the callee.
	if x.local[packageKey(pkg)].interfaceMethods.Contains(to.name) {
		return false
	}

	key := to.name
	if to.own {
		key = methodKey(funcDecl, to.name)
	}

	declared := x.declared[packageKey(pkg)]
	callee := declared[key]
	if callee == nil || callee.function == nil || callee.wrappers > 1 {
		return false
	}

	return sameReceiver(funcDecl, callee.function) && sameSignature(funcDecl.Type, callee.function.Type)
}

// isNeeded reports whether the module can need the wrapper although it only forwards.
func (x *wrapperIndex) isNeeded(pkg api.Package, funcDecl *ast.FuncDecl, to target) bool {
	name := funcDecl.Name.Name
	exported := ast.IsExported(name)

	uses := x.local[packageKey(pkg)]
	if exported {
		// Another module can import the package, or another package cannot write the call.
		if isPublicPackage(pkg) || !to.exported {
			return true
		}
		uses = x.module
	}

	callee := x.callee(pkg, to)
	if callee != nil && !to.generic && changesResultType(funcDecl, callee, to.local) {
		return true
	}

	if funcDecl.Recv != nil {
		return uses.interfaceMethods.Contains(name) || standardInterfaceMethods.Contains(name) ||
			uses.members.Contains(name)
	}

	isValue := uses.values.Contains(name) || (exported && uses.members.Contains(name))

	return isValue && !canReplaceValue(funcDecl, callee, to)
}

// callee returns the declaration of a target that is a function or type of the module.
func (x *wrapperIndex) callee(pkg api.Package, to target) *packageDeclaration {
	switch {
	case to.local:
		return x.declared[packageKey(pkg)][to.name]
	case to.importPath != "":
		return x.declared[to.importPath][to.name]
	default:
		return nil
	}
}

// isFacade reports whether an exported wrapper forwards all parameters to an unexported
// function of its package, or to an unexported method of its receiver.
func isFacade(funcDecl *ast.FuncDecl, to target) bool {
	ownFunction := funcDecl.Recv == nil && to.local
	ownMethod := funcDecl.Recv != nil && to.own

	return to.exact && !to.generic && (ownFunction || ownMethod) &&
		ast.IsExported(funcDecl.Name.Name) && !ast.IsExported(to.name)
}

// canReplaceValue reports whether a value can use the callee, because the callee has
// the same type as the wrapper.
func canReplaceValue(wrapper *ast.FuncDecl, callee *packageDeclaration, to target) bool {
	return to.exact && to.local && !to.generic && callee != nil && callee.function != nil &&
		sameSignature(wrapper.Type, callee.function.Type)
}

// countFacades counts, for each declaration, the exported functions that only call it.
func countFacades(file *ast.File, declared map[string]*packageDeclaration) {
	for _, decl := range file.Decls {
		funcDecl, ok := decl.(*ast.FuncDecl)
		if !ok || funcDecl.Body == nil || !ast.IsExported(funcDecl.Name.Name) {
			continue
		}

		to, ok := forwardTarget(funcDecl, nil)
		if !ok || (!to.local && !to.own) {
			continue
		}

		key := to.name
		if to.own {
			key = methodKey(funcDecl, to.name)
		}

		if callee, found := declared[key]; found {
			callee.wrappers++
		}
	}
}

// methodKey returns the declaration key of a method with the receiver type of funcDecl.
func methodKey(funcDecl *ast.FuncDecl, name string) string {
	expr := funcDecl.Recv.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	expr, _ = withoutTypeArguments(expr)

	return types.ExprString(expr) + "." + name
}

// sameReceiver reports whether two functions are methods with the same kind of receiver.
func sameReceiver(a, b *ast.FuncDecl) bool {
	if a.Recv == nil || b.Recv == nil {
		return a.Recv == nil && b.Recv == nil
	}

	_, aPointer := a.Recv.List[0].Type.(*ast.StarExpr)
	_, bPointer := b.Recv.List[0].Type.(*ast.StarExpr)

	return aPointer == bPointer
}

func packageKey(pkg api.Package) string {
	return pkg.Dir + " " + pkg.Name
}

// isPublicPackage reports whether other modules can import the package.
func isPublicPackage(pkg api.Package) bool {
	return pkg.Name != "main" && !slices.Contains(strings.Split(pkg.Dir, "/"), "internal")
}

// packageDeclarations returns the top-level functions and types of the files by name,
// and the methods by receiver type and name.
func packageDeclarations(files []*ast.File) map[string]*packageDeclaration {
	declared := map[string]*packageDeclaration{}

	for _, file := range files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				key := d.Name.Name
				if d.Recv != nil {
					key = methodKey(d, key)
				}

				declared[key] = &packageDeclaration{function: d}

			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if typeSpec, ok := spec.(*ast.TypeSpec); ok {
						declared[typeSpec.Name.Name] = &packageDeclaration{}
					}
				}
			}
		}
	}

	return declared
}

// collectUses records the interface methods and the names that a file uses as values.
func collectUses(file *ast.File, local, module *nameUses) {
	// The walk visits a parent before its children, so an identifier is
	// marked before it is reached.
	other := set.New[*ast.Ident]()
	called := set.New[*ast.SelectorExpr]()

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr:
			fun := ast.Unparen(n.Fun)
			addIdent(other, fun)
			if selector, ok := fun.(*ast.SelectorExpr); ok {
				called.Add(selector)
			}

		case *ast.FuncDecl:
			other.Add(n.Name)
		case *ast.KeyValueExpr:
			addIdent(other, n.Key)

		case *ast.SelectorExpr:
			other.Add(n.Sel)
			if !called.Contains(n) {
				local.members.Add(n.Sel.Name)
				module.members.Add(n.Sel.Name)
			}

		case *ast.InterfaceType:
			addMethodNames(n, local.interfaceMethods, module.interfaceMethods)

		case *ast.Field:
			for _, name := range n.Names {
				other.Add(name)
			}

		case *ast.Ident:
			if !other.Contains(n) {
				local.values.Add(n.Name)
				module.values.Add(n.Name)
			}
		}

		return true
	})
}

// addMethodNames adds the names of the interface methods to the sets.
func addMethodNames(iface *ast.InterfaceType, local, module set.Set[string]) {
	for _, method := range iface.Methods.List {
		for _, name := range method.Names {
			local.Add(name.Name)
			module.Add(name.Name)
		}
	}
}

// addIdent adds the expression to the set if it is an identifier.
func addIdent(idents set.Set[*ast.Ident], expr ast.Expr) {
	if ident, ok := expr.(*ast.Ident); ok {
		idents.Add(ident)
	}
}

// changesResultType reports whether a use of the callee gives a different type than the
// wrapper. A call of a declared type is a conversion. Result types can be compared only in
// one package, and a generic result type depends on the arguments.
func changesResultType(wrapper *ast.FuncDecl, callee *packageDeclaration, local bool) bool {
	if callee.function == nil {
		return true
	}
	if !local || wrapper.Type.Results == nil || callee.function.Type.TypeParams != nil {
		return false
	}

	return !slices.Equal(fieldTypes(wrapper.Type.Results), fieldTypes(callee.function.Type.Results))
}

// sameSignature reports whether two function types of one package are written identically.
func sameSignature(a, b *ast.FuncType) bool {
	return b.TypeParams == nil && slices.Equal(fieldTypes(a.Params), fieldTypes(b.Params)) &&
		slices.Equal(fieldTypes(a.Results), fieldTypes(b.Results))
}

// fieldTypes returns one type expression string for each parameter or result.
func fieldTypes(fields *ast.FieldList) []string {
	if fields == nil {
		return nil
	}

	var result []string

	for _, field := range fields.List {
		for range max(len(field.Names), 1) {
			result = append(result, types.ExprString(field.Type))
		}
	}

	return result
}

// importPaths maps the names that the file uses for imported packages to their paths.
// Without type information, the name of an import without an explicit name is taken
// from the last element of its path that is not a major version.
func importPaths(file *ast.File) map[string]string {
	paths := map[string]string{}

	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		if spec.Name != nil {
			paths[spec.Name.Name] = importPath
			continue
		}

		name := path.Base(importPath)
		if isMajorVersion(name) {
			name = path.Base(path.Dir(importPath))
		}

		paths[name] = importPath
	}

	return paths
}

// isMajorVersion reports whether a path element is a module major version such as "v2".
func isMajorVersion(element string) bool {
	number, found := strings.CutPrefix(element, "v")
	if !found {
		return false
	}

	_, err := strconv.Atoi(number)

	return err == nil
}
