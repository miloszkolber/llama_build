# Gate

## Purpose

Route inference traffic on demand: answer health checks locally, start stopped runtime containers for real requests, proxy bytes to them, and stop idle runtimes so GPU access is released.

Source: [cmd/gate/](../../../cmd/gate/), [gate image](../../../docker/gate.Dockerfile), [example Compose](../../../compose/docker-compose.yaml). Checks: `go test ./...` and the gate `--health` smoke check. No backend inference is established by the health check.

## Requirements

### Requirement: Environment-driven persistent proxy

Gate SHALL serve the configured llama and Whisper backends and up to two independently optional xe-serve backends from environment settings without requiring or accepting an external JSON configuration file, preserving existing inference defaults when no profile is selected.

#### Scenario: Default two-backend configuration

- **GIVEN** no `GATE_PROFILE` or xe-serve settings are supplied
- **WHEN** gate builds its configuration from the environment
- **THEN** a `persistent-proxy` config serves a `llama` backend and a `whisper` backend with distinct listener ports, upstream ports and runtime names
- **AND** existing inference environment overrides retain their documented behavior

#### Scenario: Opt-in xe-serve backend

- **GIVEN** a complete xe-serve or xe-serve Gemma setting trio of runtime name, listener port and upstream port
- **WHEN** the persistent-proxy profile loads settings
- **THEN** each configured extra backend uses the same readiness, health without wake and idle lifecycle as the other backends
- **AND** partial settings, invalid runtime names and port collisions fail before listeners open or Docker is called, except for the explicitly shared xe-serve model listener

#### Scenario: Obsolete file configuration

- **WHEN** a caller passes `--config` to the executable
- **THEN** gate rejects the unsupported flag before opening listeners or issuing Docker lifecycle calls
- **AND** no implicit JSON file fallback exists

### Requirement: Health without wake

Gate health checks SHALL succeed without starting stopped runtime containers.

#### Scenario: Idle health probe
- **WHEN** a client requests `/health` on a gate listener while both runtimes are stopped
- **THEN** gate returns HTTP 200 with `{"status":"ok"}`
- **AND** both runtime containers remain stopped

### Requirement: On-demand start and idle stop

Gate SHALL start a stopped runtime for a real request and stop it after the configured idle timeout.

#### Scenario: Cold request and idle release
- **WHEN** a non-health request arrives for a backend whose runtime is stopped
- **THEN** gate starts that runtime, waits until its `/health` is ready within the startup timeout, and proxies the connection
- **AND** after the idle timeout with no active connections, gate stops that runtime container

### Requirement: Device-free least-privilege image

The gate image SHALL NOT require GPU devices and SHALL run read-only as a non-root user.

#### Scenario: Gate container boundary
- **WHEN** the published gate image runs with the example Compose settings
- **THEN** it runs read-only as UID/GID 1000 from a distroless static base
- **AND** it declares no `devices` entries while holding the Docker socket and Docker socket group for runtime lifecycle control
- **AND** `/app/gate --health` exits successfully as the container health check

### Requirement: Environment-driven port handoff

Gate SHALL select port handoff from generic environment settings using the same published image as inference, without application-specific names or ports embedded in its loader.

#### Scenario: Explicit streaming profile
- **GIVEN** `GATE_PROFILE=port-handoff` and explicit runtime, TCP/UDP ports and activity prefixes
- **WHEN** gate builds configuration from environment settings
- **THEN** it selects handoff for those values and binds both protocol listeners to `GATE_HOST`
- **AND** inactive inference settings are not interpreted as handoff configuration

#### Scenario: Invalid configuration
- **WHEN** the selected profile, required handoff values, listener address, port lists or timeouts are invalid
- **THEN** startup fails before opening listeners or issuing Docker lifecycle calls instead of silently substituting a different profile or timeout

### Requirement: Preserved handoff lifecycle

Environment-configured handoff SHALL preserve cold TCP/UDP startup, health without wake, runtime readiness, active-application protection, timeout recovery and return to idle.

#### Scenario: First cold request
- **WHEN** real TCP or UDP traffic arrives while the runtime is stopped
- **THEN** every gate handoff listener closes before runtime start and readiness requires Docker health plus the configured runtime TCP ports
- **AND** the original TCP bytes are forwarded after readiness or the triggering UDP datagram is dropped for client retry

