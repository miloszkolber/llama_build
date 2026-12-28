# Shared xe-serve model endpoint

## Why

OpenAI-compatible clients use one base URL per provider. Two exclusive runtimes should not require two provider definitions or a full idle timeout between requests.

## What Changes

Gate gains opt-in HTTP model dispatch on one persistent listener, local discovery and idle xe-serve switching. Preserve raw proxy mode, llama and Whisper admission, and port handoff. Requested for implementation and local verification, not publication.
