# Verification evidence

The Go test suite, `go vet ./...` and `go test -race ./cmd/gate` passed with the optional route still disabled by default. Added tests check start admission in both directions, concurrent conflicting cold requests, Docker inspection errors, unchanged llama/Whisper coexistence, and admission after the blocking runtime is stopped. The race check initially found a test-only mutex shadow in the discovery fixture. The fixture now reads fake Docker state under the mutex used by its writers.

Built the Gate image from its Dockerfile and passed its standalone `--health` check. Separately ran it against three disposable HTTP runtime containers using Docker and loopback. Health did not wake any runtime. A streamed response survived competing requests, both competing listeners returned 503 without starting their runtime, and the xe route returned 503 while the llama fixture was resident. Idle stop and cold-start recovery worked in both directions. The fixture handled SIGTERM explicitly to test normal stop rather than Docker's forced-stop grace period.

The host model benchmark and production acceptance are separate from these Gate checks.
