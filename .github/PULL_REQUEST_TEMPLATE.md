<!-- Thanks for contributing to ALA! Please fill out the sections below. -->

## Summary

<!-- What does this change do, and why? -->

## Related issues

<!-- e.g. Closes #123 -->

## Checklist

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...` passes
- [ ] `go test ./...` passes
- [ ] I added or updated tests for my change
- [ ] My change preserves the core invariants (stdout carries only the optimized
      prompt; safe fallback over corrupted output; protected spans restored
      verbatim; net token count never increased) — see CONTRIBUTING.md
