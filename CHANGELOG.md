# Changelog for retrogolint

All notable changes to this project will be documented in this file.

## [Unreleased]

Added:

* add `codequality-forwarding-wrapper` to report functions and methods that only forward parameters or the receiver to another function or method. An exported function or method that only calls an unexported one is reported with a suggestion to rename the unexported one. The rule reads all Go files of the module, also when you analyze only some of them. It does not use type information, so examine each result before you change the code.
* add `codequality-range-literal` to report a `range` statement over a large composite literal that is written on one line.
* add `testing-testmain` to report `TestMain` functions in test files.

Changed:

* Go 1.26 or later is required.
* the command now returns exit code 2 for errors in the arguments, configuration, analysis, or report. Exit code 1 now only means that violations were found.
* an unknown section, rule, category, or key in a configuration file is now an error. `exclude-tests` in a rule section accepts only `true` or `false`. Before, these mistakes were ignored.
* `logging-zero-value` now recommends `nil` for a disabled logger and no longer describes `&log.Logger{}` as unsafe.
* `codequality-struct-literal-multiline` now finds named collection types that are declared in other files of the same package. It uses only the files that match the default Go build context.

Fixed:

* paths with a parent directory, such as `../...`, are now analyzed. Overlapping paths, such as `./...` and `./internal/...`, no longer report the same file two times.
* global settings in a configuration file are now read when they follow a rule section.
* `logging-capitalization` now reports a message that starts with a lowercase letter outside ASCII, and no longer reports a letter that has no uppercase form.
* `logging-nil-check` no longer reports a nil check that has an `else` branch.
* logging rules now check `Trace` and `Log` calls and the `Context` variants, such as `InfoContext`, and no longer check methods that the logger does not have, such as `Infof` and `Panic`.
* logging rules no longer report calls on receivers that are not identified as loggers, such as `tb.Fatal`, or functions such as `Login` and `Logout`. A logger is identified by its name, or by its declaration in the same file with the `github.com/retroenv/retrogolib/app/log` package, also when the import has a different name.
* logging rules now check more field functions, such as `log.Err`, `log.Object`, `log.Strings`, and `log.Uint8`.
* `logging-fmt-in-field` no longer suggests the functions `log.Any`, `log.Uintptr`, and `log.Error`, which do not exist. It suggests `log.Object` or `log.Err` instead.
* `logging-efficiency` no longer reports `time.Duration` conversions or calls of built-in functions, such as `min`.
* `assert-usage` suggestions now show calls, index expressions, and other complete expressions instead of empty arguments.
* `assert-usage` no longer reports error checks that call a logger, such as `s.logger.Error`, instead of a test method.
* `collections-set-membership` and `collections-set-sort` no longer report loops over maps, slices, and other values that are not identified as sets in the same file.
* `collections-set-sort` now also reports `sort.Strings`, `sort.Ints`, `sort.Float64s`, and `slices.SortFunc`. It suggests `set.SortedFunc` for `slices.SortFunc`.
* `markdown-table-structure` now finds the end of a code block correctly when fences have different lengths, and no longer treats inline code such as ` ```go``` ` as the start of a code block.
* `codequality-funcorder` now classifies a name that starts with a letter outside ASCII correctly.
* `codequality-funcorder` no longer treats field names, method names, or types from other packages, such as `time.Duration`, as references to a local type with the same name.
* `codequality-param-priority` no longer treats local types with the name `Context` or `Logger` as `context.Context` or as a logger.
* `codequality-type-stutter` no longer reports types in package `main`, types declared in a function, or names such as `SHA256` in package `sha`, where the remaining text is not a valid name.
* `codequality-statement-separation` now also checks statements that have a label.
* `codequality-func-signature-layout` now measures line width in characters instead of bytes. Signatures that contain characters outside ASCII are no longer measured as too wide.

## [v1.0.14] - 2026-11-17

Added:

* add `codequality-func-literal-multiline` to require a function literal passed directly as a call argument or assigned to a variable to use multiple lines for its body. The rule does not report empty function literals, returned literals, literals invoked directly by `defer` or `go`, or literals used as struct field values.
* add `codequality-interface-multiline` to require non-empty interface type declarations to use multiple lines. Empty interfaces and inline type parameter constraints are not reported.

Changed:

* `codequality-struct-literal-multiline` now also checks map literals with two or more entries. The rule resolves named collection types declared in the same file and checks nested maps with omitted types.
* Go 1.25 or later is required.
* `-version` uses a multiline format and reports available commit information.

## [v1.0.13] - 2026-10-24

Changed:

* `codequality-statement-separation` no longer reports a guard clause that is followed by a statement other than an `if` statement. A guard clause is an `if` without `else` that ends in `return`, `break`, `continue`, `goto`, or `panic`.
* `codequality-statement-separation` no longer analyzes test files.

## [v1.0.12] - 2026-10-24

Fixed:

