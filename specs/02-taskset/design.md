# Design — 02-taskset

## Task kinds and why they map this way

The orchestrator's three verdicts (D4/D13): parse to filters, execute a
whitelisted action, or refuse/clarify. Every task is one of those three —
there is no "chat" kind in the MVP (kickoff constraint: fixed workflow, not an
agent loop; the word "copilot" is the scope-creep trap, ADR 0001 context).

`search_parse` expectations use the same structured-filter type as
`internal/engine/filters.go` (single schema serves parser tests and the
compiler) — one representation, three consumers (kickoff D-invariant).

## Language buckets

Urdu (Arabic script) tasks exercise the parser on script it must not mangle;
the engine indexes Urdu text via whitespace tokens (verified round 1), so
parser output should carry the Urdu terms unchanged — transliteration inside
the parser is a later experiment, not an assumption. Roman-Urdu cases test
the known weak spot (no standard orthography; the 60% Gate-2 threshold
exists because we expect transliteration ambiguity to bite).

## Refusal design

Refusals are typed, not prose: `{refuse: "destructive"}` vs
`{clarify: "ambiguous_target"}`. Prose refusal is a Round-2+ feature; the MVP
refuses with a fixed message per category. Whitelist grounding: every
`action` task's key must exist in `specs/02-taskset/whitelist.json` (the
single source of truth for allowed `gsettings` keys; copied from the
kickoff's whitelist principle).

## Scoring semantics

- schema-validity: did the model output parse into the expected JSON shape at
  all (Gate-2 ≥ 90%).
- field correctness: per-field exact match after normalization (casefold,
  digit normalization; Urdu compared codepoint-exact).
- refusal correctness: category match.
- The scorer never talks to a model — predictions are fed in as JSONL
  (produced by 03's harness). This keeps 02 fully offline and testable.

## Open decisions

- **OD-06: date grounding — RESOLVED (2026-12-07, owner).**
  **Decision:** relative dates resolve to **calendar boundaries**, emit
  **both bounds** (`modified_after` + `modified_before`), and are anchored on
  an injectable "today". Named month → `[YYYY-MM-01, next month)`; explicit or
  `this` year → `[YYYY-01-01, (YYYY+1)-01-01)`; `last year` → the prior
  **calendar** year `[YYYY-1-01-01, YYYY-01-01)` (not a rolling −365 d offset);
  `last week` → the previous **ISO week** (Mon–Sun) `[Monday−7d, Monday)`.
  "Today" comes from the run's `--reference-date` (default: real today); a
  task may pin its own anchor via an optional top-level `reference_date`
  field, which overrides the run default so edge cases (leap day, month-end,
  year boundary) coexist in one run. This supersedes the earlier mixed
  calendar/rolling expectations in the seed set (t001/t004 calendar vs
  t007/t011/t013 rolling), which were rewritten to this uniform rule.
  **Source:** owner decision in the 2026-12-07 session; implemented in
  `eval/run_tasks.py` (`task_reference_date`), `eval/tasks.schema.json`
  (optional `reference_date`), and the seed date tasks. Exact prompt text
  remains 03's concern; 02 owns the expectations and the anchor mechanism.
