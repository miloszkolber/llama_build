# Add a second xe-serve model endpoint

## Why

xe-serve loads one checkpoint per process. Serve a second xe-serve model without replacing the existing route or allowing two resident models to exhaust one GPU.

## What Changes

- Add an independently optional Gemma xe-serve listener with the same Gate lifecycle.
- Extend the existing xe-serve mutual exclusion contract across both xe-serve listeners and both legacy runtimes.
- Keep host configuration, runtime image selection and model data outside this repository.
