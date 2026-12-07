# AGENTS.md

Instructions for AI coding agents working in this repository. Tool-agnostic:
nothing here assumes a particular agent product, vendor, or editor.

The committed, authoritative standards are
[`specs/style-guide.md`](specs/style-guide.md) (how code should read),
[`specs/agent-practices.md`](specs/agent-practices.md) (how work is done and
how state persists across sessions), and
[`specs/architecture.md`](specs/architecture.md) (what the system is). Start
with [`specs/handoff.md`](specs/handoff.md) — summarized in
[`HANDOFF.md`](HANDOFF.md) — if you are a fresh session on a fresh machine.

If your mission is to survey what open source could replace a component, read
[`specs/research-brief.md`](specs/research-brief.md) first — it is a
self-contained brief (surfaces, sub-agent design, model assignment, output
format). If your mission is coding, you do not need it.

## Session protocol (the persistence contract)

1. **On session start**: read `HANDOFF.md` → `specs/architecture.md` → the
   current milestone's `design.md` and `tasks.md`. `HANDOFF.md` says which
   milestone is active; `git log --oneline -10` confirms where the work stands.
2. **On session end**: update the current `tasks.md` checklist (tick or annotate
   every task you touched), append one dated entry to it if you added tasks,
   and leave the build green. A session that does not update the spec tree
   did not, for project purposes, happen.
3. **Open decisions are never silently resolved.** Every `design.md` ends with
   a numbered `OD-xx` list. If your work depends on one, surface it in your
   report and leave it open unless the owner has decided it.

## The evidence rule

Claims about the world (benchmark numbers, upstream behavior, library facts)
require sources: a command run, a file path, a URL. A claim without evidence
is treated as unverified and marked as such, not asserted.

## Build, test, verify

```sh
go build ./... && go vet ./... && go test ./...
python3 eval/score_tasks.py --selftest
python3 eval/validate_tasks.py --selftest
python3 eval/validate_tasks.py --tasks eval/tasks.seed.jsonl --whitelist eval/whitelist.json
```

All must pass before a change is done. Hooks enforce this: activate with
`git config core.hooksPath scripts/hooks`.

## Language and stack

Go (module `github.com/shaheeranser/elci`). Standard library first; every new
dependency is recorded in `specs/architecture.md` §7 with its license before
it is imported. Engine-side work (Kensaku, Rust) lives upstream or in
sidecars — this repo stays cgo-free and dependency-light.

## Commit hygiene

No `Co-authored-by` trailers for agents or tooling; commits reflect the humans
responsible. Small, labelled commits (`feat(scope):`, `fix(scope):`,
`docs:`, `test:`, `chore:`, `refactor:`, `ci:`). Build green at every commit.
