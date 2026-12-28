# Publish one unified SYCL server image

## Why

`llama_runtime` and `whisper_runtime` are separate images with separate driver and toolkit stacks. The Whisper image is Vulkan-only because a standalone SYCL Whisper image would duplicate the multi-GB oneAPI runtime the llama image already carries. Sharing one image makes SYCL Whisper — measured roughly 25–35% faster warm than the custom Vulkan build on the B50 — available at the marginal cost of the Whisper binary and its FFmpeg libraries.

The llama resolver also falls back to nightly `b…` prereleases when no stable release qualifies. Only stable releases are wanted.

## What Changes

- Replace `docker/llama.Dockerfile` and `docker/whisper.Dockerfile` with one `docker/server.Dockerfile` publishing `ghcr.io/miloszkolber/server`. Both servers link ggml statically, so the two different ggml revisions coexist in one rootfs without library SONAME collisions. The image keeps llama-server as its default entrypoint; Whisper runs through its existing Go entrypoint override.
- Resolve only stable llama.cpp and whisper.cpp releases. Nightly `b…` tags never qualify, including as explicit overrides.
- Build the server image daily; unchanged inputs still skip. Tag it `llama-<tag>-whisper-<tag>` and record both source commits as OCI labels.
- Whisper gains a writable compiler-cache mount in the deployment example and drops the Vulkan device selector. The gate is unchanged in this change.

Affected capabilities: `llama-runtime`, `whisper-runtime`, `release-pipeline`.

Status: implemented in the working tree; publication and deployment evidence pending.
