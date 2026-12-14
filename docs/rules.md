# Rules

Rules can be selected by exact rule name or by category. Built-in categories are `codequality`, `collections`, `logging`, `markdown`, and `testing`.

## Code Quality

| Rule | Severity | Checks |
|------|----------|--------|
| `codequality-block-padding` | warning | Blocks do not start or end with an empty line; the body of a multiline `if` condition, function declaration signature, or function literal signature starts with an empty line or a comment; empty blocks are not checked; a comment on the line of the opening brace is not part of the block content. The rule replaces the golangci-lint `whitespace` linter with `multi-if` and `multi-func` enabled |
| `codequality-forwarding-wrapper` | warning | Functions and methods do not only forward parameters or the receiver to another function or method; see the description below |
| `codequality-func-literal-multiline` | warning | Function literals passed directly as call arguments or assigned in declarations use multiple lines for their body; empty bodies, return values, deferred or goroutine calls, and struct field values are not reported; test files are analyzed |
| `codequality-func-signature-layout` | warning | Function, method, and function type signatures stay on one line through 120 columns; longer signatures keep parameter names on the earliest line where they fit |
| `codequality-funcorder` | warning | Top-level declarations follow order: exported types, constructors, methods → unexported types, constructors, methods → functions; unexported dependency types must be declared before exported types that use them |
| `codequality-inline-interface` | warning | Non-empty interface types written inline, such as in type assertions, parameters, results, and fields, are declared as named types; empty interfaces, named interface declarations, and type parameter constraints are not reported |
| `codequality-interface-multiline` | warning | Non-empty interface type declarations use multiple lines; empty interfaces and inline constraints are not reported |
| `codequality-multi-assign` | warning | Assignment statements with multiple explicit values, including short declarations and loop headers; a swap or rotation of the same targets is not reported |
| `codequality-param-priority` | warning | Function parameters put `context.Context` first, then logger parameters, then other parameters |
| `codequality-param-type-combine` | warning | Consecutive function parameters with the same type share one type declaration |
| `codequality-range-literal` | warning | A `range` statement does not loop over an inline array, slice, or map literal that has all elements on one line when that line ends after column 160, or when the literal has more than 10 elements and the line ends after column 120; declare the elements in a named variable. Literals with elements on more than one line, such as table-driven test cases, are not reported. Parentheses and the `&` operator around the literal are removed before the check, and literals that are arguments of a call in the range expression, such as `append`, are also checked |
| `codequality-statement-separation` | warning | Multiline `if`, `for`, `range`, `switch`, and `select` statements are followed by an empty line when another statement comes after them in the same block; `return`, `break`, `continue`, and `goto` statements that are the fourth or a later statement of a block are preceded by an empty line; comment lines do not count as empty lines; a guard clause, which is an `if` without `else` that ends in `return`, `break`, `continue`, `goto`, or `panic`, can stay attached to the next statement; test files are not analyzed |
| `codequality-struct-literal-multiline` | warning | Keyed struct literals and map literals with two or more entries start entries on a new line and use one line per entry; named collection types are resolved in the same file; nested maps with omitted types are checked from their enclosing collection types |
| `codequality-switch-case-separation` | warning | Switch, type switch, and select cases with multiline bodies are separated from adjacent cases by an empty line; comment lines do not count as empty lines; cases with single-line bodies can stay adjacent, and empty bodies and `fallthrough` bodies keep the next case attached |
| `codequality-type-stutter` | warning | Exported type names do not repeat the package name |

`codequality-funcorder` ignores `init` functions and `_test.go` files.
Dependency usage is detected in exported type definitions and method signatures on exported receiver types.

`codequality-forwarding-wrapper` reports a function or method when its body is one call, or assigns
the results of one call and returns them, and each argument is a parameter or starts at the receiver.
Parameters can be in another order or not used. The call target is a function, or a method or function
field that starts at the receiver, a parameter, or a package variable.

An exported function or method that only calls an unexported one of the same type and package is also
reported. Give the unexported declaration the exported name, and remove the wrapper.

The rule reads all Go files of the module, so that it does not tell you to inline a wrapper that the module needs:

