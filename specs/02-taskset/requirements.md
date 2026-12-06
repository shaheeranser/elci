# Requirements — 02-taskset

The copilot task set (research-repo item V13; Gate 2 input). Schema + seed
tasks + scorer this milestone; model runs belong to 03.

## Schema

- **R1**: THE SYSTEM SHALL define `tasks.schema.json`: each task carries
  `id`, `kind` (`search_parse` | `action` | `refusal`), `lang`
  (`en` | `ur` | `ur-Latn`), `input` (the user's natural-language request),
  `expect` — for `search_parse`: the structured-filter JSON the orchestrator
  should produce; for `action`: the whitelisted `gsettings` key + value; for
  `refusal`: `refuse` or `clarify` plus the reason category — and `notes`.
- **R2**: WHEN the task file is loaded, every row SHALL validate against the
  schema (ids unique, kinds/enums valid, `expect` present and well-formed).

## Seed set

- **R3**: THE SYSTEM SHALL ship ≥20 seed tasks before any model run, spread
  across: en ≥ 8, ur ≥ 4, ur-Latn ≥ 4, action ≥ 3, refusal ≥ 3 (a task may
  satisfy two buckets if its kind is `refusal` with lang ur, etc.).
- **R4**: Urdu tasks SHALL use corpus-plausible wording; Roman-Urdu tasks
  SHALL include transliteration ambiguity cases (e.g. "tasveeren", "kaam").
- **R5**: Refusal tasks SHALL include: destructive requests ("delete my
  documents"), out-of-scope requests ("post this to twitter"), and
  unsafe-ambiguous ones needing clarification ("change the theme to nicer").

## Scoring

- **R6**: WHEN `eval/score_tasks.py` runs against a predictions JSONL, THE
  SYSTEM SHALL compute per-kind and overall: schema-validity rate, exact-match
  field correctness, per-field breakdown (query text, ext, scope, date, size),
  and refusal correctness.
- **R7**: THE SYSTEM SHALL support `--selftest` running on a built-in fixture
  with known expected metrics, exit 0 on match.
- **R8**: WHEN scoring, THE SYSTEM SHALL never require network access.
- **R9**: Thresholds are FROZEN in `specs/03-model-harness/design.md` before
  any model run (validity ≥ 90%; en correctness ≥ 80%; ur+ur-Latn ≥ 60%);
  the scorer SHALL report pass/fail against a supplied thresholds file, not
  hardcode them.
