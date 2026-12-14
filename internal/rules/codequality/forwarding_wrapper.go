package codequality

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/retroenv/retrogolib/set"
	"github.com/retroenv/retrogolint/internal/rules/api"
	"github.com/retroenv/retrogolint/internal/violation"
)

// ForwardingWrapperRule detects functions and methods that only forward their parameters
// or receiver to another function or method. Callers can use that target directly.
type ForwardingWrapperRule struct{}

// NewForwardingWrapperRule creates a new ForwardingWrapperRule.
func NewForwardingWrapperRule() *ForwardingWrapperRule {
	return &ForwardingWrapperRule{}
}

// Name returns the rule name.
func (r *ForwardingWrapperRule) Name() string {
	return "codequality-forwarding-wrapper"
}

// Description returns the rule description.
func (r *ForwardingWrapperRule) Description() string {
	return "Functions and methods that only forward to another function should be inlined at the callers"
}

// Severity returns the default severity.
func (r *ForwardingWrapperRule) Severity() violation.Severity {
	return violation.SeverityWarning
}

// Category returns the rule category.
func (r *ForwardingWrapperRule) Category() string {
	return api.CategoryCodeQuality
}

// CheckModule analyzes the packages of a module for wrappers that callers do not need.
// A wrapper is not reported if the module can need it: as an interface method, as a value
// with its own type, as public API, or as the implementation for one build.
func (r *ForwardingWrapperRule) CheckModule(fset *token.FileSet, packages []api.Package) []violation.Violation {
	index := newWrapperIndex(packages)

	var violations []violation.Violation

	for _, pkg := range packages {
		for _, file := range pkg.Files {
			if hasBuildConstraint(file) {
				continue
			}

			imports := importPaths(file)
			isTest := strings.HasSuffix(fset.Position(file.Package).Filename, "_test.go")

			for _, decl := range file.Decls {
				funcDecl, ok := decl.(*ast.FuncDecl)
				if !ok || !isWrapperCandidate(funcDecl, isTest) {
					continue
				}

				target, ok := forwardTarget(funcDecl, imports)
				if !ok {
					continue
				}

				action, ok := index.replacement(pkg, funcDecl, target)
				if !ok {
					continue
				}

				violations = append(violations, violation.Violation{
					Rule:     r.Name(),
					Message:  wrapperKind(funcDecl) + " \"" + funcDecl.Name.Name + "\" only forwards to \"" + target.text + "\"; " + action,
					Position: fset.Position(funcDecl.Pos()),
					Severity: r.Severity(),
				})
			}
		}
	}

	return violations
}

type signature struct {
	receiver string
	params   []string
	variadic bool
}

// target describes what a wrapper calls.
type target struct {
	// text is the call target as the wrapper writes it.
	text string
	// name is the last identifier of the target.
	name string
	// importPath is set for a function of an imported package.
	importPath string
	// local is set for a function or type of the package of the wrapper.
	local bool
	// own is set for a method of the receiver.
	own bool
	// generic is set for a call with explicit type arguments.
	generic bool
	// exact is set if the arguments are all parameters in their declared order.
	// A value of a function wrapper then has the same arguments as the callee.
	exact bool
	// exported is set if code of another package can write the call.
	exported bool
}

// isWrapperCandidate reports whether the function is one that only the program calls.
// The runtime and the test runner call some functions, and compiler directives give a
// function behavior that its body does not show.
func isWrapperCandidate(funcDecl *ast.FuncDecl, isTest bool) bool {
	name := funcDecl.Name.Name
	if funcDecl.Body == nil || funcDecl.Type.TypeParams != nil || hasDirective(funcDecl.Doc) {
		return false
	}
	if funcDecl.Recv != nil {
		return name != "_"
	}
	if name == "init" || name == "main" || name == "_" {
		return false
	}

	return !isTest || !isTestEntryPoint(name)
}

// isTestEntryPoint reports whether the test runner calls a function with this name.
func isTestEntryPoint(name string) bool {
	return slices.ContainsFunc([]string{"Test", "Benchmark", "Fuzz", "Example"}, func(prefix string) bool {
		return strings.HasPrefix(name, prefix)
	})
}

func wrapperKind(funcDecl *ast.FuncDecl) string {
	if funcDecl.Recv != nil {
		return "method"
	}

	return "function"
}

// forwardTarget returns the target of a function that only forwards to it.
func forwardTarget(funcDecl *ast.FuncDecl, imports map[string]string) (target, bool) {
	call := singleCall(funcDecl)
	if call == nil {
		return target{}, false
	}

	names := signatureNames(funcDecl)

	result, ok := calleeTarget(call.Fun, funcDecl, names, imports)
	if !ok {
		return target{}, false
	}

	if !forwardsArguments(call, names, &result) {
		return target{}, false
	}

	return result, true
}

// forwardsArguments reports whether each argument is a parameter, or starts at the receiver.
// It records in the target what callers need to write the call.
func forwardsArguments(call *ast.CallExpr, names signature, to *target) bool {
	used := set.New[string]()
	order := 0
	to.exact = true

	for _, arg := range call.Args {
		base, path, ok := selectorChain(arg)
		if !ok {
			return false
		}

		position := slices.Index(names.params, base)
		switch {
		case position >= 0 && len(path) == 0:
			// A parameter that is passed two times has a purpose.
			if used.Contains(base) {
				return false
			}
			used.Add(base)
			to.exact = to.exact && position == order
			order = position + 1

		case base == names.receiver && base != "":
			to.exact = false
			to.exported = to.exported && allExported(path)

		default:
			return false
		}
	}

	to.exact = to.exact && len(used) == len(names.params)

	return call.Ellipsis.IsValid() == spreadsVariadic(names, used)
}

