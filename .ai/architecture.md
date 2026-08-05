# Architecture

All file paths in this document are relative to the repository root.

## System Purpose

`profiluxmqtt` is a long-running Go bridge between a GHL Profilux aquarium controller, MQTT, and Home Assistant. The service reads controller state, normalizes it into Go models, stores the latest snapshot in memory, publishes state to MQTT, publishes Home Assistant MQTT discovery config, and listens for MQTT command topics that write back to the controller.

## Runtime Flow

1. `main.go` loads settings from `settings-go`, configures logging, creates an in-memory repository, and connects to MQTT.
2. `mqtt.RegisterCommands` subscribes to control topics such as maintenance, reminder reset, water change, feed pause, manual socket mode, and socket state.
3. `update.All` performs the first full controller read before MQTT state is published.
4. `mqtt.ProfiluxMqtt.UpdateMQTT` publishes current controller state under `profiluxmqtt/...`.
5. `mqtt.ProfiluxMqtt.UpdateHomeAssistant` publishes Home Assistant discovery config under `homeassistant/...`.
6. `RunUpdate` keeps the process alive:
   - every second, `update.State` refreshes fast-changing values and republishes MQTT state
   - every minute, `update.All` refreshes full configuration/state and republishes MQTT plus Home Assistant discovery
   - after command handling, a refresh signal triggers an immediate `update.State`
   - on shutdown, `profiluxmqtt/status` is published as `offline`

## Package Responsibilities

### `settings/`

Owns application configuration mapping. Supported keys include `PROFILUX_HOST`, `PROFILUX_PORT`, `MQTT_HOST`, `MQTT_PORT`, `MQTT_USER`, `MQTT_PASSWORD`, and `CLIENT_ID`. The current default controller protocol is HTTP.

### `profilux/`

Owns the high-level device API. `profilux.Controller` exposes typed reads and writes for controller information, probes, level sensors, sockets, lights, pumps, programmable logic, reminders, maintenance, and special functions.

Important internals:

- `profilux/code/codes.go` stores numeric controller protocol codes.
- `profilux/types/` maps raw numeric values to domain enums.
- Offset helpers and bit masks in `profilux/controller.go` decode controller memory layouts.
- `profilux/protocol.IProtocol` abstracts transport with `GetData`, `GetDataText`, `SendData`, and `Disconnect`.

### `profilux/protocol/`

Contains transport implementations:

- `profilux/protocol/http` calls `communication.php` with `dir=enq` for reads and `dir=sel` for writes.
- `profilux/protocol/native` implements the socket/native packet flow, including ACK/NACK handling and packet verification.

The rest of the application depends on the `IProtocol` shape through `profilux.Controller`, not directly on transport implementations.

### `models/`

Contains repository- and MQTT-facing domain models. Most objects embed `models.BaseInfo`, which provides `ID`, `Type`, `DisplayName`, and `Units`. IDs are generated with `models.GetID(type, index)`.

Some models also own presentation/domain conversion logic. For example, `models.Probe` converts raw controller values into units and display values for temperature, pH, conductivity, salinity, specific gravity, and related sensor types.

### `data/repo/`

Provides an in-memory repository interface for the latest controller snapshot. It stores typed model objects behind map keys such as info, probes, level sensors, sockets, pumps, and programmable logic.

This repository is the shared state boundary between polling/update code, MQTT publishing, and command handling. It is not persisted across process restarts.

### `update/`

Owns controller-to-repository synchronization.

- `update.All` reads full controller info/configuration and state, stores active entities, deletes inactive entities, updates associations, and logs controller call count.
- `update.State` refreshes only fast-changing values for existing repository items.
- Per-domain files such as `probe.go`, `sport.go`, and `info.go` encode creation, deletion, static config reads, and state-only reads for each model type.

`update.All` must run before normal state publishing because `update.State` expects the repository to already contain the active model set.

### `data/associations/`

Enriches repository models with cross-object links after a full refresh. It resolves `types.PortMode` references to the associated probe, light, dosing pump, level sensor, current pump, or programmable logic object when possible.

This step depends on the full snapshot already being populated.

### `mqtt/`

Owns MQTT integration.

- `mqtt/mqtt.go` publishes state and JSON data under `profiluxmqtt/...`.
- `mqtt/homeass.go` publishes Home Assistant MQTT discovery configs.
- `mqtt/commands.go` subscribes to inbound command topics and delegates controller writes to `commands/`.
- `ProfiluxMqtt.data` caches the last payload per topic to suppress duplicate publishes unless `forceUpdate` is true.
- MQTT state publishes are retained so Home Assistant can restore the latest state immediately after resubscribe.
- The service publishes a retained `profiluxmqtt/status` availability topic and registers an MQTT Last Will for unclean disconnects.
- `mqtt/homeass.go` listens for `homeassistant/status=online` and republishes discovery plus current state when Home Assistant restarts.

MQTT topic names and Home Assistant `unique_id` values are external contracts.

### `commands/`

Maps MQTT-triggered user actions to controller writes. Command functions generally:

1. open a new Profilux controller connection
2. find any required current model in the repository
3. send the write command
4. refresh the affected repository state

Examples include feed pause, reminder reset/clear, maintenance mode, water-change start, manual socket mode, clearing level alarms, and setting socket state.

## Data Path

```text
GHL Profilux controller
  -> profilux/protocol/{http,native}
  -> profilux.Controller typed reads
  -> update.All or update.State
  -> data/repo in-memory snapshot
  -> mqtt.UpdateMQTT
  -> MQTT broker topics under profiluxmqtt/...
  -> Home Assistant entities through mqtt.UpdateHomeAssistant discovery configs
```

## Command Path

```text
MQTT command topic
  -> mqtt.RegisterCommands subscription handler
  -> commands package
  -> profilux.Controller typed write
  -> profilux/protocol transport
  -> GHL Profilux controller
  -> targeted refresh into data/repo
  -> RunUpdate command refresh signal
  -> MQTT state publish
```

## Configuration And Deployment

The service is configured through environment/settings keys. `Dockerfile` builds a static Linux binary in a Go builder image and copies it into a `scratch` runtime image. `.gitlab-ci.yml` runs Dockerfile linting with `hadolint` and builds/publishes Docker images through GitLab CI.

`docker-compose.yml` is local deployment configuration and may contain controller addresses or MQTT credentials. Treat it as environment-specific.

## Architectural Review Notes

- The in-memory repository is shared between the update loop and MQTT command callbacks. The repository map is protected with a mutex, but higher-level read-modify-write flows can still interleave.
- `ProfiluxMqtt.data` is protected by a mutex.
- `update.State` assumes an initial successful `update.All`; keep that startup ordering intact.
- Home Assistant discovery configs are not retained. The service relies on startup publishing, periodic full refresh, and Home Assistant birth handling instead. If retained discovery is added later, stale entity cleanup must publish empty retained config payloads for removed entities.
- MQTT topics, Home Assistant discovery payloads, model IDs, controller protocol codes, bit masks, and offset math are the highest-risk contracts for regressions.

## Change Guidance

- For new controller data, add or verify the protocol code/type conversion in `profilux/`, add or extend a model in `models/`, populate it through `update/`, then publish it through `mqtt/`.
- For new Home Assistant entities, update both the raw state topic in `mqtt/mqtt.go` and the discovery config in `mqtt/homeass.go`.
- For new commands, add the MQTT subscription in `mqtt/commands.go`, the command implementation in `commands/`, and the typed controller write in `profilux/controller.go`.
- Run `gofmt -w <changed .go files>` for Go changes and `go test ./...` for validation.
