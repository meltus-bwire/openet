# Module boundaries

Openet is one Go binary. Its code is split into bounded modules. Each module owns its code and the state it defines. Other modules see only its `api` package. The rules below are tests in `internal/archtest`, and Go's `internal` directory rule enforces the rest at compile time. Breaking a rule fails CI. Nothing depends on reviewers remembering it.

See the generated [domain map](domain-map.md) for current tiers and imports.

## Concepts

| Term | Meaning |
|---|---|
| Module | A directory `internal/<name>/` that owns one area, such as `runner` or `stack`. |
| `api` package | `internal/<name>/api`: the only part other modules may import. |
| Private code | Everything under `internal/<name>/internal/`. Go refuses to compile an import of it from outside the module. |
| Module root | The package `internal/<name>` itself (`module.go`). It registers the module's routes. Only the app imports it. A module without wiring has no root file. |
| Tier | A number from 0 to 4 per module. A module imports only its own tier or lower ones. |
| Kernel | Tier 0: `internal/shared` and the embedded assets in the root package. The kernel imports no module and holds no product rules. |
| App | Tier 4: `internal/app`, `cmd/*`, `internal/testkit`, `internal/archtest`. The composition root. It may import every module's root and `api`. |
| Port | A function or interface a module declares for something it needs from a higher tier. The app supplies the implementation. |

## Tiers

Dependencies point down only. Same-tier imports are allowed through `api` as long as the module graph stays acyclic.

