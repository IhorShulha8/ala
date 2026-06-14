# Contributing to ALA

Thanks for your interest in improving ALA! This document explains how to build,
test, and propose changes.

## Code of Conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md). By
participating, you agree to uphold it.

## Getting started

ALA is a single Go module with no runtime dependencies beyond a local
[Ollama](https://ollama.com) instance for the integration tests.

```bash
git clone https://github.com/IhorShulha8/ala.git
cd ala
make build        # produces bin/ala
make test         # unit tests; no Ollama required
```

To run the optional end-to-end suite you need Ollama running with the default
model pulled:

```bash
ollama pull qwen2.5:7b
make test-integration
ALA_OLLAMA_QUALITY_TESTS=1 make test-integration
```

The integration tests skip themselves automatically when Ollama is unreachable
or the configured model is not installed, so they never fail for environmental
reasons.

## Development workflow

1. Fork the repository and create a topic branch off `main`.
2. Make your change with accompanying tests.
3. Run the checks below — they must all pass.
4. Open a pull request describing the change and the motivation.

### Required checks

```bash
gofmt -l .        # must print nothing (run `gofmt -w .` to fix)
go vet ./...
go test ./...
```

CI runs the same checks on every pull request.

## Design principles

ALA deliberately stays small. Please keep changes aligned with these principles:

- **YAGNI / start simple** — add complexity only when a concrete current need
  requires it.
- **Rule of three** — don't extract a shared abstraction until the same shape
  appears at least three times.
- **Obvious Go** — prefer boring, idiomatic, readable code over cleverness.
- **No new dependencies** without a clear justification. ALA ships as a single
  static binary and uses only the standard library plus a tokenizer.

## Invariants you must not break

A few constraints are the whole point of the project. A change that violates any
of them will be rejected:

1. **stdout carries only the optimized prompt.** Metrics, warnings, and
   diagnostics go to stderr or logs. In Claude Code skill mode, stdout is fed
   straight into the model's task prompt, so any leakage corrupts it.
2. **Safe fallback over corruption.** If inference fails, times out, or
   restoration validation fails, ALA returns the original input unchanged — it
   never emits partial or corrupted output.
3. **Protected spans are preserved exactly.** Code, identifiers, paths, URLs,
   stack traces, etc. are extracted before the model runs and restored verbatim
   afterward, with strict validation.
4. **Token reduction is the primary goal.** Structuring/scaffolding is secondary
   and must never increase the net token count versus a plain translated prompt.

## Reporting bugs and requesting features

Please use the GitHub issue templates. Include your OS, Go version, ALA version
(`ala version`), and the output of `ala doctor` when relevant.

## Security issues

Do not open public issues for security problems. See [SECURITY.md](SECURITY.md).

## License

By contributing, you agree that your contributions will be licensed under the
[MIT License](LICENSE).
