# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- CI dependencies updated: `actions/checkout` from v4 to v6 and
  `actions/setup-go` from v5 to v6.

## [0.1.0] - 2026-06-14

Initial open-source ALA release.

### Added

- `ala optimize` — rewrites mixed-language developer prompts into concise,
  structured English via a local Ollama model. It reads input from an argument, 
  `--file`, or stdin. The optimized prompt is written to stdout; metrics and 
  warnings are written to stderr.
- `/ala` Claude Code skill — runs `ala optimize --skill-mode --fail-closed`
  before Claude receives the task prompt, forwarding only valid optimized output.
  Plain prompts and ordinary file paths are supported; prompts with shell
  commands or special characters should use standalone `ala optimize`.
- Protected spans — code blocks, inline code, stack traces, URLs, emails,
  environment variables, annotations, dotted fully qualified names, SQL, JSON,
  CLI commands, logs, identifiers, configuration keys, and file paths are
  protected before inference and restored afterward with validation. In `/ala`
  skill mode, ordinary file paths remain visible to the local model and are
  soft-validated afterward.
- Deterministic, rule-based intent detection for `bugfix`, `feature`,
  `architecture_review`, `refactoring`, `testing`, `documentation`, and `generic`,
  with optional per-intent section headings. The `--intent` option forces a type.
- Safe fallback behavior: on Ollama failure, timeout, empty output, or failed span
  validation, standalone `ala optimize` returns the original input unchanged.
  In `/ala` skill mode, fail-closed behavior emits no prompt text so raw input is
  not forwarded into Claude's task context.
- Token estimates via `tiktoken` using `cl100k_base`, reported to stderr only.
- `install`, `uninstall`, and `update` commands for the `/ala` skill and CLI
  maintenance. `ala install` installs only the skill and prints an opt-in hint
  for response translation.
- Optional response translation (experimental): `ala tr` can translate English
  text manually, and `ala tr hook install` can install a disabled-by-default
  Claude Code Stop hook that appends a translated copy of Claude's final answer.
  It supports 13 target languages.
- `config init`, `config validate`, `doctor`, `models test`, `logs`, and
  `version` commands.

[Unreleased]: https://github.com/IhorShulha8/ala/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/IhorShulha8/ala/releases/tag/v0.1.0
