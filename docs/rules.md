# Rules

Rules can be selected by exact rule name or by category. Built-in categories are `codequality`, `collections`, `logging`, `markdown`, and `testing`.

The default minimum severity is `warning`. Use `-severity info` to also report rules with `info` severity.

## Code Quality

| Rule | Severity | Checks |
|------|----------|--------|
| [`codequality-block-padding`](#codequality-block-padding) | warning | Blocks do not start or end with an empty line |
| [`codequality-forwarding-wrapper`](#codequality-forwarding-wrapper) | warning | Functions and methods do more than forward parameters or the receiver to another function or method |
| [`codequality-func-literal-multiline`](#codequality-func-literal-multiline) | warning | Function literals that are call arguments or assigned values use multiple lines for their body |
| `codequality-func-signature-layout` | warning | Function, method, and function type signatures stay on one line through 120 columns; longer signatures keep parameter names on the earliest line where they fit |
| [`codequality-funcorder`](#codequality-funcorder) | warning | Top-level types, functions, and methods follow a fixed order |
| [`codequality-inline-interface`](#codequality-inline-interface) | warning | Non-empty interface types are declared as named types |
| [`codequality-interface-multiline`](#codequality-interface-multiline) | warning | Non-empty interface type declarations use multiple lines |
| [`codequality-multi-assign`](#codequality-multi-assign) | warning | Assignment statements do not have multiple explicit values |
| `codequality-param-priority` | warning | Function parameters put `context.Context` first, then logger parameters, then other parameters |
| [`codequality-param-type-combine`](#codequality-param-type-combine) | warning | Consecutive function parameters with the same type share one type declaration |
| [`codequality-range-literal`](#codequality-range-literal) | warning | `range` statements do not loop over a large inline literal on one line |
| [`codequality-statement-separation`](#codequality-statement-separation) | warning | Empty lines separate multiline control statements and branch statements from adjacent statements |
| [`codequality-struct-literal-multiline`](#codequality-struct-literal-multiline) | warning | Keyed struct literals and map literals with two or more entries use one line per entry |
| [`codequality-switch-case-separation`](#codequality-switch-case-separation) | warning | Empty lines separate multiline `switch` and `select` cases from adjacent cases |
| `codequality-type-stutter` | warning | Exported type names do not start with the package name; a type with the same name as the package is not reported |

### codequality-block-padding

The body of a multiline `if` condition or function signature must start with an empty line or a comment.
All other blocks must not start with an empty line. No block can end with an empty line.

The rule does not check empty blocks. A comment on the line of the opening brace is not part of the
block content.

The rule replaces the golangci-lint `whitespace` linter with `multi-if` and `multi-func` enabled.

### codequality-forwarding-wrapper

The rule reports a function or method when its body is one call, or assigns the results of one call
and returns them, and each argument is a parameter or starts at the receiver. Parameters can be in
another order or not used. The call target is a function, or a method or function field that starts
at the receiver, a parameter, or a package variable.

The rule reads all Go files of the module. It does not tell you to inline these wrappers, because the
module can need them:

- A method with a name that an interface of the module or a common standard interface declares.
- A method that the module uses as a value.
- A function that the module uses as a value, unless the callee has the same type in the same package.
- An exported function or method of a package that other modules can import.
- An exported function or method with a call that other packages cannot write.
- A function with a callee of the same package that has other result types.
- A function with a type conversion as its call.
- A generic function, a function with a compiler directive, or a test entry point.
- A function in a file with a build constraint.

When an exported function or method only calls an unexported one of the same type and package, the rule
gives a different suggestion: give the unexported declaration the exported name, and remove the wrapper.

The rule does not use type information. It cannot find the method names of interfaces in other modules,
or the parameter types of a callee in another package. Examine each result before you change the code.

### codequality-func-literal-multiline

The rule reports these function literals:

```go
return server.serveWithDisplays(ctx, func() error { return serveStdio(ctx, server) })

serve := func() error { return serveStdio(ctx, server) }
```

Prefer:

```go
return server.serveWithDisplays(ctx, func() error {
	return serveStdio(ctx, server)
})

serve := func() error {
	return serveStdio(ctx, server)
}
```

The rule does not report struct field values, empty bodies, return values, or deferred and goroutine calls:

```go
serveWithDisplays(ctx, func() error {})
return func() error { return serveStdio(ctx, server) }
defer func() { close(done) }()
```

### codequality-funcorder

Declarations must have this order:

1. Exported types, their constructors, and their methods. Exported methods come before unexported methods.
2. Exported functions.
3. Unexported types, their constructors, and their methods.
4. Unexported functions.

A type must be declared before the constants of that type.

An unexported type must be declared before an exported type that uses it in its definition. An unexported
type that is used only in the method signatures of an exported type can also be directly before that type.
For example, this order is correct:

```go
type dep interface {
	Run()
}

type Service struct {
	dep dep
}

func (s *Service) Tick() {}
```

The rule ignores `init` functions and `_test.go` files.

### codequality-inline-interface

The rule reports interface types in type assertions, parameters, results, and fields:

```go
r, ok := v.(interface{ Resolve(uint16) (int, bool) })
```

Prefer:

```go
type resolver interface {
	Resolve(uint16) (int, bool)
}

r, ok := v.(resolver)
```

The rule does not report empty interfaces or type parameter constraints.

### codequality-interface-multiline

The rule reports this declaration:

```go
type Device interface{ TransferState(*Archive) error }
```

Prefer:

```go
type Device interface {
	TransferState(*Archive) error
}
```

The rule also reports named interfaces that contain embedded types or type terms. It does not report an
empty interface or an inline type parameter constraint:

```go
type Values interface{}

func Max[T interface{ ~int | ~uint16 }](a, b T) T {
	return max(a, b)
}
```

### codequality-multi-assign

The rule reports this assignment:

```go
m.lastWriteCycle, m.lastWriteValid = cycle, ok
```

Prefer:

```go
m.lastWriteCycle = cycle
m.lastWriteValid = ok
```

The rule also checks short declarations, loop headers, and assignments that extend across multiple lines.
Before you split an assignment, check its evaluation order and dependencies.

The rule does not report multiple results from one expression, such as a function call, map lookup, type
assertion, or channel receive. It also does not report a swap or rotation of the same targets:

```go
cycle, ok := m.CPUCycles()
s.front, s.back = s.back, s.front
```

The rule reports a swap when its operands contain a function call or a channel receive, because the order
of those operations can change the result.

### codequality-param-type-combine

The GoCritic `paramTypeCombine` check skips multiline parameter lists. This rule also checks them, because
repeated types are less visible in a long signature.

### codequality-range-literal

The range and function signature rules count each Unicode character as one column.
A tab also counts as one column. The range rule includes all text on the line of the elements.

The rule reports an array, slice, or map literal in a `range` expression when all its elements are on one
line and one of these conditions applies:

- The line ends after column 160.
- The line ends after column 120, and the literal has more than 10 elements.

Declare the elements in a named variable. The rule also checks literals in parentheses, literals after the
`&` operator, and literals that are arguments of a call, such as `append`. It does not report literals with
elements on more than one line, such as table-driven test cases.

### codequality-statement-separation

The rule requires an empty line in these positions:

- After a multiline `if`, `for`, `range`, `switch`, or `select` statement, when another statement comes
  after it in the same block.
- Before a `return`, `break`, `continue`, or `goto` statement that is the fourth or a later statement of
  a block.

A guard clause can stay attached to the next statement. A guard clause is an `if` without `else` that ends
in `return`, `break`, `continue`, `goto`, or `panic`.

Comment lines do not count as empty lines. The rule ignores `_test.go` files.

### codequality-struct-literal-multiline

The first entry must start on a new line after the opening brace. The rule finds the type of a literal from
named collection types in the same package. Cross-file lookup uses the default Go build
context. The rule also checks nested maps and keyed structs that omit their type.
A struct that omits its type can keep its fields together if the collection entry
shares no line with another entry or with the outer braces. This exception lets
you keep one record per line in a table.

### codequality-switch-case-separation

The rule checks `switch`, type switch, and `select` statements. Cases with single-line bodies can stay
adjacent. A case with an empty body or a `fallthrough` statement can stay attached to the next case.
Comment lines do not count as empty lines.

## Collections

| Rule | Severity | Checks |
|------|----------|--------|
| `collections-map-set` | warning | `map[K]bool` or `map[K]struct{}` used as a set |
| `collections-set-membership` | warning | Loops that scan a set for one value |
| `collections-set-projection` | warning | `Set.ToSlice` calls on a `retrogolib/set` set |
| `collections-set-sort` | warning | Set values that are collected into a slice and then sorted |

Prefer `github.com/retroenv/retrogolib/set.Set` for explicit set semantics. Use
`Set.Contains` for membership checks. Use `set.Sorted` or `set.SortedFunc` to get
the values of a set in a stable order.

## Logging

| Rule | Severity | Checks |
|------|----------|--------|
| `logging-capitalization` | warning | Log messages start with an uppercase letter |
| `logging-efficiency` | info | Function and method calls in log field values that should use lazy fields, such as `log.StringFunc()` |
| `logging-field-casing` | warning | Log field names use `snake_case` |
| `logging-fmt-in-field` | warning | `fmt` calls inside log field values |
| `logging-hex-cast` | warning | Unnecessary widening casts before `log.Hex()` |
| `logging-hex-formatting` | warning | `fmt.Sprintf` hex formatting where `log.Hex()` is preferred |
| `logging-method-calls` | warning | `log.String(k, v.String())` calls that should use `log.Stringer()` |
| `logging-nil-check` | warning | Unnecessary nil checks before logger calls |
| `logging-specialized-field` | warning | `log.Int()` or `log.Uint()` with a cast value that has its own field type, such as `log.Uint16()` |
| `logging-type-formatting` | warning | `fmt.Sprintf("%T", ...)` where `log.Type()` is preferred |
| `logging-zero-value` | warning | Prefer `nil` for a disabled logger. The rule also detects empty logger pointers in collections such as `[]*log.Logger{{}}`. |

Examples:

```go
logger.Info("starting server") // logging-capitalization
logger.Info("Load", log.String("fileName", name)) // logging-field-casing
logger.Debug("Handler", log.String("addr", fmt.Sprintf("0x%04X", address))) // logging-hex-formatting
```

Prefer:

```go
logger.Info("Starting server")
logger.Info("Load", log.String("file_name", name))
logger.Debug("Handler", log.Hex("addr", address))
```

## Markdown

| Rule | Severity | Checks |
|------|----------|--------|
| `markdown-table-structure` | warning | Table headers, separator rows, and body rows use the same cell count |

A table renders incorrectly when the separator row or a body row has a different
cell count than the header. The rule ignores tables inside fenced code blocks.

Example:

```markdown
| Stage | Dependency | Deliverable |
| --- | --- |
| 00 | None | Verified baseline |
```

Prefer:

```markdown
| Stage | Dependency | Deliverable |
| --- | --- | --- |
| 00 | None | Verified baseline |
```

## Testing

| Rule | Severity | Checks |
|------|----------|--------|
| `assert-usage` | warning | Manual test assertions that should use `retrogolib/assert` helpers |
| `testing-testmain` | warning | `TestMain(m *testing.M)` functions in `_test.go` files |

Examples:

```go
if err != nil {
	t.Fatal(err)
}

if len(items) != 3 {
	t.Fatalf("got %d", len(items))
}
```

Prefer:

```go
assert.NoError(t, err)
assert.Len(t, items, 3)
```

`TestMain` runs for all tests of a directory, but the individual test does not
show this. `testing-testmain` reports this function:

```go
func TestMain(m *testing.M) {
	setupDatabase()
	os.Exit(m.Run())
}
```

Call the setup explicitly in each test that needs it:

```go
func TestQuery(t *testing.T) {
	setupDatabase(t)
}
```
