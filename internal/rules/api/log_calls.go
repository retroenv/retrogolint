package api

import (
	"go/ast"
	"strconv"
	"strings"

	"github.com/retroenv/retrogolib/set"
)

const retroGoLogPath = "github.com/retroenv/retrogolib/app/log"

// LogCallMatcher identifies log calls in one Go file.
type LogCallMatcher struct {
	imports set.Set[string]
}

// NewLogCallMatcher records the names used to import RetroGoLib logging.
func NewLogCallMatcher(file *ast.File) LogCallMatcher {
	imports := set.New[string]()
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != retroGoLogPath {
			continue
		}

		name := PackageLog
		if spec.Name != nil {
			name = spec.Name.Name
		}

		imports.Add(name)
	}

	return LogCallMatcher{imports: imports}
}

// IsLoggerMethod checks for a logger method with the imports of the file.
func (matcher LogCallMatcher) IsLoggerMethod(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	if !matcher.loggerReceiver(sel.X) {
		return false
	}

	switch strings.TrimSuffix(sel.Sel.Name, "Context") {
	case "Trace", "Debug", "Info", "Warn", "Error", "Fatal":
		return true
	}

	return sel.Sel.Name == "Log"
}

// Inspect visits each log call and gives the argument positions to visit.
func (matcher LogCallMatcher) Inspect(root ast.Node, visit func(*ast.CallExpr, LogCallInfo)) {
	ast.Inspect(root, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			if info, ok := matcher.callInfo(call); ok {
				visit(call, info)
			}
		}

		return true
	})
}

func (matcher LogCallMatcher) callInfo(call *ast.CallExpr) (LogCallInfo, bool) {
	if matcher.IsLoggerMethod(call) {
		index := 0
		name := callName(call)
		if strings.HasSuffix(name, "Context") {
			index = 1
		}

		if name == "Log" {
			index = 2
		}

		return LogCallInfo{
			MessageArgIndex: index,
			FieldStartIndex: index + 1,
		}, true
	}

	fieldStartIndex := FirstLogFieldArgIndex(call.Args)
	if fieldStartIndex != NoLogArgument {
		return LogCallInfo{
			MessageArgIndex: findLogMessageArgIndex(call.Args[:fieldStartIndex]),
			FieldStartIndex: fieldStartIndex,
		}, true
	}

	if isLikelyLogWrapperCall(call) {
		messageArgIndex := findLogMessageArgIndex(call.Args)
		if messageArgIndex != NoLogArgument {
			return LogCallInfo{
				MessageArgIndex: messageArgIndex,
				FieldStartIndex: len(call.Args),
			}, true
		}
	}

	return LogCallInfo{
		MessageArgIndex: NoLogArgument,
		FieldStartIndex: NoLogArgument,
	}, false
}

func (matcher LogCallMatcher) loggerReceiver(expr ast.Expr) bool {
	var name string
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		if matcher.isDeclaredLogger(x) {
			return true
		}

		if x.Name == "log" {
			return x.Obj != nil
		}
		name = x.Name

	case *ast.SelectorExpr:
		name = x.Sel.Name

	case *ast.CallExpr:
		switch callName(x) {
		case "With", "Named":
			sel, ok := x.Fun.(*ast.SelectorExpr)
			return ok && matcher.loggerReceiver(sel.X)

		case "New", "NewWithConfig":
			sel, ok := x.Fun.(*ast.SelectorExpr)
			return ok && matcher.isLogPackage(sel.X)
		}

		name = callName(x)
	}

	return loggerName(name)
}

func (matcher LogCallMatcher) isDeclaredLogger(id *ast.Ident) bool {
	if id.Obj == nil {
		return false
	}

	switch decl := id.Obj.Decl.(type) {
	case *ast.Field:
		return matcher.isLoggerType(decl.Type)
	case *ast.ValueSpec:
		return matcher.isLoggerType(decl.Type) || hasLoggerInitializer(matcher, id, decl.Names, decl.Values)
	case *ast.AssignStmt:
		return hasLoggerInitializer(matcher, id, decl.Lhs, decl.Rhs)
	}

	return false
}

func (matcher LogCallMatcher) isLoggerType(expr ast.Expr) bool {
	if pointer, ok := ast.Unparen(expr).(*ast.StarExpr); ok {
		expr = pointer.X
	}

	sel, ok := ast.Unparen(expr).(*ast.SelectorExpr)

	return ok && sel.Sel.Name == "Logger" && matcher.isLogPackage(sel.X)
}

func (matcher LogCallMatcher) isLogPackage(expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Obj != nil {
		return false
	}

	if matcher.imports == nil {
		return id.Name == PackageLog
	}

	return matcher.imports.Contains(id.Name)
}

// IsLoggerMethod checks if a call expression is a logger method call.
func IsLoggerMethod(call *ast.CallExpr) bool {
	return LogCallMatcher{}.IsLoggerMethod(call)
}

// GetLogCallInfo identifies direct logger calls and wrapper calls that carry log fields.
func GetLogCallInfo(call *ast.CallExpr) (LogCallInfo, bool) {
	return LogCallMatcher{}.callInfo(call)
}

func loggerName(name string) bool {
	return name == "l" || name == "lg" || name == "Log" || name == "log" || strings.HasSuffix(strings.ToLower(name), "logger")
}

func hasLoggerInitializer[T ast.Expr](matcher LogCallMatcher, use *ast.Ident, names []T, values []ast.Expr) bool {
	for i, name := range names {
		id, ok := ast.Expr(name).(*ast.Ident)
		if !ok || id.Obj != use.Obj || i >= len(values) {
			continue
		}

		call, ok := ast.Unparen(values[i]).(*ast.CallExpr)
		if !ok {
			return false
		}

		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

		return ok && (sel.Sel.Name == "New" || sel.Sel.Name == "NewWithConfig") && matcher.isLogPackage(sel.X)
	}

	return false
}
