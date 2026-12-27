# AI Context

All file paths in this document are relative to the repository root.

## Project

`profiluxmqtt` is a Go service that bridges a GHL Profilux aquarium controller to MQTT and Home Assistant. It polls the controller, keeps an in-memory snapshot of controller state, publishes MQTT topics under `profiluxmqtt/...`, publishes Home Assistant discovery configs under `homeassistant/...`, and subscribes to MQTT command topics for controller actions.

## Read First

- `README.md` for the minimal human-facing project overview.
- `.ai/architecture.md` for the durable architecture overview and review notes.
- `main.go` for process startup, settings, MQTT connection, polling cadence, and shutdown behavior.
- `settings/settings.go` for supported configuration keys and defaults.
- `go.mod` for the Go version and external dependencies.

## Read For Specific Tasks

- Controller communication: `profilux/`, especially `profilux/controller.go`, `profilux/code/codes.go`, and `profilux/protocol/`.
- Architecture changes or broad feature work: `.ai/architecture.md`.
- Data model changes: `models/`, `data/repo/`, and `data/associations/`.
- Polling or refresh behavior: `update/`.
- MQTT payloads and topic contracts: `mqtt/mqtt.go` and `mqtt/commands.go`.
- Home Assistant discovery: `mqtt/homeass.go`.
- Controller command behavior: `commands/` plus the matching methods in `profilux/controller.go`.
- Container or CI work: `Dockerfile`, `docker-compose.yml`, and `.gitlab-ci.yml`.

## Architecture Boundaries

- `main.go` wires configuration, logging, MQTT, the in-memory repository, initial full refresh, recurring state refresh, periodic full refresh, and graceful offline status publication.
- `profilux/` owns the device-facing API. It translates high-level operations into protocol reads and writes using constants from `profilux/code/` and enum helpers from `profilux/types/`.
- `profilux/protocol/http` and `profilux/protocol/native` are transport implementations behind the shared protocol interface.
- `update/` owns synchronization from the live controller into the repository. `All` refreshes static/configuration and state data; `State` refreshes fast-changing state.
- `data/repo/` is an in-memory state store for the latest controller snapshot.
- `models/` contains MQTT/repository-facing domain shapes.
- `mqtt/` owns outbound MQTT state, Home Assistant discovery config, topic naming, duplicate publish suppression, and inbound command subscriptions.
- `commands/` maps MQTT-triggered actions onto Profilux controller writes and repository lookups.

## Build And Validation

- Format Go code: `gofmt -w <changed .go files>`
- Run tests/compile checks: `go test ./...`
- Build locally: `go build ./...`
- Build container image: `docker build .`
- CI currently lint-checks the `Dockerfile` with `hadolint` and builds/publishes Docker images from `.gitlab-ci.yml`.

There are no test files at the time this context was created. For behavior changes, prefer adding focused tests where practical, especially for pure mapping/conversion logic.

## Editing Guidance

- Preserve MQTT topic names and Home Assistant `unique_id` values unless the task explicitly requires a breaking integration change.
- Be careful with `profilux/code/codes.go`, offset math, bit masks, and enum conversions in `profilux/`; these encode device protocol contracts.
- Keep command handlers in `mqtt/commands.go`, command implementations in `commands/`, and device writes in `profilux/controller.go` aligned.
- Avoid broad rewrites of `models/` because those shapes are serialized to MQTT and used by Home Assistant discovery.
- Do not commit local controller addresses, MQTT passwords, or deployment-specific secrets. `docker-compose.yml` may contain local runtime values and should be treated as environment-specific.
- Generated/build artifacts and dependency caches should not be edited or committed. This repo does not vendor dependencies.

## Context Loading Strategy

Always load this file plus the files listed in "Read First". Then load only the task-specific files above. For risky work, first identify the affected topic, model, or controller protocol contract and inspect both sides of the boundary before editing.

After changes, update this file only when architecture, commands, validation, or important file ownership changes. Update `README.md` when user-facing setup or runtime behavior changes.
