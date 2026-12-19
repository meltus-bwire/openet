# Architecture

The design pattern this project follows and how files are organized for it.

## Pattern

Set by a human. If blank, stop and ask. Do not choose one.

| Setting | Value |
|---|---|
| Pattern | Modular monolith with layered modules |
| Organized by | Module (feature), then layer inside each module |

All code follows this pattern. Do not introduce a second one. The full rules are in `docs/modules.md`.

## Parts

| Part | Does | Must not |
|---|---|---|
| Kernel (`internal/shared`, `assets.go`) | Text, processes, files, platform calls, JSON replies, router | Import a module or hold product rules |
| Module `api` | Publishes the types and functions other modules may use | Contain logic that belongs in a layer |
| Module `domain` | Types and their validation | Start processes, read files, know about HTTP |
| Module `service` | Rules and orchestration | Decode requests or write responses |
| Module `infrastructure` | Files, child processes, external CLIs | Hold product rules |
| Module `interfaces` | HTTP handlers | Start processes or import `infrastructure` |
| App (`internal/app`, `cmd/*`, `module.go`) | Flags, access control, wiring, route registration | Contain module logic |

## Structure

Do not add, move, or rename directories.

```
cmd/openet/  cmd/package/        executable, release packaging
assets.go                        embedded web/ and runner/ files, version
internal/app/  internal/shared/  parts: App, Kernel
internal/<module>/module.go      part: Module root
internal/<module>/api/           part: Module api
internal/<module>/internal/      domain/ service/ infrastructure/ interfaces/
internal/archtest/ testkit/      checks and test-only helpers
web/ runner/ qa/ art/ docs/      dashboard, image recipe, browser flows, assets, documentation
```

## Where things go

| To add | Part | Put it in | Name it |
|---|---|---|---|
| Rule or orchestration | service | `internal/<module>/internal/service/` | `<subject>.go` |
| Type or validation | domain | `internal/<module>/internal/domain/` | `<subject>.go` |
| Call to a CLI, file or process | infrastructure | `internal/<module>/internal/infrastructure/` | `<tool>.go` |
| Request handler and route | interfaces | `internal/<module>/internal/interfaces/` | `routes.go` |
| Something another module needs | api | `internal/<module>/api/api.go` | alias of the private name |
| Test | same as source | next to the source file | `<subject>_test.go` |

If nothing fits, stop and ask. Do not create a new location or a new part.

## Dependencies

| Part | May use | Must not use |
|---|---|---|
| Module | Kernel; `api` of modules in its own tier or lower | Another module's root or `internal/`; a higher tier |
| interfaces | Its module's service and domain, Kernel | infrastructure, `os/exec` |
| service | Its module's domain and infrastructure, lower-tier `api` | interfaces |

- No circular imports. Tiers: 0 Kernel; 1 provider, environment, agent, stack, extension, brand, speech, dialogue; 2 runner, review, forge, project; 3 planning, handoff, tasks, conversation, reviewflow, workspace; 4 App.
- Pass shared services through constructors. No package-level mutable state.

## Request flow

```
internal/app (host, origin, token) -> shared.Router -> interfaces handler -> service -> lower-tier api or state file -> JSON reply
```

## Adding a feature

Create or change files in this order.

1. domain: types and validation; infrastructure: external calls, if any
2. service: the behaviour, with a test
3. interfaces: handler and route, then `go test ./internal/app -update`
4. api: alias only what another module needs, then `go test ./internal/archtest -update`
