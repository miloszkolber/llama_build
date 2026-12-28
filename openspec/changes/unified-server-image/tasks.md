# Tasks

- [x] 1.1 Add `docker/server.Dockerfile` with shared Intel deps, separate static SYCL llama and Whisper builds, one merged rootfs and an auto-detecting probe; remove the two old Dockerfiles.
- [x] 1.2 Make release resolution stable-only for both upstreams, resolve both in one `server` component, and keep driver resolution with a combined version tag and fingerprint.
- [x] 1.3 Update the build workflow matrix, schedules, build args, smoke checks (llama settings, both ELF closures, SYCL strings in both binaries, Whisper help) and publication naming.
- [x] 1.4 Update Python policy/fingerprint/base-image tests and the deployment example (shared image, Whisper entrypoint and cache mount, no Vulkan selector).
- [ ] 1.5 Run Go, Python, documentation and Compose checks; build on GitHub Actions and confirm the published digest and labels.
- [ ] 1.6 Qualify the published image isolated on Intel hardware: llama generation, Whisper speech, automatic language detection and empty-VAD language fields.
- [ ] 1.7 Deploy to the stopped runtimes, verify through the gate and idle release, record rollback digests, then archive this change.
