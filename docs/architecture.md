# How Openet works

Openet has one native supervisor and a browser interface. The supervisor schedules assignments, invokes local coding CLIs and maintains Git branches and review history. Models run through the CLIs you configure.

## Why Go

The host mostly waits for child processes, disk and HTTP requests. Go provides process control, cancellation, cross-compilation, an HTTP server and embedded static files in its standard library. A single binary can contain the entire app. The only third-party Go modules are the two pseudo-terminal libraries used by the dashboard terminal. Using the user's browser avoids bundling another browser engine.

Rust would also fit this host, particularly for precise allocation control. The Go standard library covers this application's main requirements with little packaging work. WebAssembly is useful for CPU-intensive browser computation. A browser module would still need a native host for local Git, files and provider processes. Canvas 2D, compressed assets and a small amount of JavaScript handle the visuals here.

## Module architecture

Openet is a modular monolith: one binary, split into modules that each own one area. A module exposes only its `api` package, keeps everything else under its own `internal/` directory, and imports only modules in its own tier or below. `internal/app` is the composition root. It builds the shared services, passes them to the modules and registers their routes. The rules are tests in `internal/archtest`, and Go's `internal` directory rule enforces the rest at compile time. Rules, communication patterns and recipes are in [Module boundaries](modules.md). Current tiers and imports are in the generated [domain map](domain-map.md).

```mermaid
flowchart TB
  A["4 · App: internal/app, cmd/*, internal/testkit, internal/archtest"]
  W["3 · Workflows: planning, handoff, tasks, conversation, reviewflow, workspace"]
  C["2 · Core: runner, review, forge, project"]
  F["1 · Foundation: provider, environment, agent, stack, extension, brand, speech, dialogue"]
  K["0 · Kernel: internal/shared, embedded assets"]
  A --> W --> C --> F --> K
```

```text
cmd/openet/             the executable: calls app.Run
cmd/package/            release ZIPs, source archive and SHA-256 manifest
assets.go               embedded web/ and runner/ files and the version
internal/app/           composition root: flags, access control, sessions, static files, routes
internal/<module>/      module.go (wiring), api/ (public), internal/ (private layers)
internal/shared/        kernel: text, processes, atomic files, platform calls, JSON replies, router
internal/archtest/      boundary, layering and comment checks; generates docs/domain-map.md
internal/testkit/       test-only helpers: fake provider CLIs and temporary repositories
web/                    dashboard and office (HTML, CSS, JavaScript, images, audio)
runner/                 optional Docker image recipe and inference gateway
```

## Source map

| Component | Module | Where to look |
|---|---|---|
| CLI startup, local access, sessions, static files | app | internal/app/cli.go, internal/app/server.go |
| Embedded assets and version | kernel | assets.go |
| Text limits, bounded output, Git and CLI calls, atomic files, process control | kernel | internal/shared |
| Catalog of coding agents: arguments, permission modes, credentials, gateway rules | provider | internal/provider/internal/{domain,service} |
| Catalog of execution environments and their capabilities | environment | internal/environment/internal/{domain,service} |
| Agent profile and sandbox settings, validation | agent | internal/agent/internal/domain |
| Portable stack entries, manifest scanning | stack | internal/stack/internal/{domain,service,infrastructure} |
| Trusted CLI adapter definitions | extension | internal/extension/internal/{domain,infrastructure} |
| Office and project branding | brand | internal/brand/internal/{domain,infrastructure} |
| Optional local speech | speech | internal/speech, web/speech.js, web/lines.js, web/voices.mp3, art/voices.py |
| Optional offline conversation model | dialogue | internal/dialogue/internal/service |
| Provider arguments, event decoding, Docker and SBX runs, snapshots, dedicated machines, adapters | runner | internal/runner/internal/{service,infrastructure}, runner/Dockerfile, runner/gateway.cjs |
| CodeRabbit CLI reports and findings | review | internal/review/internal/{domain,service,infrastructure} |
| GitHub workflow settings, pull requests, publishing | forge | internal/forge/internal/{domain,infrastructure} |
| Saved state, tasks, messages, handoffs | project | internal/project/internal/domain |
| Project registry, persistence, roster, job slots, stack bindings, branding, worktree cleanup, demo data | project | internal/project/internal/service |
| Lead chat prompts, plan parsing, automatic delegation | planning | internal/planning/internal/service |
| Requests between projects, lead routing, phases, resumption | handoff | internal/handoff/internal/service |
| Dispatch, task execution, commits, live diffs | tasks | internal/tasks/internal/service |
| Office conversations | conversation | internal/conversation/internal/service |
| Local CodeRabbit reviews, corrections, GitHub sync | reviewflow | internal/reviewflow/internal/service |
| Dashboard commands, dashboard state, scheduler | workspace | internal/workspace/internal/{domain,service} |
| Dashboard API handlers | workspace | internal/workspace/internal/interfaces, internal/workspace/module.go |
| Browser state, navigation and actions | web | web/app.js, web/roster.js, web/projects.js, web/review.js, web/sandbox.js, web/stack.js, web/team.js |
| Camera, activities, character motion, desk tools and theming | web | web/office.js, web/actors.js, web/monitors.js, web/brand.js, web/interior.js |
| Offline scene and hand rendering | art | art/studio.py, art/typing.py, art/README.md |
| Release binaries, source and SHA-256 manifest | cmd | cmd/package/main.go |