- A method with a name that an interface of the module or a common standard interface declares.
- A method that the module uses as a value.
- A function that the module uses as a value, unless the callee has the same type in the same package.
- An exported function or method of a package that other modules can import, or with a call that
  other packages cannot write.
- A function with a callee of the same package that has other result types.
- A function with a type conversion as its call.
- A generic function, a function with a compiler directive, or a test entry point.
- A function in a file with a build constraint.

The rule does not use type information. It cannot find the method names of interfaces in other modules,
or the parameter types of a callee in another package. Examine each result before you change the code.

Retrogolint provides `codequality-param-type-combine` because GoCritic's `paramTypeCombine` check skips multiline parameter lists. Long signatures need the rule when line wrapping makes repeated types less visible.

Example:

```go
type dep interface {
	Run()
}

type Service struct {
	dep dep
}

func (s *Service) Tick(m dep) {}
```

`codequality-inline-interface` reports the first form and accepts the second:

```go
resolver, ok := v.(interface{ Resolve(uint16) (int, bool) })

type resolver interface {
	Resolve(uint16) (int, bool)
}

r, ok := v.(resolver)
```

`codequality-interface-multiline` reports this declaration:

```go
type Device interface{ TransferState(*Archive) error }
```

Prefer multiple lines:

```go
type Device interface {
	TransferState(*Archive) error
}
```

The rule also reports named interfaces that contain embedded types or type
terms. It does not report an empty interface or an inline type parameter
constraint:

```go
type Values interface{}

func Max[T interface{ ~int | ~uint16 }](a, b T) T {
	return max(a, b)
}
```

`codequality-func-literal-multiline` reports this call:

```go
return server.serveWithDisplays(ctx, func() error { return serveStdio(ctx, server) })
```

It also reports an assigned function literal:

```go
serve := func() error { return serveStdio(ctx, server) }
```

Prefer multiple lines for the body:

```go
return server.serveWithDisplays(ctx, func() error {
	return serveStdio(ctx, server)
})

serve := func() error {
	return serveStdio(ctx, server)
}
```

The rule does not report an empty body, a return value, or a deferred call:

```go
serveWithDisplays(ctx, func() error {})
return func() error { return serveStdio(ctx, server) }
defer func() { close(done) }()
```

`codequality-multi-assign` reports this assignment:

```go
m.lastWriteCycle, m.lastWriteValid = cycle, ok
```

Use separate assignments for independent values:

```go
m.lastWriteCycle = cycle
m.lastWriteValid = ok
```

The rule accepts multiple results from one expression, such as function calls,
map lookups, type assertions, and channel receives. For example:

```go
cycle, ok := m.CPUCycles()
```

The rule does not report a swap. A swap assigns the same targets in another order,
and it does not need a temporary variable:

```go
s.front, s.back = s.back, s.front
```

The rule still reports a swap when its operands contain a function call or a
channel receive, because the order of those operations can change the result.
The rule also reports assignments that extend across multiple lines.
Before you split an assignment, check its evaluation order and dependencies.

## Collections

| Rule | Severity | Checks |
|------|----------|--------|
| `collections-map-set` | warning | `map[K]bool` or `map[K]struct{}` used as a set |

Prefer `github.com/retroenv/retrogolib/set.Set` for explicit set semantics.

## Logging

| Rule | Severity | Checks |
|------|----------|--------|
| `logging-capitalization` | warning | Log messages start with an uppercase letter |
| `logging-efficiency` | info | Eager method calls in log fields that should be lazy |
| `logging-field-casing` | warning | Log field names use `snake_case` |
| `logging-fmt-in-field` | warning | `fmt` calls inside log field values |
| `logging-hex-cast` | warning | Unnecessary widening casts before `log.Hex()` |
| `logging-hex-formatting` | warning | `fmt.Sprintf` hex formatting where `log.Hex()` is preferred |
| `logging-method-calls` | warning | `log.String(k, v.String())` calls that should use `log.Stringer()` |
| `logging-nil-check` | warning | Unnecessary nil checks before logger calls |
| `logging-specialized-field` | warning | Generic integer fields used after casting values with narrower types |
| `logging-type-formatting` | warning | `fmt.Sprintf("%T", ...)` where `log.Type()` is preferred |
| `logging-zero-value` | warning | Unsafe `&log.Logger{}` zero-value construction |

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
