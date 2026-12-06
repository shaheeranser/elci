# Handoff spec

`HANDOFF.md` (repo root) is the human-readable index of this contract. This
spec defines what the handoff must contain and how it stays true.

## 1. Requirements

- **H1**: A fresh session (same machine or new machine) must reach a working
  state by reading only committed files, in the order: `HANDOFF.md` →
  `AGENTS.md` → `specs/architecture.md` → active milestone docs.
- **H2**: The handoff must name the active milestone, the next open task, and
  the open OD list — and these must be derivable from committed files alone.
- **H3**: Everything machine-private (real corpus, model weights, personal
  paths) must be listed in the local-only register with its on-disk location
  and an explicit never-commit warning.
- **H4**: No private data may ever enter the repo: no real corpus content, no
  absolute home paths in committed files (owner name in module paths excepted
  — it is public already), no CNIC-derived text or images.
- **H5**: Cross-platform: a session on a different OS/distro must be able to
  build and test (Go toolchain only; sidecars optional for unit tests).

## 2. Update protocol

The "Current state" block of `HANDOFF.md` is updated by the agent at session
end: active milestone, next task, OD status. Drift between `HANDOFF.md` and
`tasks.md` is a bug — `tasks.md` is the source of truth, `HANDOFF.md` the
index. Pre-commit may warn (not fail) on drift.

## 3. Verification (the handoff drill)

Once per milestone: clone to a scratch directory, follow `HANDOFF.md` only,
and confirm a cold session can state milestone, next task, and eval commands
without asking the owner. Record the drill in the milestone's `tasks.md`.
