# Requirements — 04-orchestrator-core

Implementation begins after 03's first real model run. Model selection is OD-08.

## Config

- **R1**: THE SYSTEM SHALL load config with precedence flag > env (`ELCI_*`)
  > file > default, and write defaults atomically on first run (watcher
  pattern; format per OD-02).
- **R2**: THE SYSTEM SHALL store the engine endpoint + token path and the
  model target + keep-alive as config, never constants.

## Intent router

- **R3**: THE SYSTEM SHALL route an input to `search_parse` / `action` /
  `refusal` deterministically first (rules, then parser) — the LLM refines,
  it does not decide the route alone (kickoff D4).
- **R4**: WHEN the router is uncertain, THE SYSTEM SHALL default to the
  safer interpretation (search, not action).

## Alias table

- **R5**: THE SYSTEM SHALL store user-confirmed aliases (term → expansions)
  applied before parsing; system-suggested aliases are proposals until
  confirmed (kickoff invariant).
- **R6**: WHEN Kensaku-side aliases also match, the orchestrator SHALL record
  the double-expansion in debug output (probe task from the ADR review).

## Actions

- **R7**: WHEN an action request resolves, THE SYSTEM SHALL map it ONLY to
  keys in `eval/whitelist.json`, require confirmation for anything beyond
  read-only, and refuse free-form shell (kickoff D4).
- **R8**: WHEN an action executes, THE SYSTEM SHALL report the exact command
  and result in the CLI output (auditable by default).

## Daemon

- **R9**: THE SYSTEM SHALL run as a user daemon (systemd user unit later;
  foreground `serve` mode for development) exposing the unix-socket control
  plane (watcher `internal/api` pattern).
- **R10**: WHEN the sidecar engine is down, the daemon SHALL supervise
  restart (backoff) and reflect engine state in `State` responses; soft
  priorities only (D14).

## Language normalisation

- **R11** (follow-up, scoped in design.md): THE SYSTEM SHALL normalise
  Roman-Urdu / transliterated input to a canonical form in code before the
  parser (not rely on the model), reusing an existing transliteration or Urdu
  NLP implementation rather than writing one, with its licence recorded in
  `specs/architecture.md` §7. Acceptance is measured in the 03 harness on the
  frozen seed set: ur-Latn correctness improves with no English regression.
  Library choice, target form, and storage (config alias table vs constant)
  are left open pending a licence + quality check.

## Parser output normalisation

- **R12**: WHEN a parser returns a search or desktop action interpretation,
  THE SYSTEM SHALL apply known extension defaults, user-confirmed scope
  aliases, OD-06 calendar bounds, and known desktop value conventions before
  consumption. The same rules SHALL be exercisable on stored predictions
  against the frozen task set. Action permissions remain governed by R7.
