# Post-Release Notes & Roadmap

A working list of known limitations and deferred work to refine after the
initial public release. This is intentionally lightweight — items graduate into
issues when they're picked up.

## Known limitations (v0.1.0)

- **Token counts are estimates.** Reduction is measured with `tiktoken`
  (`cl100k_base`) and is a local approximation. It does not match any specific
  provider's tokenizer or billing — never presented as exact savings.
- **Placeholder survival depends on the local model.** A small model can
  occasionally mangle a `__ALA_PROTECTED_NNN__` placeholder. When that happens
  ALA safely falls back to the raw input rather than emitting corrupted output,
  so correctness holds, but the optimization is skipped for that prompt.
- **Scaffolding degrades on heavily-protected input.** Protected spans reach the
  model as opaque placeholders, so for inputs that are almost entirely code or a
  bare stack trace, the model positions placeholders by surrounding context only
  and structural headings add little.
- **Requires a running Ollama instance.** Without local inference ALA can only
  pass the original input through unchanged.

## Deferred / out of scope for the MVP

These were considered and intentionally left out to keep the tool small. Revisit
only with a concrete need:

- MCP server integration, response adaptation/translation, clipboard interception,
  and graph-indexed memory.
- Background daemon and any persistent state — ALA stays stateless.
- Hook-based prompt replacement (hooks remain for observability only).
- Tier-3 protected-span extraction (bare identifiers, un-fenced CLI commands);
  currently handled via the model's system instruction rather than extraction.
- A configurable inference timeout (hard-coded to 60s today).
- Additional tokenizer profiles beyond `cl100k_base`.
- Additional execution modes (`mcp`, `hook-observability`) — validated as
  post-MVP and rejected for now.

## Build & distribution

- Cross-compiled release binaries (`linux/amd64`, `darwin/arm64`,
  `darwin/amd64`, `windows/amd64`) and a tagged GitHub release are not yet
  produced. Add a release workflow when the first version is cut.

## Project history

The detailed design rationale — functional specification, locked architectural
decisions, and the implementation plan — is preserved in the repository's git
history from before the public release. It was removed from the working tree to
keep the published surface focused.
