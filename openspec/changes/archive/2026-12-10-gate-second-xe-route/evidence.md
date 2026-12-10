# Verification evidence

`go test ./...`, `go vet ./...`, and `go test -race ./cmd/gate` passed. Tests exercised the second route independently and together with the original route, settings and port collision errors, simultaneous conflicting cold starts, both directions of mutual exclusion, and unchanged llama and Whisper coexistence.

`bun scripts/check-docs.mjs` and pinned OpenSpec strict validation passed. The repository Dockerfile built successfully and the image passed its standalone `--health` smoke check. These checks cover Gate behavior and packaging. Real model inference and host deployment lifecycle are verified separately.