The dashboard routes are pinned in `internal/app/testdata/routes.golden`. A route change fails `go test ./internal/app` until it is reviewed and the file is regenerated with `-update`.

## From a request to a reviewed change

1. A fresh CLI process creates a random 128-bit access token. The browser moves the URL fragment to tab storage, removes it from the address bar and supplies it in the X-Openet header. The local server listens on IPv4 loopback, checks the host, checks the origin when present and verifies the token. The hosted preview flag is restricted to simulated workspaces.
2. The browser submits commands to /api/action with X-Project identifying the selected checkout. Project state and job reservations are protected by a shared mutex. The scheduler visits projects round-robin. Each agent can occupy one slot. Chat, lead calls and implementations count toward the shared jobs limit. Provider processes run outside the state lock.
3. Each invocation reads its project's configured Markdown files from the resolved checkout. Paths are validated on save and before use. Missing defaults are skipped. A read-only lead chat includes recent messages, task summaries and available worker IDs with roles and access. Plans contain a reply and up to twelve independent assignments. If parsing or validation fails, the answer stays visible as text. Approval checks the selected assignees before queuing any work.
4. A scheduled task records its base commit, creates a unique Git branch and worktree, then launches a fresh provider process. A read-only task gets a temporary detached checkout with no branch, removed when the run ends. A checkout is also removed once a revision, correction or continuation supersedes its submission. The branch stays, so the commit remains reachable. Checkouts of tasks in review, done or failed are kept. The prompt travels over stdin. Codex uses exec, JSON output and a read-only or workspace-write sandbox. Claude Code uses print mode and streamed JSON. Analysis uses Read, Glob and Grep. Edits use acceptEdits on Native and Docker, with a separate permission choice in SBX. Model and effort support vary by provider version. Cancellation uses process groups on Unix and taskkill on Windows.
5. The dashboard follows state changes with a versioned long poll of up to 24 seconds. A revision wakes waiting clients across projects. The visible over-the-shoulder view or open editor requests a tracked-file diff about every three seconds during a Native edit job. The server resolves the assigned worktree beneath the project's trees directory. No browser-supplied path is accepted for a live diff. Terminal and tool views summarize provider events.
6. Successful edit jobs check the branch, stage and commit non-ignored changes, then capture a patch against the recorded base. The commit runs the repository's own hooks and signing. If it is rejected, the task fails with the hook or signing error and the path of the worktree that still holds the uncommitted edits. The server limits diff output to about 100 KB and keeps 60 recent log entries. Read-only tasks submit findings. Revision tasks start from the previous submitted commit when available and retain the original review base. Local approval changes the task status. Merging remains manual.

## One dependency across two projects

```text
frontend engineer → frontend lead → backend lead → proposed plan
                                                        ↓
                                                 approval or delegation
                                                        ↓
frontend engineer ← lead update ← backend team ← worktree + review
```