#### Scenario: Probe without wake
- **WHEN** GET or HEAD `/health` or `/healthz` arrives while gate owns a listener
- **THEN** the probe succeeds without starting the runtime

#### Scenario: Activity and idle stop
- **WHEN** running application names match configured activity prefixes
- **THEN** gate suppresses idle stop without counting itself or its runtime as application activity
- **AND** an activity-list error conservatively prevents idle stop
- **AND** after activity ceases for the idle timeout gate stops the runtime and reacquires listeners

#### Scenario: Startup timeout
- **WHEN** a runtime started by gate fails readiness before the startup timeout
- **THEN** gate stops that timed-out runtime and can resume listening without leaked trigger connections

#### Scenario: Triggering TCP idle timeout
- **WHEN** the initial forwarded TCP stream has no byte activity for `CONNECTION_IDLE_TIMEOUT`
- **THEN** gate closes that stream and its proxy resources without interrupting independently active application sessions solely because the trigger stream ended

### Requirement: File-free health smoke check

The gate binary SHALL retain a standalone `--health` smoke check that does not require external configuration, listener access or Docker permissions.

#### Scenario: Unconfigured image check
- **WHEN** the published image runs `/app/gate --health` without environment settings or a Docker socket
- **THEN** it exits successfully without starting any runtime
- **AND** this result is not represented as proof of listener, Docker or backend readiness

### Requirement: Cached plaintext discovery

Port handoff SHALL optionally cache configured plaintext HTTP discovery responses and answer matching probes while the runtime is stopped, without weakening on-demand startup for other traffic.

#### Scenario: Cached discovery after idle stop
- **GIVEN** `GATE_DISCOVERY_PORT` is one of the handoff TCP ports and `GATE_DISCOVERY_PATHS` lists an absolute HTTP path
- **WHEN** gate starts the runtime for a request and the runtime becomes ready
- **THEN** gate fetches each configured path over loopback with the triggering connection's local address as `Host` and caches an HTTP 200 response keyed by host and path
- **AND** after the runtime stops, a matching plaintext GET or HEAD is answered from that cache without starting the runtime
- **AND** HEAD returns no body

#### Scenario: Non-discovery traffic still starts
- **WHEN** the runtime is stopped and a request does not match a cached host, path or supported method
- **THEN** gate starts the runtime and proxies the request as before

#### Scenario: Configuration validation
- **WHEN** only one of the discovery settings is present, the port is not a handoff TCP port, or a path is not an absolute HTTP path
- **THEN** gate refuses to start before opening listeners or calling Docker
- **AND** the inference profile ignores both settings and remains unchanged

### Requirement: Exclusive xe-serve admission

Gate SHALL prevent any xe-serve runtime from starting or serving through Gate alongside any other configured runtime. This policy SHALL NOT change llama and Whisper's existing ability to run together when no xe-serve runtime is resident.

#### Scenario: Conflicting request

- **GIVEN** an xe-serve runtime is running, starting or has active connections through Gate
- **WHEN** a non-health request arrives on another listener
- **THEN** gate returns HTTP 503 without starting the requested runtime or stopping the resident runtime
- **AND** either xe-serve listener also refuses requests while llama or Whisper is active

#### Scenario: Concurrent cold start or uncertain peer status

- **WHEN** conflicting requests reach the same Gate concurrently or Docker cannot establish whether a peer is running
- **THEN** gate serializes admission of conflicting starts and fails closed on uncertain peer status
- **AND** after the blocking runtime stops through ordinary idle handling, a later request can start the other runtime

### Requirement: Shared xe-serve model routing

Gate SHALL allow two distinct xe-serve model IDs to share one explicitly configured HTTP listener. It MUST keep the two runtimes mutually exclusive and preserve the separate listener behavior without model configuration.

#### Scenario: Discovery and selection
- **WHEN** a client lists models on the shared listener
- **THEN** Gate lists both configured IDs without starting a runtime
- **AND** subsequent inference requests select by JSON model on each request, rejecting unknown models before runtime changes

#### Scenario: Switch between models
- **WHEN** a request selects the other model while its peer is resident but idle
- **THEN** Gate stops the peer and confirms it stopped before starting the selected runtime
- **AND** an active request, startup, shutdown or uncertain peer status prevents switching with HTTP 503

#### Scenario: Invalid shared configuration
- **WHEN** model IDs are incomplete or duplicate, or the two listener ports differ in model mode
- **THEN** configuration fails before listeners or runtime changes
