# go-mdbase

Go library implementing the [mdbase specification](https://mdbase.dev/spec.html)
v0.2.0 — a standard for treating folders of markdown files as typed, queryable
data collections.

## Build & Test

```bash
go build ./...   # Compile
go test ./...    # Run all tests
go vet ./...     # Static analysis
```

Pre-commit hooks (via lefthook) run `go vet` and `go test` automatically.

## Architecture

- **Package `mdbase`** (root): Public API — `Open`, `OpenFS`, `Collection`,
  `Record`, `Config`, `TypeDef`, etc.
- **`internal/frontmatter`**: YAML frontmatter parsing/serialization with
  null/missing/empty semantics.
- **`internal/glob`**: Glob matching with `**` (double-star) support.

## Design Decisions

- **YAML library**: `github.com/goccy/go-yaml` — fast, correct null handling.
- **Frontmatter values**: `map[string]any` — nil = null (present), key absent =
  undefined, `""` = empty string.
- **Filesystem abstraction**: `fs.FS` for reads (testable with `fstest.MapFS`),
  concrete path for writes.
- **Error model**: `*Error` with `ErrorCode` for operation failures;
  `ValidationResult` with `[]ValidationIssue` for validation diagnostics.
- **Inheritance**: Single inheritance via `extends`. Child fields override
  parent fields completely. Circular inheritance detected and rejected.

## Key Files

| File        | Purpose                                               |
| ----------- | ----------------------------------------------------- |
| `mdbase.go` | `Collection`, `Open`, `OpenFS` — main entry points    |
| `config.go` | Config/Settings parsing, version validation, defaults |
| `record.go` | `Record`, `FileMetadata` types                        |
| `schema.go` | `TypeDef`, `FieldDef`, type loading, inheritance      |
| `scan.go`   | File discovery (walk, filter, exclude)                |
| `errors.go` | `Error`, `ErrorCode`, `ValidationResult` types        |

## Spec Conformance Target

Level 3: CRUD + type matching + querying/expressions. Currently Phase 1
(foundation) is complete.

## Conventions

- Tests use `testing/fstest.MapFS` for filesystem fixtures — no temp dirs
  needed.
- Error codes come from the spec appendix (`ErrorCode` type).
- Pointer types for settings fields that need "unset" vs zero-value distinction.