* `codequality-multi-assign` no longer reports a swap or rotation of the same targets, such as `a, b = b, a` or `s.front, s.back = s.back, s.front`. These assignments do not need a temporary variable. The rule still reports such an assignment when a value contains a function call or a channel receive, and it still reports short declarations such as `a, b := b, a`.

## [v1.0.11] - 2026-10-24

Added:

* add `codequality-block-padding` to report blocks that start or end with an empty line, and bodies of multiline `if` conditions and function signatures that start directly with a statement. The rule reports the same locations as the golangci-lint `whitespace` linter with `multi-if` and `multi-func` enabled, and it can replace that linter. A comment at the end of a block that follows a multiline `if` condition or function signature is not reported as a trailing empty line.
* add `codequality-statement-separation` to require an empty line after multiline `if`, `for`, `range`, `switch`, and `select` statements and before `return`, `break`, `continue`, and `goto` statements that are the fourth or a later statement of a block. A guard clause can stay attached to a following `if` statement.
* add `codequality-multi-assign` to report assignment statements that set multiple explicit values, such as `a, b = x, y`, including short declarations and loop headers. Multiple results from one expression, such as function calls, map lookups, type assertions, and channel receives, are not reported. The rule also reports swaps. Check evaluation order before you split such an assignment.

## [v1.0.10] - 2026-10-20

Added:

* add `codequality-inline-interface` to require non-empty interface types written inline, such as in type assertions, parameters, and struct fields, to be declared as named types. Empty interfaces, named interface declarations, and type parameter constraints are not reported.

## [v1.0.9] - 2026-10-08

Fixed:

* fix analysis of markdown files with uppercase extensions such as `README.MD`. These files were parsed as Go source code and caused the analysis to fail.

## [v1.0.8] - 2026-10-07

Added:

* add `codequality-switch-case-separation` to require switch, type switch, and select cases with multiline bodies to be separated from adjacent cases by an empty line.

Changed:

* `codequality-func-signature-layout` now also checks function type declarations such as `type Handler func(...)` and applies the same 120-column wrapping rules used for function and method signatures.
* `codequality-struct-literal-multiline` now requires keyed struct literals with two or more fields to start the first field on a new line and put each field on its own line.

## [v1.0.7] - 2026-09-23

Added:

* add `markdown-table-structure` to require markdown table headers, separator rows, and body rows to use the same cell count.

Fixed:

* `collections-set-projection` reports `Set.ToSlice` calls when the receiver is a `retrogolib/set` set, including locally declared set fields and function results. Other types that have a `ToSlice` method do not cause violations.

## [v1.0.6] - 2026-09-16

Added:

* add `codequality-func-signature-layout` to require compact function signatures and consistent parameter wrapping at 120 columns.
* add `codequality-param-type-combine` to require consecutive parameters with the same type to share one type declaration, including in multiline signatures.

## [v1.0.5] - 2026-09-12

Added:

* add `codequality-struct-literal-multiline` to require keyed struct literals with two or more fields to use multiple lines.

Changed:

* generated Go files are now skipped, preventing lint violations from generated code.

## [v1.0.4] - 2026-09-04

Added:

* add collection rules that detect `retrogolib/set` membership scans, `Set.ToSlice` calls, and manual set sorting; use `Set.Contains`, `set.Sorted`, or `set.SortedFunc` instead.

Changed:

* `codequality-funcorder` now requires a type declaration before constants that declare that type.

## [v1.0.3] - 2026-07-01

Changed:

* logging rules now analyze wrapper calls that pass structured `log.*` fields, including message capitalization, field casing, formatting, hex casts, specialized fields, eager field evaluation, and `.String()` method checks.
* shared log-call detection now tracks message and field argument positions for direct logger calls and wrapper calls.

Fixed:

* sectioned `.retrogolint.ini` files now apply global settings from `[output]`, `[rules]`, and `[integration]`, so options such as `severity = info` are honored without requiring matching CLI flags.
* `logging-efficiency` no longer reports built-in calls such as `len(...)` and `cap(...)`, which cannot use lazy field helpers directly and produced noisy false positives.
* `logging-efficiency` now only flags function and method calls that can be replaced with lazy variants (for example `log.StringFunc`, `log.IntFunc`), while leaving non-wrapper calls unchanged.

## [v1.0.2] - 2026-05-03

Changed:

* `codequality-funcorder` now enforces dependency ordering for exported types:
  unexported dependency types must be declared before the exported type that uses them.
* dependency checks cover both exported type definitions and method signatures on exported receiver types.
* declaration ordering allows unexported dependency types directly before the exported type they support.

Fixed:

* `codequality-funcorder` false positives where dependency types were placed correctly before exported types.

## [v1.0.1] - 2026-05-03

Added:

* add relative path support for file exclusions

Fixed:

* fix goreleaser deprecation warnings

## [v1.0.0] - 2026-05-03

First version of retrogolint released.
