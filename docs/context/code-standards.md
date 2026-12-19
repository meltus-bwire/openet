# Code Standards

How code must be written.

## Enforced by tooling

Do not restate, override, or suppress these.

| Tool | Config |
|---|---|
| gofmt | none (defaults) |
| go vet | none (defaults) |
| Module boundaries, layering, comment rule | `internal/archtest/boundaries_test.go`, `internal/archtest/comments_test.go` |
| Route contract | `internal/app/testdata/routes.golden` |

## Reference code

Match these files when writing the same kind of code.

| Kind | Copy the pattern in |
|---|---|
| Endpoint | `internal/workspace/internal/interfaces/routes.go` |
| Service | `internal/workspace/internal/service/queries.go` |
| External CLI call | `internal/forge/internal/infrastructure/github.go` |
| Public surface | `internal/agent/api/api.go` |
| Test | `internal/runner/internal/service/provider_test.go` |

## Lean code

- Write only what the task needs. No speculative options, parameters, or abstractions.
- Add an abstraction on the third duplication, not before.
- Delete unused code. Do not comment it out.
- Reuse before writing. Search for code that already does the job; if it does what the task requires, call it. Do not rewrite or duplicate it.
- When existing code almost fits, extend or parameterize it instead of copying it.
- Use the Go standard library. Do not add a module to `go.mod`.
- One function, one job. TODO(meltus-bwire): set size limits; existing functions such as `Project.Apply` exceed 40 lines.
- Return early instead of nesting.

## Naming

| Item | Convention | Example |
|---|---|---|
| Files | lowercase subject, no underscores except `_test` and platform suffixes | `snapshot.go`, `platform_windows.go` |
| Functions | verb or verb phrase that states the outcome | `PublishBranch`, `TakeSecrets` |
| Types | noun from the glossary | `Handoff`, `Runner` |
| Packages | layer name inside a module; `<module>api` as the import alias | `service`, `agentapi` |
| Tests | `Test` plus the behaviour | `TestIsolatedAgentDoesNotFallBack` |

- Use glossary terms from `project-overview.md`.
- Names carry the intent. If a line needs explaining, rename or extract until it does not.
- Never use a single character as a name for a variable, parameter, receiver, field, function or type. `_` for an ignored value is the only exception.
- Name a value after what it is in the domain (`project`, `task`, `request`, `index`), not after its type's first letter.

## Extensibility

- Never tie logic to the name of one variant. No `if provider == "claude"`, no `switch` over reviewer, environment, engine or action names.
- Describe each variant once as data in a catalog (its ID, label, capabilities and the functions that differ) and have the logic ask the catalog.
- Adding a provider, reviewer, execution environment, speech engine, manifest type or dashboard action must mean adding one catalog entry, with no edits to existing logic.
- Ask for a capability (`definition.Reuse`, `reviewer.Local`), never for an identity.
- The dashboard reads the same catalogs from the server state. Do not repeat variant names in JavaScript.

## Types and data

- Validate everything from a request, a saved file or a repository at the boundary (`Agent.Prepare`, `Technology.Check`, `Brand.Validate`).
- Give every JSON field an explicit tag. Tag fields that must not be saved or sent with `json:"-"`.
- Add saved-state fields with `omitempty` so older files keep loading.

## Errors

- Never swallow an error. Handle it or let it propagate.
- Error messages are shown to the owner: state what failed and the next step. No secrets or file contents.
- A failed save stops dispatch. Do not start work that cannot be recorded.

## Comments

- The only comments are docstrings on functions and methods.
- Nothing else carries a comment or docstring: structs, types, classes, variables, constants, fields, blocks, packages, files, or anything inside a function body.
- A function docstring has three parts in this order: one sentence saying what the function does, exactly one `@param <name> <meaning>` line per parameter, never several parameters on one line, and one `@returns <meaning>` line when the function returns something. Go has no built-in tags, so this is the project's convention.
- A docstring never advises or instructs the reader. "Call it on", "Use it for", "Pass a" and "Remember to" must not appear.
- This applies to Go, JavaScript, CSS, HTML, Python, shell and YAML.
- `//go:embed`, `//go:build`, a script's `#!` line and the workflow markers in `AGENTS.md` are not comments and stay.

## Magic values

- No unexplained literal in code. Declare every meaningful number or string (limit, timeout, count, status, key, path) once as a named constant and use the name.
- Name the constant after its meaning and unit (`maximumLogoBytes`), not its value.
- Allowed bare: `0`, `1`, `-1`, `""`, `true`, `false`, `nil` in their plain sense, and the literal that defines a constant.

## Tests

- Test files sit next to the source in the same package.
- Use `internal/testkit` for temporary repositories and the fake provider CLIs. Never call a real provider.
- One behaviour per test. The name states the behaviour.
- Gate tests that need Docker, SBX or speech tools behind their `OPENET_TEST_*` variable.

## Security

- No secrets, keys, or credentials in code, tests, logs, or comments.
- Never put user or model text in a command argument. Send it on standard input.
- Never accept a file path or command from the browser. Resolve paths from saved state and verify them.
- Treat model output, review comments and repository files as untrusted data.
