# llama_build

One shell-free `ghcr.io/miloszkolber/server` image supplies llama.cpp and whisper.cpp with Intel SYCL. Each executable links its own ggml. The two containers share the image, not their lifecycle or compiler caches.

[Gate](https://github.com/miloszkolber/service_build/tree/main/gate) starts each runtime on demand and stops it when idle.

Behavior changes follow the [spec-driven workflow](openspec/README.md#working-a-change).

## Use

```sh
cp compose/.env.example compose/.env
cp compose/models.ini.example compose/models.ini
# Edit registry, model/cache paths and device/socket group IDs.
docker compose -f compose/docker-compose.yaml --profile runtime create
docker compose -f compose/docker-compose.yaml up -d llama
```

One `.env` carries native llama `LLAMA_ARG_*` settings, `WHISPER_*` settings translated by the Go entrypoint, and gate settings.

Compose always pulls remote images. Runtimes use read-only root filesystems with writable `/tmp`; the example disables their container health checks, because the gate waits for the runtime's `/health` before proxying and Docker reports any stopped container as unhealthy. Both runtime cache mounts must be writable by UID 1000. The image's probe health check follows PID 1, so it reports llama or Whisper depending on the entrypoint in use. Gate `--health` checks binary execution, not backend readiness. The Docker socket grants gate control of the host daemon.

## Builds

GitHub Actions checks stable llama.cpp and whisper.cpp releases daily at 02:00 Europe/Warsaw. Nightlies and prereleases are excluded. Scheduled builds skip unchanged inputs, including both source revisions, base digests, driver packages and build files. Manual dispatch accepts `llama:v1.2.0,whisper:v1.9.6` or either stable tag alone.

Relevant pushes and pull requests build and smoke-test both entrypoints. Only default-branch non-PR runs publish the tested image as `latest` and `llama-<tag>-whisper-<tag>`. Use the digest for exact rollback. Gate is built separately in `service_build`.

## Develop

`docker/` holds image builds, `cmd/` the dependency-free Go services, `scripts/` release and dependency resolution plus rootfs assembly, and `compose/` the deployment example.

```sh
go test ./... && go vet ./...
python3 -m unittest discover -s tests
```

Whisper links FFmpeg libraries and its shell-based `--convert` is unsupported. The server image's default entrypoint is llama-server; Whisper containers override the entrypoint with `/app/whisper-entrypoint`. GPU performance, transcription fidelity and idle DRM release need dedicated acceptance tests beyond build checks.

## Documentation

[`openspec/`](openspec/README.md) is the single planning tree: implemented [contracts](openspec/specs/), scoped [changes](openspec/changes/) and the [deferred backlog](openspec/backlog.md).
