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

## Wire findings (bench, 2026-12-06)

The design above assumed three fields Kensaku does not actually expose on the
path we use. Live `kensaku-cli` 1.0.20 `serve` captures corrected them; the
adapter is built to the captured wire, and `internal/engine/kensaku/testdata/`
holds shape-exact fixtures:

- **`GET /search` ignores `ext` and `modified_after` query params.** Asking
  with them returned the same result as without. This is the failure the
  over-fetch + post-filter path exists for (D13); it was observed, not assumed.
- **`GET /search` results carry `path`, `score`, `size`, `modified` (epoch
  seconds), `match_type` — no `kind`.** Kind is derived from the extension in
  the adapter.
- **`GET /health` is where `as_of` and `watcher_ok` live** (nested under
  `health`, epochs). `kensaku-cli state --json` has `last_reconcile`,
  `model_name`, `roots` but **neither `as_of` nor `watcher_ok`**. `State` maps
  from `/health` for that reason; a test pins the state-command shape so the
  assumption is revisited if Kensaku adds the fields.
- **Snippet has no plain-HTTP route.** It is `POST /mcp`, `tools/call
  read_snippet`, which is JSON-RPC over SSE and returns a JSON *string* in
  `content[0].text`; an unindexed path is a JSON-RPC error ("path is not part
  of the index"). The adapter decodes both SSE and bare-JSON framing, maps
  the error to `ErrNotFound`, and re-clips the returned text to the caller's
  byte budget on a rune boundary (the 32-token floor would otherwise exceed a
  small budget).

## Failure modes

- Token file missing/unreadable → `AuthFailed` with path context.
- Engine returns fewer results than over-fetch asked for → not an error.
- Metadata missing on a result → post-filter keeps it (fail-open) but flags
  the result as `unfiltered: true` in debug output — silent drop is the
  failure mode we refuse.
- Context deadline or client timeout → `ErrTimeout` (stage named); connection
  refused / non-timeout transport error → `ErrUnreachable`; 401/403 →
  `ErrAuthFailed`; 503 → `ErrUnreachable`. Verified by adapter tests and, for
  the happy path, by the live smoke test (T11).

## Open decisions

- **OD-04: transport default.** HTTP now (verified in the eval run **and** in
  T11's live smoke test against `kensaku-cli serve` on the bench); socket when
  V3 lands. Decision trigger: sidecar spike result. **Still open** — the
  round-1 default is HTTP but not yet locked.
- **OD-05: over-fetch factor.** 3× default (`engine.DefaultOverFetchFactor`);
  implemented over-fetch, but not tuned. Revisit with real-corpus latency data
  (p50 was ~118 ms — headroom exists, but measure before tuning). **Still
  open** — 3× is the working value, not a decided one.
