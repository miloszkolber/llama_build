# Whisper runtime

## Purpose

Serve whisper.cpp transcription on Intel GPUs through the shared minimal shell-free SYCL server image with environment-driven model, language and VAD selection.

Source: [server image](../../../docker/server.Dockerfile), [entrypoint](../../../cmd/whisper/), [probe](../../../cmd/probe/). Checks: final-image `--help` smoke check and SYCL transcription acceptance (WAV/MP3 fixtures, VAD behavior). Build checks alone do not establish transcription fidelity.

## Requirements

### Requirement: SYCL-only transcription build

The shared server image SHALL build whisper-server with the SYCL backend and FFmpeg support, linking ggml statically, without Vulkan code paths.

#### Scenario: Build flags
- **WHEN** the server image compiles the resolved whisper.cpp source
- **THEN** CMake enables `GGML_SYCL` with FFmpeg support, 16-bit SYCL math disabled, native tuning disabled and dev/test builds disabled, and targets `whisper-server`
- **AND** no Vulkan toolkit or driver stage is part of this image

### Requirement: Shell-free entrypoint with VAD guard

The image entrypoint SHALL translate environment settings into whisper-server arguments and enable VAD only when a nonempty VAD model file is present.

#### Scenario: VAD selection
- **WHEN** `WHISPER_VAD_ENABLED=1` with a nonempty file at `WHISPER_VAD_MODEL`
- **THEN** the entrypoint passes `--vad`, `--vad-model` and `--vad-threshold` to whisper-server
- **AND** when the VAD model is missing or empty, it logs that VAD is disabled and starts without VAD flags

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

### Requirement: Speech-preserving VAD default

The example configuration SHALL default to the VAD threshold that preserves negation in the accepted fixtures.

#### Scenario: Threshold default
- **WHEN** the example `.env` is used without overrides
- **THEN** `WHISPER_VAD_THRESHOLD` is `0.5`
- **AND** the accepted WAV and MP3 fixtures transcribe with VAD enabled

### Requirement: Empty VAD output is a valid transcription

The Whisper server SHALL handle automatic language detection when VAD finds no speech without dereferencing an invalid language ID or returning an internal server error.

#### Scenario: Silent audio with verbose JSON
- **GIVEN** VAD is enabled and an audio input contains no detected speech
- **WHEN** a client requests a `verbose_json` transcription with automatic language detection
- **THEN** the server returns a successful JSON response with empty text and no segments
- **AND** unknown detected language is represented as `unknown` with probability zero

### Requirement: Silent automatic language is not guessed

The Whisper server SHALL NOT report an arbitrary language for an empty automatic-language transcription in verbose JSON.

#### Scenario: Automatic language with no segments
- **GIVEN** a client requests automatic language detection and the transcription has no segments
- **WHEN** the server returns verbose JSON
- **THEN** its `language` field is `unknown`

#### Scenario: Explicit language with no segments
- **GIVEN** a client requests an explicit supported language and the transcription has no segments
- **WHEN** the server returns verbose JSON
- **THEN** its `language` field continues to report that requested language
