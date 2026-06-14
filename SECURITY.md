# Security Policy

## Supported versions

ALA is pre-1.0. Security fixes are applied to the latest released version only.

| Version | Supported |
| ------- | --------- |
| 0.1.x   | ✅        |

## Reporting a vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Instead, report them privately by email to **ihorshulha.dev@gmail.com**, or via
GitHub's [private vulnerability reporting][advisory] for this repository. Include:

- a description of the issue and its impact,
- steps to reproduce, and
- any relevant configuration or logs (redact secrets first).

You can expect an acknowledgement within a few days. Once a fix is available, we
will coordinate a disclosure timeline with you.

[advisory]: https://github.com/IhorShulha8/ala/security/advisories/new

## Security model

ALA is designed to minimize attack surface:

- It runs **locally** and is **stateless** — no database, no background daemon,
  no persistent state.
- It performs **no network calls** other than to the configured local Ollama
  endpoint.
- It collects **no telemetry** and sends no data to third parties.
- Untrusted prompt text is treated as data: protected spans (code, paths, URLs,
  stack traces) are extracted and restored verbatim, never executed.

The most security-relevant guarantees to preserve are the output-channel
discipline (only the optimized prompt reaches stdout) and the safe-fallback
behavior (corrupted output is never emitted). See
[CONTRIBUTING.md](CONTRIBUTING.md) for details.
