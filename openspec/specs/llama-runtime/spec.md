# llama runtime

## Purpose

Serve llama.cpp inference on Intel GPUs through the shared minimal shell-free SYCL server image with independently verifiable device discovery.

Source: [server image](../../../docker/server.Dockerfile), [rootfs assembly](../../../scripts/collect-rootfs.py), [probe](../../../cmd/probe/). Checks: final-image smoke checks, SYCL device listing and GPU inference acceptance (embeddings, code, vision, OCR, concurrency). Build checks alone do not establish performance, quality or full-context parity.

## Requirements

### Requirement: SYCL-only Intel build

The shared server image SHALL build llama-server with the SYCL backend, without the UI, linking ggml statically so llama-server and whisper-server from different ggml revisions coexist in one image.

#### Scenario: Build flags
- **WHEN** the server image compiles the resolved llama.cpp source
- **THEN** CMake enables `GGML_SYCL` with 16-bit support and statically links the ggml backends, and disables native tuning, UI build and prebuilt UI
- **AND** whisper-server is compiled in a separate stage from the whisper.cpp source and shares only the oneAPI and driver runtime libraries

### Requirement: Discoverable oneAPI and ICD runtime

The packaged image SHALL resolve its copied oneAPI libraries and the relocated OpenCL ICD driver target at container startup. Driver collection MUST preserve the build loader's preferred library for each SONAME, including vendor libraries installed outside distribution library directories.

#### Scenario: Device discovery
- **WHEN** the final image runs `--list-devices` with Intel DRM devices and the render group
- **THEN** it reports the Intel GPU as `SYCL0` instead of rejecting `LLAMA_ARG_DEVICE=SYCL0`
- **AND** the ELF loader lists `/app/llama-server` without missing dependencies

#### Scenario: Vendor IGC takes precedence
- **GIVEN** the build loader prefers the matched vendor IGC over a stale distribution copy with the same SONAME
- **WHEN** runtime libraries are collected
- **THEN** the final image contains the preferred vendor IGC rather than silently reverting to the stale copy

### Requirement: Shell-free read-only runtime

The llama runtime SHALL run read-only as UID/GID 1000 with a static probe health check and a writable cache mount. The deployment example SHALL NOT publish a container health status for it, because the gate owns its lifecycle.

#### Scenario: Runtime boundary
- **WHEN** the published image runs with the example Compose settings
- **THEN** its entrypoint is `/app/llama-server`, its root filesystem is read-only, and a stopped runtime reports no health status instead of a false failure
- **AND** a container run without the example Compose override still reports its own health through `/app/probe llama` against `/health`
- **AND** `/home/runtime/.cache` is writable by UID 1000 for the model cache
- **AND** Intel render devices and the render group are provided by the host

#### Scenario: Gate readiness without container health
- **WHEN** a real request arrives while the runtime is stopped
- **THEN** gate starts it, waits for its `/health` to answer within the startup timeout, and proxies the request

### Requirement: Environment-driven server identity

The llama server SHALL listen on the configured loopback host and port with Level Zero device selection by default.

#### Scenario: Default identity
- **WHEN** no environment override is supplied
- **THEN** the image defaults to host `127.0.0.1`, port `9668` and `ONEAPI_DEVICE_SELECTOR=level_zero:0`
- **AND** `.env` overrides such as `LLAMA_ARG_PORT` select the effective ports

### Requirement: Explicit GPU oneDNN build dependency

The server image SHALL compile its SYCL backends with Deep Learning Essentials and an explicitly version-pinned, SHA256-verified Intel GPU oneDNN installer, independently of the compiler bundle. oneDNN support MUST remain enabled.

#### Scenario: Dependency installation
- **WHEN** the server build installs its standalone oneDNN dependency
- **THEN** a checksum mismatch prevents installation and image publication
- **AND** the build requests GPU oneDNN support rather than silently disabling it
- **AND** the final image retains the standalone oneDNN license and third-party notices

#### Scenario: Final-image dependency closure
- **WHEN** the final image checks llama-server with its ELF loader
- **THEN** its linked oneDNN and other runtime dependencies resolve without missing libraries
