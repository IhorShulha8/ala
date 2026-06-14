# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

Initial MVP, targeting the `0.1.0` release.

### Added

- `ala optimize` — rewrites mixed-language (Ukrainian/Russian + English) developer
  prompts into concise English via a local Ollama model, reading input from an
  argument, `--file`, or stdin. Only the optimized prompt goes to stdout.
- Protected spans — code blocks, inline code, stack traces, URLs, emails, env
  vars, annotations, dotted FQNs, SQL, and JSON are extracted before inference and
  restored verbatim afterward with strict order validation.
- Deterministic, rule-based intent detection (`bugfix`, `feature`,
  `architecture_review`, `refactoring`, `testing`, `documentation`, `generic`)
  with optional per-intent section headings; `--intent` forces a type.
- Safe fallback — on Ollama failure, timeout, empty output, or failed span
  validation, the original input is returned unchanged.
- Token estimates via `tiktoken` (`cl100k_base`), reported on stderr only.
- `/ala` Claude Code skill plus `install`/`uninstall`/`update` commands.
- Opt-in, off-by-default response translation via a Claude Code Stop hook
  (`ala tr`), supporting 13 target languages.
- `config init`/`config validate`, `doctor`, `models test`, and `logs` commands.