An engineer can submit a dependency in the UI or finish a task response with a line like the following. Project IDs come from the routing prompt. They are per-checkout identifiers, so the example ID only illustrates the format.

```text
OPENET_REQUEST {"project":"56fdc84e903060c21fc7","note":"Please define the expiresAt field for GET /session."}
```

The source lead is prompted to produce a short, shareable brief. The destination lead receives the brief and its own project context. Its validated plan is linked to the handoff. An approved task keeps that link through revisions. Each project stores its own tasks, so BC-101 in two projects can refer to different work. Handoffs have globally random identifiers and are stored in the source project's snapshot. Both projects must be connected for routing and replies.

A destination worker on a linked task may return a short interface update. The parser processes one request or reply from a task's successful final response.

```text
OPENET_REPLY GET /session now returns expiresAt as a UTC ISO 8601 timestamp.
```

The return path posts a message under each lead and passes recent explicit updates into the requesting engineer's next assignment. It does not spend two extra model calls on the return trip. Task status changes are also reported. The source project can require a manual update or resume automatically after all linked tasks finish. Provider-generated text may carry information between projects. Prompt instructions are insufficient as a security boundary.

## Isolated execution

The provider dispatcher reads a validated execution profile for every task and lead call. An empty mode selects Native for compatibility. The saved task captures the settings used for dispatch. Docker and SBX use a temporary Git index and checkout-index to materialize HEAD outside the private Git directory. A sandbox startup failure or cancellation cannot select Native. No agent command or mount path is taken from the browser.

The optional Docker image is built separately from embedded files. The restricted worker runs on an isolated internal bridge. A distinct gateway on the private bridge and a temporary egress network accepts a fixed set of inference POST paths for the chosen provider. It replaces the placeholder credential with an API key for the upstream HTTPS request. Each job gets new resource names and a separate gateway. The agent root filesystem is read-only, capabilities are dropped and a temporary filesystem is available at /tmp. Offline workers use no network. Docker limits require corresponding daemon support. The internal network assumes a trusted Docker daemon and a current Linux bridge driver. Inference itself can transmit data or consume credits.

The SBX adapter uses local sbx create and sbx exec with stdin, the selected CPU and memory values, shared skills disabled, and no static MCP servers by default. Explicit grants select registered servers for disposable edit jobs. It inherits SBX policy and credentials. For read-only jobs the project is an additional read-only mount and the primary workspace is empty. For SBX discussions, sandbox preparation shares the configured agent deadline with execution. The provider receives an additional two-minute ceiling starting at exec. Stopping the conversation cancels either phase. Automatic cleanup uses an independent timeout so cancellation of a provider does not cancel cleanup. Interrupted creation can leave no registered sandbox. Only a matching missing sandbox result for the interrupted removal is benign. The opt-in retention setting keeps stopped edit environments for manual inspection.

A provider may offer permission modes for one environment. For such edit profiles `Agent.Prepare` resolves an unset `sandbox.permissions` to the provider's default on load or save, accepts the provider's other modes and rejects the setting for every other profile. Saved state written with the earlier `claudePermissions` key still loads. The scheduler copies the resolved sandbox settings into each new run. Existing task records retain their original data.

Openet invokes Claude directly with `sbx exec`, so it must supply Claude's arguments explicitly. For a write call with full permissions the command includes `-- claude -p --output-format stream-json --verbose --dangerously-skip-permissions`. The other edit setting uses `--permission-mode acceptEdits`. For read calls, including planning by a full-permission agent, the command uses `--tools Read,Glob,Grep` and the project mount is read-only. The host still handles Git import and review separately.

On successful completion, import validates the stopped guest output in a new tree, rejects Git metadata, unsupported file types and escaping symbolic links, checks the host task tree for unexpected edits, then swaps in the result while preserving the original Git pointer. The usual host commit and review steps follow. Host Git operations, filters, hooks and external reviews are outside guest isolation. Treat the repository and build tools as trusted. Import errors preserve output for inspection. Power loss or forced process termination can require manual cleanup.

## GitHub and review

