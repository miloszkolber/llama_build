# Release pipeline

## Purpose

Resolve eligible upstream releases, build each image once, smoke-check the exact image under test, and publish that same image as `latest` while keeping publication separate from host deployment.

Source: [build workflow](../../../.github/workflows/build.yml), [release resolution](../../../scripts/resolve.py), [Dependabot](../../../.github/dependabot.yml). Checks: Go tests, Python policy tests, Compose syntax, actionlint and final-image smoke checks. Publication alone is not rollout or acceptance.

## Requirements

### Requirement: Independent scheduled builds

The pipeline SHALL build only the shared server image, and MUST NOT run an image build for a change that cannot alter an image.

#### Scenario: Build selection
- **WHEN** the workflow evaluates its trigger
- **THEN** the daily schedule builds the server image, relevant changes or manual dispatch build the same image, and a manual `release_tag` override selects only the server image with per-upstream stable tags
- **AND** pull requests build and check images without publishing

#### Scenario: Documentation-only change
- **WHEN** a push or pull request changes only documentation, planning or documentation-check paths, such as `README.md`, `AGENTS.md`, the `openspec/` tree or the documentation checks
- **THEN** the image workflow does not run for that change

#### Scenario: Deployment-example-only change
- **WHEN** a push or pull request changes only the deployment example under `compose/`
- **THEN** the image workflow does not run and no image is built or published
- **AND** the documentation workflow validates the Compose configuration so the example is still checked

### Requirement: Pinned release resolution

Upstream builds SHALL resolve an explicit stable release tag to its commit and otherwise apply the documented eligibility policy. Prerelease tags SHALL NOT qualify.

#### Scenario: Eligibility policy
- **WHEN** no override tag is supplied
- **THEN** llama follows stable releases >=v0.7.0 and Whisper follows stable releases >=v1.9.5, with nightly `b…` prereleases never selected
- **AND** an override tag must match a stable release tag and resolve to a commit, not a branch
- **AND** OCI labels record both resolved source commits for the server image

### Requirement: Verified Intel dependency closure

Server builds SHALL resolve the latest compute runtime, its recommended IGC and the latest Level Zero release from actual assets with SHA256 verification.

#### Scenario: Driver resolution
- **WHEN** dependency resolution runs for a server build
- **THEN** it reads the compute-runtime release body for the recommended IGC tag, selects exactly one asset per expected package pattern, and requires a `sha256:` digest for each package
- **AND** the build installs that matched vendor stack even if the toolkit carries another revision

### Requirement: Tested-image publication

Publication SHALL push exactly the smoke-checked image under both the `latest` tag and one versioned tag, never an untested rebuild. The server smoke check MUST also reject a deployment example that sets a llama setting the built image does not honour, for both `LLAMA_ARG_*` settings printed by `--help` and `GGML_SYCL_*` settings read by the built llama-server binary, and MUST fail when either server binary has unresolved libraries or lacks its SYCL backend.

#### Scenario: Build-test-publish sequence
- **WHEN** a non-PR build on the default branch completes its image
- **THEN** the final-image smoke check runs first (server `--help` for both servers, plus the ELF loader check for both server binaries), and only then the same local image is tagged and pushed as `latest` plus the versioned tag
- **AND** the versioned tag combines both upstream release tags for the server image
- **AND** failed builds leave the published images unchanged
- **AND** registry digests, not mutable tags, identify exact rollback targets

#### Scenario: Deployment example matches the built image
- **WHEN** the server smoke check inspects the built image
- **THEN** every `LLAMA_ARG_*` setting in `compose/.env.example` appears in that image's `--help` output
- **AND** every `GGML_SYCL_*` setting in that file appears in the strings of the image's `llama-server` binary
- **AND** a setting the image does not honour fails the check and blocks publication of that image

### Requirement: Scoped dependency monitoring

Dependabot SHALL propose weekly Docker-base and Actions updates for its configured directories.

#### Scenario: Update scope
- **WHEN** Dependabot evaluates configuration
- **THEN** it covers Docker base images under `/docker` and root Actions on a weekly schedule
- **AND** semantic breakage, integration impact and uncovered categories such as upstream release assets remain owned by review and the scheduled maintenance pass, not by mechanical bumps

### Requirement: Scheduled rebuild avoidance

Scheduled image builds SHALL skip the build, smoke check and publication
when the published versioned tag already carries the resolved inputs
fingerprint. That fingerprint MUST cover both resolved upstream releases, the
component's build-relevant repository files, the linux/amd64 digests of the
base images its Dockerfile builds from, and, for the server image, the resolved Intel
driver packages.

#### Scenario: Unchanged scheduled inputs
- **WHEN** a scheduled run resolves inputs whose fingerprint matches the
  `llama-build.inputs` label on the published versioned tag
- **THEN** the run skips building, smoke-checking and publishing that
  image and still succeeds

#### Scenario: Documentation-only repository change
- **WHEN** the repository revision moved only in files that cannot change
  an image, such as documentation or the planning tree
- **THEN** the resolved fingerprint is unchanged and the scheduled run
  skips that image

#### Scenario: Base-image refresh
- **WHEN** a base-image tag used by the component's Dockerfile resolves to
  a different linux/amd64 digest and no other input changed
- **THEN** the fingerprint differs and the scheduled run builds,
  smoke-checks and publishes that image

#### Scenario: Base-image resolution failure
- **WHEN** the base-image digests cannot be resolved
- **THEN** the scheduled run does not skip the image and reports the
  resolution failure as the build reason

#### Scenario: Changed or unknown inputs
- **WHEN** the fingerprint differs, the versioned tag or label is absent,
  or the registry inspection fails
- **THEN** the run builds, smoke-checks and publishes exactly as today

#### Scenario: Explicit triggers always build
- **WHEN** the run is triggered by push, pull request or manual dispatch
- **THEN** the skip never applies and the image builds as today
