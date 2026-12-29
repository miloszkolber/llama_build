# Publish one unified SYCL server image

## Why

Share one Intel stack without coupling the two runtime lifecycles. Resolve stable releases only. Move Gate development and publication to service_build after server deployment so streaming and inference use the same independent owner.

## What Changes

- Replace `docker/llama.Dockerfile` and `docker/whisper.Dockerfile` with one `docker/server.Dockerfile` publishing `ghcr.io/miloszkolber/server`. Both servers link ggml statically, so the two different ggml revisions coexist in one rootfs without library SONAME collisions. The image keeps llama-server as its default entrypoint; Whisper runs through its existing Go entrypoint override.
- Resolve only stable llama.cpp and whisper.cpp releases. Nightly `b…` tags never qualify, including as explicit overrides.
- Build the server image daily; unchanged inputs still skip. Tag it `llama-<tag>-whisper-<tag>` and record both source commits as OCI labels.
- Whisper gains a writable compiler-cache mount in the deployment example and drops the Vulkan device selector. Retire the Gate publisher and contract here. The consumer example still uses the existing package.

Affected capabilities: `llama-runtime`, `whisper-runtime`, `release-pipeline`, `gate`.
