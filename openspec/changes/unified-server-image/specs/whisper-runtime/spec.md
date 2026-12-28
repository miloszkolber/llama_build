## RENAMED Requirements

- FROM: `### Requirement: Vulkan-only transcription build`
- TO: `### Requirement: SYCL-only transcription build`

## MODIFIED Requirements

### Requirement: SYCL-only transcription build

The shared server image SHALL build whisper-server with the SYCL backend and FFmpeg support, linking ggml statically, without Vulkan code paths.

#### Scenario: Build flags
- **WHEN** the server image compiles the resolved whisper.cpp source
- **THEN** CMake enables `GGML_SYCL` with FFmpeg support, 16-bit SYCL math disabled, native tuning disabled and dev/test builds disabled, and targets `whisper-server`
- **AND** no Vulkan toolkit or driver stage is part of this image

### Requirement: Shell-free read-only runtime

The Whisper runtime SHALL run through the image's `/app/whisper-entrypoint` override, read-only as UID/GID 1000 with a static probe health check, a writable compiler-cache mount and a read-only models mount. The deployment example SHALL NOT publish a container health status for it, because the gate owns its lifecycle.

#### Scenario: Runtime boundary
- **WHEN** the published image runs with the example Compose settings
- **THEN** its entrypoint is `/app/whisper-entrypoint`, its root filesystem is read-only, and a stopped runtime reports no health status instead of a false failure
- **AND** a container run without the example Compose override still reports its own health through `/app/probe whisper` against `/health`
- **AND** the compiler cache at `/home/runtime/.cache` is writable by UID 1000 and the models directory is mounted read-only
- **AND** the render device and group are provided by the host
- **AND** the unsupported shell-based `--convert` path is not offered

#### Scenario: Transcription accepted through the gate
- **WHEN** the runtime is stopped and a transcription request arrives
- **THEN** gate starts it, waits for its `/health`, proxies the request, and the deployed check transcribes its fixture without an unexpected transcript