The local dashboard works offline with local Git. With sync explicitly enabled, the active project uses the signed-in gh CLI to read the 60 most recent PRs about every 20 seconds while the dashboard is visible. It tracks the head commit, branch or known PR identity, review decision, checks, conflict state, review summaries and top-level comments. Reviewer matching uses known account names or an exact custom login, ignoring case and the GitHub bot suffix. Inline feedback is fetched for pending submissions and matched by commit and line. Full feedback is loaded with the task details. This is an indicator and cannot verify identity or enforce merge policy.

A separate confirmation triggers publishing. Openet checks that the GitHub origin push URL and the gh repository agree, pushes the specific submitted commit and opens a PR if needed. Publishing has up to five minutes, separate from the 27 second sync that follows, and the response to the browser is allowed the same time. A revision can update the prior open branch. A matching merged PR moves the work to done. The app neither auto-merges nor executes PR comments. Configure and authorize bots separately through GitHub.

The CodeRabbit CLI integration starts a separate background review after confirmation or explicit workflow opt-in. It invokes `coderabbit review --agent --committed --base-commit <base>` in the task worktree, verifies its HEAD before and after, and reads structured findings. A review can take up to 20 minutes. Only one local review can run in a project at once. A failed exit, missing completion or positive unreviewed-file count produces an incomplete report. A separate PR request checks the exact open PR and commit before posting the documented review command via gh. With a separate opt-in, validated local CLI reports can trigger one corrective SBX task. No review text is executed as a shell command.

## Rendering and cost

The office uses Blender-rendered backgrounds, a foreground mask, character layers, a hand animation sheet and projected display canvases. Monitor backs are physically modeled in the overview. The three live surfaces are mounted only in the rear view. The camera transitions between predefined views with pan and zoom. The characters use layered artwork and pre-rendered poses. The result is 3D-style animation with fixed viewpoints. There are no full-body 3D character meshes, arbitrary camera orbit or live desktop capture. Model dialogue is synchronized with the active speaker and split into short caption and speech segments. The basic demo uses example recordings. Stand-up captions and work indicators follow the task board.

The server allocates the first free positive desk in a sparse map. Explicit desk IDs must survive a JavaScript round trip. Floor indexes use integer division of (desk − 1) by four. The browser indexes occupied floors, desks and agent IDs on profile changes. An empty floor consumes no additional artwork or agent slots. `rosterID` changes when the team is edited. Subsequent dashboard requests that echo this revision receive only active profile statuses, with missing entries returning to idle. A task index keeps snapshot assembly linear in agents plus tasks. The roster and chat picker render one page of twenty agents at a time. Profile saves and initial loads still process the whole roster.

The browser paints the wall finish, lighting, company marks and desk detail into a cached canvas per camera and brand revision. The same decorated surface supplies the foreground mask and the patches restored between animation frames. The company uniform changes the rendered appearance while preserving each stored profile. All occupied floors reuse the same backgrounds and four animation slots.

Active motion is capped around 15 frames per second and idle motion slows to about 7. Hidden tabs, offscreen offices, open dialogs and paused motion stop the animation loop. The browser respects reduced motion on first use. Idle agents consume no separate provider processes. Use `--jobs 1` to cap provider concurrency and pause motion for low-power use.

An earlier 0.3.0 Linux amd64 development run measured a median 22 ms from process launch to a successful local state request across five runs. Median resident memory was 10.3 MiB after serving the dashboard and a selection of office assets for a four-agent project. These measurements cover only the idle Go process on that host. Browser memory, Git, model providers, worktree disk use and large project histories add separate costs.

## Local speech

Speech is opt-in. Fixed lines use one MP3 with indexed offsets, decoded on first playback and shared by all agents. Speech stops on scene changes, mute, motion pause and hidden tabs. The browser listens for delayed voice availability and filters out nonlocal voices. No speech model ships with the executable.

