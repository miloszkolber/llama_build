# Verification

The development container passed `go test -race -timeout 120s ./...`, `go vet ./...`, `bun scripts/check-docs.mjs` and strict OpenSpec validation. Tests exercise two HTTP upstreams, model selection, streaming, failed peer stop, invalid configuration and legacy admission.

The local inference image passed the standalone health check. Discovery listed both models without startup. Three live chat completions returned the expected model IDs and answer while switching in both directions. An overlapping model switch returned 503 and the ongoing stream delivered its terminal event. The existing handoff container was not changed. No registry publication or new handoff deployment was performed.
