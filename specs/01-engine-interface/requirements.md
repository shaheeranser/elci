# Requirements — 01-engine-interface

The five-surface contract between Elçi and any search engine, plus two
implementations (stub, Kensaku adapter).

## Interface contract

- **R1**: THE SYSTEM SHALL define `Search`, `Snippet`, `State`, `Lifecycle`,
  and `Capabilities` as versioned Go interfaces in `internal/engine`, with
  JSON schemas for the wire representation stored beside them
  (`specs/01-engine-interface/schema/`).
- **R2**: WHEN `Search` is called with structured filters (text, ext list,
  path scope, size range, modified-after, limit), THE SYSTEM SHALL return
  ranked results carrying at minimum: path, kind, size, mtime, score —
  sufficient for orchestrator-side post-filtering (D13).
- **R3**: WHEN `Snippet` is called with a path and a token budget, THE SYSTEM
  SHALL return a bounded text excerpt or a typed not-found/over-budget error.
- **R4**: WHEN `State` is called, THE SYSTEM SHALL return index freshness
  (as-of timestamp), watcher health, and the engine's model identifier.
- **R5**: WHEN `Lifecycle` is called (set roots / rescan / progress /
  exclusions), THE SYSTEM SHALL apply the change or return a typed error; the
  call set SHALL be versioned (`interface_version`).
- **R6**: WHEN `Capabilities` is called, THE SYSTEM SHALL report supported
  features (ocr, date filters, size filters, script coverage) so higher layers
  can degrade gracefully (D13).

## Stub engine

- **R7**: WHEN the stub engine is used, THE SYSTEM SHALL serve deterministic
  results from committed synthetic fixtures (no network, no sidecar), enabling
  offline tests of everything above the interface.
- **R8**: WHEN tests run with the stub, THE SYSTEM SHALL cover: happy paths,
  unknown path in `Snippet`, engine-timeout behavior, and capability-driven
  degradation.

## Kensaku adapter

- **R9**: WHEN the Kensaku adapter is used with a reachable `kensaku serve`
  endpoint, THE SYSTEM SHALL implement `Search` and `Snippet` over the
  documented HTTP surface (bearer token from config; token file never
  committed).
- **R10**: WHEN the engine response carries result metadata, THE SYSTEM SHALL
  post-filter in Elçi against the structured filters, over-fetching by a
  configurable factor (default 3×) so engine-side filter gaps stay non-fatal.
- **R11**: WHEN the engine is unreachable or times out, THE SYSTEM SHALL
  return a typed error with the stage name; the CLI SHALL print a
  human-readable message, not a stack trace.
- **R12**: WHEN `State` is called, THE SYSTEM SHALL map the engine's freshness
  fields (`as_of`, watcher state) into the interface type without invention.

## Compiler

- **R13**: THE SYSTEM SHALL define the structured filter type and a
  deterministic `filters → engine query grammar` compiler. In this milestone
  the compiler MAY pass the plain text through unchanged (no-op) — its
  structure and tests exist; grammar emission lands with real engine
  exposure.
