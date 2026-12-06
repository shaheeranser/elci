# Requirements — 00-scaffolding

EARS-style acceptance criteria. IDs are stable; tasks cite them.

## Repository state

- **R1**: WHEN a fresh clone is opened, THE SYSTEM SHALL provide, in committed
  files only, enough information for an agent to reach a green build
  (AGENTS.md → HANDOFF.md → specs).
- **R2**: WHEN `go build ./...` runs on Go 1.22+, THE SYSTEM SHALL compile with
  zero external module dependencies (stdlib only for this milestone).
- **R3**: WHEN `go vet ./...` runs, THE SYSTEM SHALL report no findings.
- **R4**: WHEN `go test ./...` runs offline, THE SYSTEM SHALL pass all tests
  without network access.

## Hooks

- **R5**: WHEN `git config core.hooksPath scripts/hooks` is set, THE SYSTEM
  SHALL reject commits whose message does not match
  `^(feat|fix|docs|test|chore|refactor|ci)\([a-z0-9-]+\): .+|^docs: .+|^chore: .+`.
- **R6**: WHEN a commit is made with hooks active, THE SYSTEM SHALL refuse
  commit messages containing `Co-authored-by`.

## CI

- **R7**: WHEN a push occurs, CI SHALL run build, vet, test, and the scorer
  selftest, mirroring the local hooks.

## Handoff

- **R8**: WHEN a fresh session reads only `HANDOFF.md`, it SHALL be able to
  name the active milestone, the next task, and the local-only register items
  (handoff drill, executed at milestone close).
