# Progress Tracker

Current state of the project. Read at the start of a task. Update at the end.

## Update rules

- Record what changed in the project, not what you did while working.
- Add an entry only for a task that is complete and passes all checks in `ai-workflow-rules.md`.
- One line per task, max 100 characters. State the outcome a user or developer now has.
- Edit only entries for your current task. Do not reword, reorder, or remove others' entries.
- Do not record: files read, commands run, attempts, debugging steps, reasoning, or file lists. Git holds those.
- Keep to the limits in each section. When Done exceeds 15 rows, delete the oldest.

| Write | Do not write |
|---|---|
| `Added password reset by email link` | `Read auth module, tried two approaches, fixed lint, ran tests` |
| `Fixed duplicate invoices on retry` | `Updated invoice.ts, retry.ts and 3 test files` |

## Now

Max 3. One owner each.

| Task | Owner | Ref |
|---|---|---|
| {task} | {name or agent} | {#issue} |

## Next

Max 5, in priority order. Humans set this list.

1. {task} ({#issue})

## Blocked

| Task | Blocked by | Needs |
|---|---|---|
| {task} | {cause} | {decision or action, and from whom} |

## Known issues

Confirmed defects not yet fixed. Max 10.

| Issue | Impact | Ref |
|---|---|---|
| `TestLegacyImport` fails where `python3` is the Windows Store stub | Windows developers running `go test ./...` | none |
| The owner cannot start the review loop: GitHub refuses a change request on a pull request the same account opened | Anyone using automatic revisions without a reviewer app | none |

## Done

Newest first. Max 15.

| Date | Change | Ref |
|---|---|---|
| 2026-12-23 | Review loop records what it sent, so each comment reaches the agent once and late comments are not lost | none |
| 2026-12-23 | Office CTO: one read-only agent that briefs the lead of every chosen project | none |
| 2026-12-23 | Optional technical spec written by the lead with each plan, published as a draft pull request | none |
| 2026-12-22 | Optional GitHub issue for each task of an accepted plan, closed by the task's pull request | none |
| 2026-12-22 | Office-wide instructions for every agent and an office-wide review workflow | none |
| 2026-12-22 | Office-wide stack entries, including MCP definitions, inherited by every project's agents | none |
| 2026-12-22 | Optional review loop: trusted pull request feedback sends the task back to its agent, up to three rounds | none |
| 2026-12-22 | Optional automatic publishing: a finished task is pushed and opened as a draft pull request | none |
| 2026-12-21 | Custom reviewers from a definitions file, with text and SARIF output | none |
| 2026-12-21 | Interactive runs: an agent's coding task runs in its own live terminal, with automatic finish unless the user types | none |
| 2026-12-19 | Dashboard terminal: a host shell and a shell in each agent's sandbox, on a real pseudo terminal | none |
| 2026-12-19 | No magic values in Go, JavaScript or Python; dashboard constants live in web/constants.js | none |
| 2026-12-19 | Providers, reviewers, environments, speech engines, manifests and actions are catalog entries | none |
| 2026-12-19 | Workspace is split into project, planning, handoff, tasks, conversation, reviewflow, workspace | none |
| 2026-12-19 | No single-character names in Go, JavaScript or Python; only functions carry docstrings | none |
