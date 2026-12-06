# Style guide — Go

Authoritative for all Go code in this repo. Adapted from the owner's retone
style guide to Go idioms.

## Module shape

- One concern per package. A package name says what it provides, not how it
  is built (`internal/engine`, not `internal/utils2`).
- Every package has a one-line responsibility docstring. No banners.
- Dependency direction is fixed by `specs/architecture.md` §4; the import
  linter is review-time discipline until a CI check exists.

## Code style

- `gofmt` formatting, `go vet` clean. No `//nolint` without a stated reason.
- Full type annotations; no `interface{}`/`any` without a justification
  comment.
- Comments explain why, never what.
- Inject clients, clocks, and RNGs as parameters; no package-level mutable
  globals (sidecar handles and config are values wired in `cmd/elci`).
- Validate untrusted data at the boundary: model output, engine responses,
  file paths are untrusted — validate once at ingestion, trust internally.
- Errors are returned, never swallowed; wrap with `%w` and context that says
  which stage failed.
- Context flows: every blocking call takes `context.Context` (sidecar calls,
  model calls, filesystem walks).

## Testing

- Table-driven tests by default; no network in unit tests; the stub engine
  makes engine-dependent logic testable offline.
- Property tests where inputs are untrusted (parser output validation).
- Bug fixes include a regression test that fails before the fix.
- Golden files for rendered output where output shape is contractual.

## Naming

- Packages: short, lowercase, no underscores.
- Interfaces: named for what the consumer gets (`Engine`, `Searcher`), placed
  in the consuming package.
- Sidecar process flags/env constants live next to their supervisor, with the
  default value visible in the constant name (`DefaultKensakuSocketPath`).

## Commits

Labelled (`feat(core):`, `fix(adapter):`, `docs:`, `test:`, `chore:`),
small, build green at every commit, no agent co-author trailers.
