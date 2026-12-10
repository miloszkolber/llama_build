# Add an optional xe-serve endpoint to Gate

## Why

xe-serve can serve Qwen4 on the same GPU used by llama and Whisper, but a separate port does not isolate GPU memory. Reuse Gate's existing cold-start and idle-stop lifecycle without changing the existing default routes or allowing overlapping GPU residency with xe-serve.

## What Changes

- Add an opt-in third persistent-proxy backend for xe-serve.
- Reject conflicting requests while a peer runtime is running or starting. Do not stop a peer to satisfy a request.
- Keep CPU routing, changes to llama/Whisper concurrency, and host deployment settings outside the repository change.