- **Kernel (0):** text limits, bounded process output, Git and CLI calls, atomic files, platform calls, JSON replies and the router.
- **Foundation (1):** `provider` (the catalog of coding agents), `environment` (the catalog of execution environments), `agent` (profiles and sandbox settings), `stack` (portable technologies and scanning), `extension` (trusted adapter definitions), `brand`, `speech`, `dialogue`.
- **Core (2):** `runner` (provider runs, Docker and SBX, snapshots), `review` (CodeRabbit reports and findings), `forge` (GitHub settings, pull requests, publishing), `project` (saved state, the project lock, roster, messages, job slots, stack bindings, branding, connected projects).
- **Workflows (3):** `planning` (lead chat and plans), `handoff` (requests between projects, phases, resumption), `tasks` (dispatch, execution, live diff), `conversation` (office conversations), `reviewflow` (local reviews, corrections, GitHub sync), `terminal` (interactive shells in an agent's sandbox or on the host) and `workspace` (dashboard commands, dashboard state, the scheduler and the HTTP API). They import each other only downward: `workspace` uses all of them except `terminal`, which stands alone on `project` and `runner`; `tasks` and `reviewflow` use `handoff`, `handoff` uses `planning`, and every one uses `project`.
- **App (4):** wiring only. It parses flags, builds the shared services, authenticates requests and registers routes.

## Inside a module

```text
internal/runner/
  module.go            module root, only when the module registers routes
  api/                 public surface: aliases of the private types and functions others may use
  internal/            private, compiler-enforced
    domain/            types and their validation
    service/           rules and orchestration
    infrastructure/    files, child processes, external CLIs
    interfaces/        HTTP handlers
```

A module uses only the layers it needs. Inside a module, `interfaces` calls `service`, `service` calls `infrastructure`, and all of them may use `domain`.

The `api` package re-exports private types and functions by alias (`type Agent = domain.Agent`, `var Scan = infrastructure.Scan`). Expose the narrowest thing a caller needs.

## Rules

| # | Rule | Checked by |
|---|---|---|
| 1 | A module imports another module only through that module's `api` package, never its root or `internal/`. | Go `internal` rule, `TestModuleBoundaries` |
| 2 | An import points to the same or a lower tier. | `TestModuleBoundaries` |
| 3 | The module graph has no cycles. | `TestModuleGraphHasNoCycles` |
| 4 | Every package belongs to a module with a tier. A new module must be added to `tiers` in `boundaries_test.go`. | `TestEveryPackageHasATier`, `TestEveryModuleDirectoryIsRegistered` |
| 5 | Kernel packages import no module. | `TestModuleBoundaries` (the kernel is tier 0) |
| 6 | HTTP handlers (`*/interfaces/*`) never start processes or import `infrastructure`. They call services. | `TestHandlersCallServices` |
| 7 | A module root has no subdirectories other than `api/` and `internal/`, and private layers are named `domain`, `service`, `infrastructure` or `interfaces`. | `TestModulesKeepPrivateLayersInternal` |
| 8 | Only test files import `internal/testkit`. | `TestModuleBoundaries` |
| 9 | The dashboard routes change only on purpose. | `internal/app/testdata/routes.golden` |
| 10 | A comment is a docstring on a function or type that tells a collaborator how to use it. Nothing else is commented, in any file type. Intent is carried by names. | `TestCommentsAreDocstringsOnFunctionsAndTypes`, `TestOtherFilesCarryNoStrayComments` |
| 12 | No name is a single character, except `_`. | `TestNamesAreLongerThanOneCharacter` |
| 13 | No magic values in Go: outside a named constant or data table, no number except `0`, `1`, `-1` and no identifier-like string. Shared domain values are declared once by their owning module. | `TestNoMagicValues` |
| 11 | The domain map matches the code. | `TestDomainMapIsCurrent` |

## How modules communicate

Pick the first pattern that fits.

1. **Call a lower-tier `api`.** The usual case. `project` validates a profile with `agentapi.Agent.Prepare`, and `tasks` runs it with `runnerapi.Runner.Run`. Workflow modules receive the `*projectapi.Project` they act on and hold its lock (`Mu`) while they read or change its state, the way a caller passes a transaction.
2. **Pass services through constructors.** Shared services are built once in `internal/app` and handed down as values: the adapter registry, the secrets taken from the environment, the runner and the optional dialogue model travel in `projectapi.Env`. Never reach them through package-level variables.
3. **Ports for upward needs.** When a lower module needs something a higher one owns, the lower module declares a function or interface, and `internal/app` supplies it. The lower module never imports the higher one. Do not move a module up a tier to make an import legal. `project` must start scheduling when a job ends, but the scheduler lives in `workspace`, so `projectapi.Env` has a `Schedule` function that `internal/app` sets to `workspaceapi.Schedule`.
4. **Durable facts.** Work that must survive a restart is written to the project's saved state by its owner (`workspace`), not held in a goroutine.

## Request flow

```mermaid
flowchart LR
  c["browser"] --> a["internal/app<br/>host, origin and token checks"]
  a --> r["kernel router"]
  r --> h["module interfaces<br/>(handler)"]
  h --> s["module service"]
  s --> l["lower-tier api"]
  s --> st[("project state file")]
```

`internal/app` resolves the caller's project and attaches it with `workspace.WithProject` before the router runs. Handlers read it from the request and never take a project or a path from the browser.

## Recipes

### Add a module

1. Create `internal/<name>/api/` and the private code under `internal/<name>/internal/{domain,service,infrastructure,interfaces}` as needed.
2. Add `"<name>": <tier>` to `tiers` in `internal/archtest/boundaries_test.go`. Pick the lowest tier that is at or above every module it imports.
3. If it serves routes, add `internal/<name>/module.go` with `SetupRoutes` and call it from `internal/app/server.go`.
4. Run `go test ./internal/archtest ./internal/app -update`, review the regenerated `docs/domain-map.md` and `routes.golden`, then rerun without `-update`.

### Let another module use something

Add an alias to your `api` package. Keep request and response types stable, because they may already be on the wire or in saved state.

### Add a variant

Each kind of variant lives in one catalog. Add an entry there and nothing else changes.

| To add | Add an entry in |
|---|---|
| A coding agent (provider) | `internal/provider/internal/service/catalog.go` |
| An execution environment | `internal/environment/internal/service/catalog.go`, plus a launcher in `internal/runner/internal/service/sandbox.go` and a shell in `internal/runner/internal/service/shell.go` when it is isolated |
| A reviewer | `internal/review/internal/service/catalog.go`, or no code at all: a definition in the user's `--reviewers` file |
| A review output format | `internal/review/internal/service/formats.go` |
| A speech engine | `internal/speech/internal/service/speech.go` |
| A manifest type or dependency category | `internal/stack/internal/service/discovery.go` |
| A dashboard action | `internal/workspace/internal/service/actions.go` |

Logic never compares against a variant's name. It asks the catalog entry for a capability. The dashboard receives the provider, reviewer and environment catalogs in its state.

### Add a route

Register it in the owning module's `interfaces` package with `router.Handle(method, path, "module.handler", handler)`, keep the handler to decoding and replying, and put the behaviour in the service. Regenerate `routes.golden`.

### Add a kernel function

Only for code with no product meaning. It may not import any module.

## Checks and commands

```bash
go test ./internal/archtest
go test ./internal/archtest ./internal/app -update
```

| Failure message | Meaning | Fix |
|---|---|---|
| `other modules may import only …/api` | An import skips `api`. | Import the `api`, or add an alias there. |
| `imports … (tier n): declare a port` | An import points to a higher tier. | Declare a port and wire it in `internal/app`. |
| `modules import each other in a cycle` | Two modules depend on each other. | Turn one direction into a port. |
| `has no tier` | A new module or package. | Add it to `tiers`. |
| `private layer … must live under` | A directory in a module root other than `api` or `internal`. | Move it under `internal/`. |
| `handlers call their module's service` | A handler starts a process or imports infrastructure. | Move the work into the service. |
| `comment is not a docstring` | A comment that is not on a function or type. | Remove it and rename until the code reads without it. |
| `docs/domain-map.md is stale` | Dependencies changed. | Regenerate, review and commit. |
| `routes changed` | A route was added, removed or renamed. | Review, then regenerate the golden file. |