The local Linux CLI supports an authenticated POST to /api/speech. It accepts an English line of up to 180 characters, a voice variant and a fixed engine identifier. Festival and eSpeak NG receive plain text over stdin. No user text becomes a command argument. The service runs one synthesizer at a time outside the scheduler lock with a four-second deadline and a 2 MiB output limit. It repairs non-seekable PCM headers and returns audio/wav to Web Audio. The hosted and local demos disable this endpoint. These optional tools run as the local user and can read their normal user configuration. Captions remain visible even if speech fails.

## Persistence and trust

The default project key is the first 20 hex characters of SHA-256 over the resolved checkout path. One writer holds an OS file lock. Durable transitions write a temporary file, sync it and replace the target in the same directory. A failed save stops dispatch in that project. Completed run details are archived and loaded on demand. Chat and task summaries grow with project history. Back up the repository and its state together.

The CLI stores an optional office brand in a single atomically replaced file outside project snapshots. A project override applies while its saved brand revision matches the office revision. A new office save supersedes older overrides across open and closed projects without changing project files. Two empty revisions preserve branding from pre-0.5 snapshots. Other processes read shared branding at launch. The latest office save wins. Demo offices stay in memory.

```text
~/.openet/office.json
~/.openet/<project-key>/
  active.lock
  state.json
  desks/openet-desk-<random>/
  runs/BC-101.json
  trees/bc-101-<suffix>/
```

This is a local single-user tool. It relies on provider permissions and your operating system. Worktrees share repository resources, including hooks. The optional isolated modes depend on the external Docker or SBX runtime. The app has no managed interactive shell, development-server manager, MCP registry or secret vault. Inspect outputs and test changes before sharing them. Provider accounts, remote authorization and external reviewer installation are managed separately.

## Tests and extension points

Run `go test -count=1 ./...` and `go vet ./...` from the module root. `go test ./internal/archtest` alone checks module boundaries, layering and the comment rule. On a supported host with cgo, also run `go test -race ./...`. The test suite uses real temporary Git repositories and controlled CLI substitutes. It checks provider invocation, parallel worktrees, cancellation, recovery, snapshots, API access, context boundaries, lead routing, live diffs, review decisions and revisions. The included GitHub Actions workflow defines native checks for Windows, macOS and Linux. Cross-compiling six targets does not verify behavior on all of them.

For optional browser tests, install Python Playwright and point CHROMIUM to a Chromium executable. With a running demo at the default address, use

```sh
python3 qa/browser_flow.py
python3 qa/workspace_flow.py
python3 qa/office_flow.py
python3 qa/speech_flow.py
```

All four accept UI_URL for another local address. The speech test starts with no local browser voices and checks actual Web Audio buffers, late voice discovery, playback controls and settings persistence. On Linux with text2wave and espeak-ng installed, run `OPENET_TEST_SPEECH=1 go test -count=1 -run TestSpeechAdapter` to check both real synthesizers. The office test covers branding scopes, a custom desk on a distant floor and an 83-agent team. The Go tests also build a 1,000-agent roster and check persistence in temporary Git projects. On Linux or macOS run `OPENET=./openet python3 qa/live_editor.py` to start a disposable local project and verify that the editor follows tracked changes even while the substitute provider emits no events. These tests require no provider credentials.

Run `OPENET=./openet SBX_TEST_DELAY=125 python3 qa/sbx_startup.py` to exercise two read-only speakers with an emulated kit fetch longer than two minutes. Omit the delay for a quick check.

Run `OPENET=./openet python3 qa/review_flow.py` on Linux or macOS for the browser test using local substitutes for sbx, CodeRabbit and gh. It checks the exact SBX arguments for full permissions, read-only planning and acceptEdits, as well as file import, cleanup, explicit confirmation and current-line findings. For a live Docker isolation test, build the optional runner and use `OPENET_TEST_DOCKER=1 go test -run TestDockerIsolation -count=1 ./internal/runner/...`. The test sends no requests to external providers. It checks mounts, the read-only root, gateway allowlisting and offline network behavior. The test can use a smaller Node image containing the same gateway via OPENET_TEST_IMAGE. Native SBX virtualization and live accounts require separate checks.

To add a provider, add one definition to the provider catalog: its executable, argument builder, permission modes, credential variables and gateway rules. Nothing else names a provider. Add read and edit tests using the fake provider in internal/testkit. Keep appearance independent of prompts and permissions.

