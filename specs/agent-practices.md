# Agent practices — how work is done and how state persists

Committed spec. `AGENTS.md` is the entry point; this file is the contract.

## 1. Persistence principle

**The repo is the state.** A fresh agent on a fresh machine must be able to
reconstruct: what the project is (`specs/architecture.md`), where the work
stands (`specs/<milestone>/tasks.md` + `git log`), what is decided
(`design.md` + this repo's decisions), and what must never leave the machine
(`specs/handoff.md` local-only register). Nothing durable lives in agent
memory, chat history, or untracked files.

## 2. Session protocol

- **Start**: `HANDOFF.md` → `specs/architecture.md` → active milestone
  `design.md` → `tasks.md` → `git log --oneline -10`.
- **During**: keep the build green; follow the evidence rule (commands, paths,
  numbers — or mark the claim unverified).
- **End**: tick/annotate the `tasks.md` checklist for every touched task; add
  new tasks as new lines citing requirement IDs; commit labelled. The session
  summary lives in the commit messages + the updated checklist, not in chat.

### Tests and recorded fixtures (owner, 2026-12-09)

- Define tests from the behavioral contract. For new implementation, add and
  run the tests first, then change the production code to meet them. Change
  expected behavior in a test only for an owner-approved contract change.
- A recorded fixture starts with an actual tool invocation against a defined
  input. Preserve the command, relevant environment, exit status, stdout,
  and stderr. Validate stable fields structurally and use narrow regular
  expressions for variable text where useful.
- Human review is required before a recording becomes an approved regression
  fixture. Preserve the original capture and keep expectations separate from
  newly observed output. Identify performance workloads and metrics up front.

## 3. Open decisions (OD-xx)

Every `design.md` ends with a numbered OD list. Rules:

- An agent must not pick a value for an OD item silently. If a task depends on
  an OD, either (a) the owner decided it earlier (then cite where), or (b) the
  task stays blocked and the OD is surfaced in the session's commit message.
- Resolving an OD is an owner act; when resolved, `design.md` records the
  decision inline with its date and source.

## 4. Cross-platform rules

- No absolute paths in specs or code defaults; use `os.UserConfigDir()`,
  `os.UserCacheDir()`, `$XDG_RUNTIME_DIR` and document fallbacks.
- Machine-specific facts (CPU model, RAM channels, GPU absence) live in
  machine sheets under `eval/machines.md`, never in code.
- Sidecar isolation: every engine instance runs with its own
  `KENSAKU_DATA_DIR` and socket path; Elçi never assumes a system-wide Kensaku.
- Model paths are config, not constants; weights are never committed.
- Tests must pass offline: no network in unit tests; the stub engine exists
  precisely so engine-dependent logic is testable without Kensaku or models.

## 5. Reports

Long-running benchmark/eval runs write machine-readable output under `eval/`
(committed if synthetic) and human summaries under `reports/<milestone>/`
(gitignored). A report without its command line is invalid.

## 6. Upstream courtesy

Kensaku contribution surface is engine-shaped gaps only (D11): rename bug,
Urdu normalization, headless first run, config-relocation docs. The copilot
must never be proposed upstream. Patches to Kensaku, if ever carried, stay an
upstream-shaped series on the pinned tag (ADR 0001 §2.3).
