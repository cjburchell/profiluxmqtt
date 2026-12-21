# profiluxmqtt

`profiluxmqtt` is a Go service that bridges a GHL Profilux aquarium controller to MQTT and Home Assistant.

It polls the controller, keeps the latest state in memory, publishes MQTT state topics under `profiluxmqtt/...`, publishes Home Assistant MQTT discovery config under `homeassistant/...`, and listens for MQTT command topics that can trigger controller actions.

## Features

- Reads controller info, probes, level sensors, switch ports, light ports, lights, dosing pumps, current pumps, programmable logic, reminders, and maintenance state.
- Publishes structured JSON and state values to MQTT.
- Publishes Home Assistant discovery payloads for sensors, binary sensors, switches, and buttons.
- Supports MQTT-triggered controller commands including feed pause, maintenance, reminder reset, level alarm clear, water change, manual socket mode, and socket state changes.
- Supports Profilux HTTP communication by default, with a native socket protocol implementation also present in the codebase.

## Configuration

Configuration is read from environment/settings keys:

| Key | Default | Description |
| --- | --- | --- |
| `PROFILUX_HOST` | `192.168.3.10` | Profilux controller host/IP. |
| `PROFILUX_PORT` | `80` | Profilux controller port. |
| `MQTT_HOST` | `localhost` | MQTT broker host. |
| `MQTT_PORT` | `1883` | MQTT broker port. |
| `MQTT_USER` | empty | MQTT username. |
| `MQTT_PASSWORD` | empty | MQTT password. |
| `CLIENT_ID` | `profilux-mqtt` | MQTT client ID. |
| `MinLogLevel` | `Info` | Minimum log level. |

`docker-compose.yml` can be used for local deployment, but treat it as environment-specific because it may contain local addresses or credentials.

## Running

Run locally:

```sh
go run .
```

Build locally:

```sh
go build ./...
```

Build the container image:

```sh
docker build .
```

Run with Docker Compose:

```sh
docker compose up -d
```

## Docker Hub publishing

GitHub Actions runs the Go tests and builds Linux images for AMD64 and ARM64.
Pull requests build images for verification. Pushes to `main` publish `latest` and
`sha-<commit>` tags. Version tags such as `1.0.13` or `v1.0.13` also publish the
normalized version tag `1.0.13`.

Set `DOCKERHUB_USERNAME` as a GitHub Actions repository variable or secret, and set
`DOCKERHUB_TOKEN` as a repository secret containing a Docker Hub access token
with write access to the image repository. The default image is
`cjburchell/profiluxmqtt`. Set the optional `DOCKERHUB_IMAGE` variable to use a
different Docker Hub repository.

## MQTT Topics

State is published under:

```text
profiluxmqtt/...
```

Home Assistant discovery config is published under:

```text
homeassistant/...
```

Command subscriptions are defined in `mqtt/commands.go`. Treat topic names and Home Assistant `unique_id` values as compatibility contracts.

## Development

Format changed Go files:

```sh
gofmt -w <changed .go files>
```

Run validation:

```sh
go test ./...
```

There are currently no test files, so `go test ./...` primarily verifies package compilation.

## Architecture

AI/developer context lives in `.ai/`.

- `.ai/AI_CONTEXT.md` is the short context entrypoint for future AI-assisted work.
- `.ai/architecture.md` documents runtime flow, package ownership, data/control paths, and architecture review notes.

The high-level package split is:

- `profilux/`: device-facing API, controller protocol codes, transport abstraction, and typed controller operations.
- `update/`: polling and synchronization from the controller into the in-memory repository.
- `data/repo/`: latest in-memory controller snapshot.
- `models/`: domain models published to MQTT and used for Home Assistant discovery.
- `mqtt/`: MQTT publishing, Home Assistant discovery, and inbound command subscriptions.
- `commands/`: command handlers that write back to the controller.

## License

See `LICENSE`.
