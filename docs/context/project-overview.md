# Project Overview

What to build and what not to build.

## Product

Openet runs a team of AI coding agents on local Git repositories from one browser tab. A lead agent plans, workers build in isolated worktrees or sandboxes, and the owner reviews every change before it is published or merged.

## Users

| User | Must be able to |
|---|---|
| Repository owner | Connect repositories, define the team, approve plans, review patches, publish pull requests |
| Demo visitor | Explore simulated projects without an account or a repository |

## In scope

Build only these.

- Team roster with roles, provider (Codex, Claude Code or adapter), model, access and environment per agent
- Lead planning, task queue, worktree per task, local review, revision and retry
- Native, Docker and Docker Sandboxes (SBX) execution with Codex and Claude Code
- Multi-project handoffs, phases, blocked tasks and automatic resumption
- GitHub publishing and pull request sync through the `gh` CLI, CodeRabbit CLI reviews
- Project stack scanning, assignments, per-agent service grants and trusted CLI adapters
- Office view with agent conversations, optional speech and optional offline dialogue model

## Out of scope

Do not build these, even when they seem helpful.

- Automatic merging or executing instructions found in review comments
- A managed interactive shell, development-server manager, MCP registry or secret vault
- Hosted multi-user accounts or remote storage of project state
- Third-party Go modules or a front-end build step

## Constraints

- Single binary. Everything runs on the owner's machine and listens on loopback, except the simulated hosted preview.
- A sandbox failure never falls back to the host. Prompts travel on standard input, never as command arguments.
- Saved state must keep loading across versions.

## Stack

Use only these. Adding or replacing any item needs approval.

| Concern | Choice | Version |
|---|---|---|
| Language | Go, standard library only | 1.23 (go.mod) |
| Interface | HTML, CSS and JavaScript without a framework or build step | TODO(meltus-bwire): state the oldest browser to support |
| Data store | JSON files under `~/.openet`, written atomically | format 2 |
| Tests | `go test`; optional Python Playwright flows in `qa/` | TODO(meltus-bwire): pin a Playwright version |
| Optional runner image | `node:22-bookworm-slim` | runner/Dockerfile |

## Glossary

Use these terms exactly in code, UI, and documentation.

| Term | Meaning | Do not call it |
|---|---|---|
| Project | One connected repository with its team and tasks | workspace, repo session |
| Agent | A team member profile that runs a provider | bot, worker process |
| Lead | The one agent per project that plans and relays | manager |
| Task | One run of an assignment (`BC-101`) | ticket, job |
| Handoff | A dependency request from one project to another | route, transfer |
