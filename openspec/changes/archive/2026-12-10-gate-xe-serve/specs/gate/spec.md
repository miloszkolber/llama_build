## MODIFIED Requirements

### Requirement: Environment-driven persistent proxy

Gate SHALL serve the configured llama and Whisper backends and an optional xe-serve backend from environment settings without requiring or accepting an external JSON configuration file, preserving existing inference defaults when no profile is selected.

#### Scenario: Default two-backend configuration

- **GIVEN** no `GATE_PROFILE` or xe-serve settings are supplied
- **WHEN** gate builds its configuration from the environment
- **THEN** a `persistent-proxy` config serves a `llama` backend and a `whisper` backend with distinct listener ports, upstream ports and runtime names
- **AND** existing inference environment overrides retain their documented behavior

#### Scenario: Opt-in xe-serve backend

- **GIVEN** the xe-serve runtime name, listener port and upstream port are supplied
- **WHEN** the persistent-proxy profile loads settings
- **THEN** the third backend uses the same readiness, health without wake and idle lifecycle as the other backends
- **AND** partial settings, invalid runtime names and port collisions involving xe-serve fail before listeners open or Docker is called

#### Scenario: Obsolete file configuration

- **WHEN** a caller passes `--config` to the executable
- **THEN** gate rejects the unsupported flag before opening listeners or issuing Docker lifecycle calls
- **AND** no implicit JSON file fallback exists

## ADDED Requirements

### Requirement: Exclusive xe-serve admission

Gate SHALL prevent xe-serve from starting or serving through Gate alongside its configured llama or Whisper runtimes. This policy SHALL NOT change llama and Whisper's existing ability to run together when xe-serve is stopped.

#### Scenario: Conflicting request

- **GIVEN** xe-serve is running, starting or has active connections through Gate
- **WHEN** a non-health request arrives on the llama or Whisper listener
- **THEN** gate returns HTTP 503 without starting the requested runtime or stopping xe-serve
- **AND** the same protection applies to xe-serve requests during llama or Whisper activity

#### Scenario: Concurrent cold start or uncertain peer status

- **WHEN** conflicting requests reach the same Gate concurrently or Docker cannot establish whether a peer is running
- **THEN** gate serializes admission of conflicting starts and fails closed on uncertain peer status
- **AND** after the blocking runtime stops through ordinary idle handling, a later request can start the other runtime
