# Design — 01-engine-interface

## Why five surfaces (not three)

The ADR review (claude.json message 19) found `Search/Snippet/State` too thin
for a managed sidecar: a supervisor also needs lifecycle control (set roots,
rescan, progress, exclusions) and a capability probe that makes engine swaps
tractable. Both are versioned because the Kensaku daemon's method set may
evolve faster than our adapter.

## Wire and error model

Wire representation is JSON matching `specs/01-engine-interface/schema/`.
Errors are typed (`EngineUnreachable`, `EngineTimeout`, `NotFound`,
`OverBudget`, `AuthFailed`) with the stage name attached; `errors.Is` works
across the boundary. Engine HTTP codes map: 401 → `AuthFailed`, 503 →
`EngineUnreachable` (loading), timeout → `EngineTimeout`.

## Post-filter and over-fetch (D13)

Our structured filters are the source of truth; the engine's grammar is a
best-effort accelerator. `Search` over-fetches (`limit × OverFetchFactor`,
default 3) and drops results whose metadata violates the filters. Rationale:
measured engine grammar fragility (date ignored, `in:` scope leaked —
kensaku-study.md hands-on q003/q004). The compiler exists so that when
grammar emission lands, correctness does not depend on it.

## Stub engine

Fixtures are synthetic paths under `/fixtures/…` committed as JSON; the stub
does linear scoring (name match > content match), honors filters exactly
(they are code, not grammar), and simulates `OverBudget` when asked. This
gives 02-taskset a deterministic target before any model runs.

## Kensaku adapter (round-1 scope)

Covers `Search`, `Snippet`, `State` only. `Lifecycle`/`Capabilities` return
typed "unsupported" until the sidecar spike (V3) proves the daemon's socket
method set; the `Capabilities` type ships with honest `false`s for
lifecycle/capability bits the adapter cannot verify yet. Transport: loopback
HTTP with bearer token first; Unix socket becomes the default when V3
confirms the socket path and protocol (D13 transport preference).

## Failure modes

- Token file missing/unreadable → `AuthFailed` with path context.
- Engine returns fewer results than over-fetch asked for → not an error.
- Metadata missing on a result → post-filter keeps it (fail-open) but flags
  the result as `unfiltered: true` in debug output — silent drop is the
  failure mode we refuse.

## Open decisions

- **OD-04: transport default.** HTTP now (verified in the eval run); socket
  when V3 lands. Decision trigger: sidecar spike result.
- **OD-05: over-fetch factor.** 3× default; revisit with real-corpus latency
  data (p50 was ~118 ms — headroom exists, but measure before tuning).