## Adapter protocol

The optional `--adapters` file is a JSON array. Openet reads it once at startup. Paths must be absolute. IDs begin with `ext-` and contain lowercase letters, digits and hyphens. The browser only receives IDs and kinds. The owner installs the adapters outside project worktrees.

```json
[
  {"id":"ext-studio","kind":"provider","executable":"/opt/local/studio-agent","args":["--openet"]},
  {"id":"ext-check","kind":"review","executable":"/opt/local/check-review"}
]
```

Each invocation receives one JSON line on stdin. For a `provider` in Native mode or a `runtime` selected in an agent profile, the request contains `protocol` (1), `kind`, `provider`, `model`, `effort`, `write` and `prompt`. The working directory is the checkout for native chat, a task worktree for native assignments or a temporary copy of committed files for a runtime. A runtime owns launching its indicated provider and enforcing isolation, resource limits and write restrictions. Combining a runtime and a provider adapter delegates provider selection to the runtime by ID. The built-in Docker and SBX adapters support their built-in providers. Missing adapters fail without a fallback.

A `review` or `forge` action appears in the task details for committed submissions in review or done. A `deploy` action appears for done commits. The user confirms an individual action. Its request contains `protocol`, `kind`, `task`, `base`, `commit`, `branch` and `title`. Openet checks HEAD before launch. The adapter should verify the exact commit again and enforce the remote destination and deployment policy. Treat the task title and all repository data as untrusted. These commands run in the host worktree for up to five minutes and may have external side effects.

Write newline-separated JSON on stdout and end with one result. Exit successfully for a valid answer.

```json
{"type":"result","result":"The check completed."}
```

Return `{"type":"error","message":"Explanation"}` and a nonzero exit status on failure. For lead planning the result string contains the usual serialized JSON plan. Never print secrets. The adapter interface supplies explicit task actions. GitHub pull request synchronization and inline CodeRabbit reporting use their own integrations.

## Discovery, permissions and dialogue

`git ls-tree` identifies committed regular files. `git cat-file` reads selected blobs by object ID from the same revision. The scanner never executes dependency managers. Built-in heuristics cover common manifests and can miss complex expressions, generated dependencies and uncommitted changes. Each scan is limited to 15 seconds, a 16 MiB tree listing, up to 96 manifest files, 256 KiB per file, 4 MiB total manifest input and 500 suggestions. A portable `.openet/stack.json` can describe arbitrary technologies. The UI saves bindings separately in the local project state with a revision check. At dispatch the scheduler snapshots each agent's assignments, deduplicates Markdown paths, and caps additional stack context at 96 KiB. Assignments provide context. They do not hide files already in the repository from agents with repository read access.

A dedicated SBX job keeps a stable source mount. The supervisor moves in a fresh snapshot, runs the provider, stops the machine and moves the output into a separate staging tree before import. A host-only marker records that the mount is ready. If cleanup is interrupted, the supervisor refuses to reuse unverified state. A dedicated VM may retain settings, caches and other untrusted code between jobs. Separate service grants require fresh disposable SBX machines.

Conversation transcripts live in project messages, tagged separately from planning prompts. A turn reserves one job slot, checks the call budget for automatic dialogue, takes a snapshot of the topic and prior speakers, and uses the current speaker's read-only provider. Claude dialogue uses an empty tool list. Codex uses its read-only sandbox. Custom adapters must respect the write flag. Human task control and lead plan generation use separate code paths. Conversations do not resume on process restart. Optional GGUF inference has a process-wide concurrency of one. It runs in a temporary directory without repository mounts or provider credentials in its environment. The local CLI and model file must be trustworthy.

### Additional test flows

```sh
OPENET=./openet python3 qa/stack_flow.py
OPENET=./openet python3 qa/desk_flow.py
UI_URL=http://127.0.0.1:7432/ python3 qa/dialogue_flow.py
```

The first two use disposable repositories and substitute executables. The third expects a running demo with a real configured GGUF model and verifies that two different speakers exchange generated lines. Run the basic speech test separately with a plain demo to exercise the recorded voice pack.

