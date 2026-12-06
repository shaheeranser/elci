# Design — 05-vertical-slice

## Why this milestone exists

A concrete "done" was the ADR review's explicit advice (claude.json message
19): the vertical slice turns the stack from components into a product
moment, and produces the first end-to-end latency number — parse (LLM) +
search (sidecar) + post-filter — which is the number the whole project's
positioning rests on (sub-second search + a few seconds of LLM on a 1185G7).

## Composition

`cmd/elci ask` wires: config → router → parser (model client with schema) →
compiler → engine (interface) → post-filter → printer. Every stage is behind
an interface already defined in 01/04, so the slice is wiring, not new
architecture.

## Output shape

Terminal output prints the parsed interpretation ("chips") — kind, text,
ext, scope, dates, size — above a ranked table (path, kind, size, mtime,
score). Machine output, if OD-11 resolves to a `--json` flag in this
milestone, follows the hijri-cli envelope convention: `{"ok": true,
"data": …}` on stdout; failures print `{"ok": false, "error": {"code",
"message"}}` to stderr with a non-zero exit; diagnostics never share the
stdout channel.

## Run report

The run lands in `reports/05-vertical-slice/<runid>.md` (retone
convention: `reports/<milestone>/<run>.md`, gitignored) carrying the exact
command line, model id, engine id, and the stage latencies timed
separately — parse / search / post-filter — so the model's share is
visible. A report without its command line is invalid
(specs/agent-practices.md §5).

## Latency budget (from round-1 measurements)

- engine search: p50 ~118 ms (measured, kensaku-study hands-on)
- parser: the open question — TTFT ≤ 2.5 s warm is the Gate-2 threshold
- post-filter: negligible (in-process)
Print stages separately in the run report so the model's share is visible.

## Failure UX

Engine down → typed error + hint (`elci engine status`). Model down → typed
error + hint (`elci model status`). No stack traces (R-style: 01 R11).

## Open decisions

- **OD-11: output formatting.** Plain list vs JSON mode (`--json`) — both
  cheap; JSON mode lands with the GNOME surface's needs.
