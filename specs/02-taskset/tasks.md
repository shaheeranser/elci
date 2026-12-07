# Tasks — 02-taskset

- [x] T1 (R1): `eval/tasks.schema.json` — kinds, langs, expect shapes
      (search-parse filters / action key+value / refusal category). *(2026-12-06)*
- [x] T2 (R1,R2): `eval/whitelist.json` — the gsettings action whitelist
      (theme, dark-style, accent, wallpaper-ish read-only first pass; every
      action task must reference a listed key). *(2026-12-06)*
- [x] T3 (R3,R4,R5): `eval/tasks.seed.jsonl` — 23 seed tasks (en 14, ur 4,
      ur-Latn 5; search_parse 16, action 3, refusal 4), parse-checked.
      *(2026-12-06; now fully schema-validated by T4. 2026-12-07: date-relative
      tasks rewritten to OD-06 calendar semantics.)*
- [x] T4 (R2): full schema validation of the seed set (validate `expect`
      shapes per kind against tasks.schema.json, not just JSON-parse).
      *(2026-12-07: `eval/validate_tasks.py` — stdlib JSON-Schema subset
      validator + unique-id and whitelist cross-checks; `--selftest` proves
      good fixtures pass and kind/shape/whitelist/additionalProperties
      violations fail. `tasks.schema.json` gained a top-level `oneOf` coupling
      each `kind` to its `expect` shape (an `action` task could otherwise carry
      a `search_parse` expect). All 23 seed tasks validate.)*
- [x] T5 (R6,R7,R8): `eval/score_tasks.py` — offline scorer: schema-validity,
      per-field correctness (normalized), refusal correctness, per-kind and
      overall tables, `--selftest` fixture, thresholds passed via file.
      *(2026-12-06; `--selftest` verified passing in the kickoff-session
      audit — `python3 eval/score_tasks.py --selftest` → `selftest PASSED`;
      the earlier threshold-assertion bug has been fixed.)*
- [x] T6 (R9): `eval/thresholds.gate2.json` — frozen Gate-2 thresholds
      (referenced by 03's design before any model run). *(2026-12-06)*
- [x] T7: grow the seed set to 50–100 tasks (owner-authored additions
      preferred; agent drafts in `eval/tasks.draft.jsonl` for review).
      *(2026-12-07: agent-authored 34 tasks (t024–t057) promoted directly into
      `tasks.seed.jsonl` **under owner direction in-session** rather than
      routed through `eval/tasks.draft.jsonl`; the commit diff is the review
      surface, and further owner-authored additions toward 100 remain welcome.
      The set is now 57: en 31 / ur 13 / ur-Latn 13; search_parse 39 / action 9
      / refusal 9. New coverage: previously-untested whitelist keys
      (`gtk-theme`, `text-scaling-factor`), the `limit` field, directional
      before/since date bounds (contrast with OD-06 closed periods), and
      Urdu-script action/refusal tasks. All 57 validate; a satisfied-prediction
      run scores 1.000 and clears both Gate-2 gates.)*
- [x] T8: baseline copy of research-repo `eval-set.jsonl` cross-references
      (q001–q008 map onto search_parse tasks) — document the mapping in
      `eval/README.md`. *(2026-12-07: q001–q008 → t001/t002/t009/t010/t003/
      t004/t006/t007/t013/t020 mapping table in `eval/README.md`; also
      records which seed tasks have no research-set counterpart.)*

## Resolved decisions

- **OD-06 (date grounding) — RESOLVED 2026-12-07 (owner).** Calendar
  boundaries, both bounds, per-task `reference_date` with `--reference-date`
  fallback. See `design.md` "Open decisions". Seed date tasks rewritten to the
  uniform rule; `eval/run_tasks.py` honors a per-task anchor;
  `tasks.schema.json` carries the optional field.

## Session log

- **2026-12-07** — milestone 02 worked to completion: OD-06 surfaced to the
  owner and resolved (calendar boundaries, both bounds, per-task anchor);
  T4 added `eval/validate_tasks.py` (stdlib schema validator, kind-coupled
  schema, CI-wired) and T8 documented the q001–q008 mapping. T7 grew the seed
  from 23 to 57 tasks (t024–t057, agent-authored under owner direction). All
  gates green: `go build/vet/test`, `score_tasks.py --selftest`,
  `validate_tasks.py --selftest`, seed validation, and a perfect-prediction run
  at 1.000. Milestone 02's task list (T1–T8) is complete; like milestone 01 it
  awaits owner review before being marked complete (the session does not
  self-approve milestone completion).

## Completion

- **Owner review 2026-12-07:** milestone 02 approved ("lgtm") and marked
  complete.
