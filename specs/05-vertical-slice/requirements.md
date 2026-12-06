# Requirements — 05-vertical-slice

The first "done": one query, end to end, measured.

## The slice

- **R1**: WHEN `elci ask "documents from my exchange semester in 2026"` runs
  (against the stub engine OR a live sidecar, selected by flag), THE SYSTEM
  SHALL: route → parse (model or stub-parser) → compile filters → search via
  the engine interface → post-filter → print ranked results with metadata.
- **R2**: WHEN the slice runs against a live model, THE SYSTEM SHALL print
  the parsed filter interpretation alongside results (the "chips" idea from
  Kensaku's removed LLM feature — our version, visible by default).
- **R3**: THE SYSTEM SHALL record the run (command, model, engine, latency
  breakdown: parse/search/post-filter) to `reports/05-vertical-slice/`.
- **R4**: THE SYSTEM SHALL score the slice's parser output on the eval set's
  search_parse tasks with the same scorer as 03 (one scorer, one truth).

## Definition of done

- **R5**: The slice completes on the bench without network access beyond
  localhost (sidecar + local model only).
- **R6**: A cold-start run and a warm run are both recorded (TTFT / parse
  latency separately).

## Out of scope

GNOME surface (next milestone ladder), multi-turn conversation, arbitrary
actions beyond the whitelist (04 handles those), streaming UI.