// spreadsVariadic reports whether the forwarded arguments include the variadic parameter.
func spreadsVariadic(names signature, used set.Set[string]) bool {
	return names.variadic && used.Contains(names.params[len(names.params)-1])
}

// calleeTarget classifies the called expression. It accepts a function of this or an imported
// package, and a method or function field that starts at the receiver, a parameter, or a
// package variable.
func calleeTarget(fun ast.Expr, funcDecl *ast.FuncDecl, names signature, imports map[string]string) (target, bool) {
	fun, generic := withoutTypeArguments(fun)

	base, path, ok := selectorChain(fun)
	if !ok || base == "" {
		return target{}, false
	}

	result := target{
		generic: generic,
		text:    strings.Join(append([]string{base}, path...), "."),
		name:    base,
	}

	if len(path) == 0 {
		return localTarget(result, funcDecl, names)
	}

	result.name = path[len(path)-1]
	result.own = base == names.receiver && len(path) == 1

	isVariable := base == names.receiver || slices.Contains(names.params, base)
	if importPath, imported := imports[base]; imported && !isVariable {
		// A method of a variable of an imported package gives a name to that use.
		result.importPath = importPath
		result.exported = true

		return result, true
	}

	// A method on a parameter removes that parameter from the argument list.
	result.exported = allExported(path) && (isVariable || ast.IsExported(base))
	recursion := result.own && result.name == funcDecl.Name.Name

	return result, !recursion
}

// localTarget accepts a name of the package of the wrapper.
func localTarget(result target, funcDecl *ast.FuncDecl, names signature) (target, bool) {
	name := result.name
	if name == funcDecl.Name.Name && funcDecl.Recv == nil {
		return target{}, false
	}
	if types.Universe.Lookup(name) != nil || slices.Contains(names.params, name) || name == names.receiver {
		return target{}, false
	}

	result.local = true
	result.exported = ast.IsExported(name)

	return result, true
}

// withoutTypeArguments returns the generic function of an instantiation such as "f[T]".
// An index of a list of functions has the same form, so the caller must check the callee.
func withoutTypeArguments(expr ast.Expr) (ast.Expr, bool) {
	switch e := expr.(type) {
	case *ast.IndexExpr:
		return e.X, true
	case *ast.IndexListExpr:
		return e.X, true
	default:
		return expr, false
	}
}

// selectorChain splits an expression such as "a.b.c" into "a" and ["b", "c"].
func selectorChain(expr ast.Expr) (string, []string, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name, nil, e.Name != "_" && e.Name != "nil" && e.Name != "true" && e.Name != "false"

	case *ast.SelectorExpr:
		base, path, ok := selectorChain(e.X)
		return base, append(path, e.Sel.Name), ok

	default:
		return "", nil, false
	}
}

func allExported(names []string) bool {
	return !slices.ContainsFunc(names, func(name string) bool {
		return !ast.IsExported(name)
	})
}

// singleCall returns the call that is the complete body of the function.
// A function can also assign the results of the call and return them unchanged.
func singleCall(funcDecl *ast.FuncDecl) *ast.CallExpr {
	var expr ast.Expr

	switch list := funcDecl.Body.List; len(list) {
	case 1:
		switch stmt := list[0].(type) {
		case *ast.ExprStmt:
			expr = stmt.X

		case *ast.ReturnStmt:
			if len(stmt.Results) == 1 {
				expr = stmt.Results[0]
			}
		}

	case 2:
		expr = assignedAndReturned(list[0], list[1])
	}

	call, _ := expr.(*ast.CallExpr)

	return call
}

// assignedAndReturned returns the expression of "a, b := expr" that is followed by "return a, b".
func assignedAndReturned(first, second ast.Stmt) ast.Expr {
	assign, ok := first.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE || len(assign.Rhs) != 1 {
		return nil
	}

	ret, ok := second.(*ast.ReturnStmt)
	if !ok || !slices.EqualFunc(assign.Lhs, ret.Results, func(a, b ast.Expr) bool {
		return types.ExprString(a) == types.ExprString(b)
	}) {

		return nil
	}

	return assign.Rhs[0]
}

// signatureNames returns the names of the receiver and the parameters.
// An unnamed parameter is returned as "_", which no argument can forward.
func signatureNames(funcDecl *ast.FuncDecl) signature {
	var result signature

	if funcDecl.Recv != nil && len(funcDecl.Recv.List[0].Names) == 1 {
		result.receiver = funcDecl.Recv.List[0].Names[0].Name
	}

	for _, field := range funcDecl.Type.Params.List {
		_, result.variadic = field.Type.(*ast.Ellipsis)

		if len(field.Names) == 0 {
			result.params = append(result.params, "_")
		}

		for _, name := range field.Names {
			result.params = append(result.params, name.Name)
		}
	}

	return result
}

// hasBuildConstraint reports whether the file has a build constraint comment.
func hasBuildConstraint(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() >= file.Package {
			break
		}

		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:build ") {
				return true
			}
		}
	}

	return false
}

// hasDirective reports whether a doc comment contains a compiler directive.
func hasDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}

	for _, comment := range doc.List {
		if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "//export ") {
			return true
		}
	}

	return false
}
