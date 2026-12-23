# Openet

Run a team of AI coding agents on your Git repositories from one local browser tab. A lead agent plans the work, workers build in their own worktrees or sandboxes, and you review every change before it is published or merged. Everything runs on your machine in a single executable.

## Set up

### 1. Check the requirements

| What | Needed for |
|---|---|
| Git | Always |
| [Codex CLI](https://developers.openai.com/codex/cli/) or [Claude Code](https://code.claude.com/docs/en/quickstart), signed in | Real agent work. The demo needs neither |
| GitHub CLI (`gh`), signed in | Publishing pull requests and syncing reviews. Optional |
| [CodeRabbit CLI](https://docs.coderabbit.ai/cli/) | Local code reviews. Optional |
| Docker or Docker Sandboxes (`sbx`) | Running agents in isolation. Optional |
| Go 1.23 or newer | Only to install with Go or build from source |

Providers may need their own runtime and paid usage.

### 2. Install Openet

Pick one way.

- **Release ZIP.** Download the ZIP for your system from the [releases page](https://github.com/meltus-bwire/openet/releases). Choose amd64 for Intel or AMD and arm64 for Apple silicon and other 64-bit ARM machines. The builds are unsigned, so compare the ZIP with `SHA256SUMS.txt`. Extract it and put `openet` on your PATH.
- **With Go.**

  ```sh
  go install github.com/meltus-bwire/openet/cmd/openet@latest
  ```

- **From source.**

  ```sh
  git clone https://github.com/meltus-bwire/openet.git
  cd openet
  go build -trimpath -o openet ./cmd/openet
  ```

  Use `-o openet.exe` on Windows.

The commands below assume `openet` is on your PATH. Otherwise run `./openet`, or `.\openet.exe` in Windows PowerShell, from the folder that holds it.

### 3. Check your machine

```sh
openet --doctor
```

It lists each tool Openet can use and whether it was found. Install what is missing for the features you want.

## Use

### Try the demo

No account or repository is needed.

```sh
openet --demo
```

**Example team** opens two simulated projects. **My team** switches to empty rosters you can configure. The demo uses temporary data and illustrative code. It never reads a repository or pushes changes. The optional local dialogue model can respond to chat.

Try this walkthrough in the example team.

1. Select **Kai** in **orbit-web**. The camera moves behind the engineer. Click the landscape monitor to inspect the editor, the portrait monitor for the terminal log, or the laptop for tools. Press Escape to close a panel or return to the floor.
2. Select **Handoff** and ask for an expiry field in the session response. Nova relays the request to Aria in **orbit-api**.
3. Under **Projects**, open **orbit-api**, select **Review plan**, review the assignee and approve. Follow the task into **Code review**.
4. Inspect the patch. Approve it or **Request changes**. In **Projects**, use **Send update** to return the agreed field name and format to Kai. Open **orbit-web** to see the reply.
5. Open **Code review** in orbit-web to inspect the existing two-file sample. Select **Reviewer** to see the workflow options.

### Run on your repositories

Use trusted repositories with at least one commit, and commit the code your agents should work from. Local review works without a remote.

```sh
cd path/to/your/repository
openet
```

To work across several repositories at once, name each one:

```sh
openet --repo ./frontend --repo ./backend --jobs 2
```

Openet prints a private link and opens it in your browser.

The paths above are examples. To run a single project, put Openet on PATH and run `openet` in that repository. **Projects → Connect project** accepts another absolute local repository path while the program is running. Repeat the repo flags at the next launch to reopen both histories together. The agent roster, tasks, context paths, project branding overrides, workflow and worktrees persist for each checkout.

Use **one job** for the lightest setup. At two or more jobs, different agents can run concurrently, including on different projects. Each agent gets one slot at a time. Chat and lead planning use the same shared limit. Closing the tab lets the CLI keep working. Stop it with Ctrl+C. If the browser does not open, copy the full private URL printed in your terminal, including its fragment. Keep the link private.

### Your first session

1. **Build the team.** Select **Create agent**. The first agent becomes the lead. Add workers and choose **Read only** or **Edit worktree** for each.
2. **Ask for a plan.** Select the lead in **Team chat** and describe what you want built. Check the proposed tasks and assignees, then approve.
3. **Watch the work.** Each task runs in its own worktree. Select an agent in the office to follow its editor, log and tools.
4. **Review.** Open **Code review**, read the patch, then approve it or choose **Request changes**.
5. **Publish, if you want.** With GitHub enabled, **Publish PR** pushes the reviewed commit and opens a pull request. Openet never merges for you.

The sections below cover each area in detail.

## Configure a project

- **Team** — Select **Create agent**. The first agent becomes lead. Add workers with distinct roles, instructions, provider, optional model, supported effort, access and a 1–180 minute time limit. A blank model uses the provider default. Choose **Read only** for analysis or **Edit worktree** for implementation. To change a profile or designate a different lead, select the agent, then **Profile**. Wait for active work to finish before editing a profile.
- **Project context** — Select **Projects → Context files** for the active project. Enter up to eight project-relative Markdown paths, one per line. A blank list discovers AGENTS.md, CLAUDE.md, docs/project.md, docs/plan.md, docs/architecture.md, .openet/context.md, CONTEXT.md and README.md when present. Openet includes the first 8 KiB of each file from this project's main checkout before each provider call. Uncommitted context changes can therefore reach the provider even though coding tasks start from a commit. Keep credentials and sensitive unrelated material out of these files.
- **Appearance** — Choose gender and skin tone from eight character presets, then choose an original outfit, hoodie or branded hoodie and fabric color. Leave **Company color** checked to follow theme changes.
- **Planning** — Select your lead in **Team chat**. Ask for a plan with independent tasks. Check the proposal and assignees before approval. **New task** directly queues an assignment. **Pause queue** lets running jobs finish. Cancel runs from the task view. Retry creates a fresh task and retains the previous worktree. Read-only tasks leave no worktree or branch behind, and a worktree is removed once a revision replaces its submission.

## Let the agents talk

Choose **Team chat → Discuss**. Select Coffee break, Side chat or Stand-up, two to four speakers, and a turn count. Try “What should the API return when a session expires?” or leave the topic empty. Each turn sees prior lines and current project activity. The speaker's name, model and words appear in the office and team chat. Read the thread there after a scene ends. End a running conversation with the stop button next to Discuss.

With a local project, the default is each agent's configured provider, model and execution environment. Each turn is a separate read-only job. Provider usage can incur charges. The model receives the topic, teammates, assigned stack names, recent conversation, task titles, blockers and review status. Choose providers allowed to see that information. Dialogue cannot approve a plan, launch a command through Openet or resolve a blocker. Model suggestions can be wrong. Verify them before acting.

**Automatic conversations** starts at zero calls. Set a daily allowance in Discuss to let visible idle breaks and stand-ups invite teammates. They share the project's UTC-day allowance, have a three-minute cooldown and yield to coding work between turns. An attempted automatic turn consumes one call even if it fails. Manual conversations have their own explicit turn count. Jobs can continue after you leave the page. Closing the CLI ends an unfinished conversation.

For an optional offline conversation model, install a compatible llama.cpp CLI and obtain a trusted chat GGUF with a built-in conversation template. Example for Linux, using your own paths

```sh
openet --repo . --llama-cli /absolute/path/llama-cli \
  --dialogue-model /absolute/path/chat.gguf --dialogue-label "Office model"
```

The optional model replaces the provider for group dialogue only in local projects. Planning and coding keep their normal providers. A demo started with these flags also generates team chat responses and allows a click on Coffee, Side chat or Stand-up to start an exchange. Coding in demo mode stays simulated. Plain `--demo` uses recorded sample lines and no model. Model weights and llama.cpp are separate from all release downloads. The preview uses Qwen2.5-0.5B-Instruct Q4_K_M with llama.cpp b6500. A larger instruction model can improve accuracy at higher memory cost.

## Configure an open technology stack

1. Open **Projects → Project stack** for the active repository. **Detected** scans the committed tree. You can also run `openet --scan-stack --repo .` to print suggestions as JSON.
2. Review a suggestion or choose **Add technology**. Enter any name, category and version. Use arbitrary tools, libraries, frameworks or private platforms. Optional fields include a runtime requirement, documentation, skills, test and install hints.
3. Assign specific engineers or the current team. Assigned local Markdown is read from the project when work starts. HTTPS documentation is supplied as a URL. Commands are hints for the model. Only assign trusted material, especially to agents with edit permission.
4. Configure any additional SBX services. Individually check **Allow services** for the relevant agents, then confirm exactly what will be granted. Review access when changing roles. Edits affect subsequent runs. Already running jobs retain their original configuration.
5. Use **Export stack** and commit the result as `.openet/stack.json` to share it, or use **Import JSON** in another project. Names, paths, commands and environment variable references are shared. Local assignments and grants are excluded. Inspect the exported file before sharing.

Example manifest

```json
{
  "format": 1,
  "stack": [
    {"name": "Elixir", "category": "Language", "version": "1.18", "test": "mix test"},
    {"name": "Internal SDK", "category": "Spatial data", "version": "3",
     "documentation": "docs/sdk.md", "skills": ["skills/maps/SKILL.md"],
     "runtime": "sbx", "domains": ["api.example.com"], "mcp": ["maps-dev"],
     "credentials": ["github=OPENET_SECRET_GITHUB_DEV"]}
  ]
}
```

For the second entry, substitute your own files, domain, registered SBX MCP name and supported SBX service. Supply the named environment variable through your secret manager to the Openet process at launch. Never enter real credentials into stack fields. The CLI takes these prefixed variables out of the child environment and supplies approved values to `sbx secret set --sandbox` on stdin. Separate sandbox grants are available only to disposable SBX edit jobs. Additional network rules use exact DNS names. SBX's own global policy, preexisting secrets, configured MCP servers and network restrictions still apply. Treat access to each service as a separate trust decision.

### Share technologies across the office

A stack entry normally belongs to one project. To define a technology once for every project you open in the same office, choose **Applies to → Whole office** when adding it in **Project stack**. Typical uses are a shared MCP server, an internal service, or a company-wide library.

- **Who gets it:** every agent in every project receives the entry as context on its next run. There is nothing to assign per agent. An entry that requires an execution environment is skipped for agents that run in a different one.
- **Sandbox services:** tick **Allow these services for every SBX edit agent** to give the entry's domains, MCP servers and credential references to every agent that can be granted services (SBX, edit access, automatic cleanup). Openet asks you to confirm. Other agents get the entry as context only.
- **Limits:** an office entry cannot point at project files, because projects differ. Use an HTTPS documentation link and no skill files.
- **Overriding:** a project entry with the same name, category and version takes the office entry's place in that project.
- **Storage:** office entries are saved in `office-stack.json` in the Openet state directory, beside the office branding, and load for every project that uses that directory.

As with project entries, Openet records which MCP servers an agent may use and passes that to the sandbox. It does not run or host MCP servers.

### Set rules and review settings for the whole office

Two more things can be set once for every project in the office.

- **Office instructions.** In **Settings → Office instructions**, write rules that hold everywhere, such as how to write commit messages or what never to commit. Every agent in every project receives them before its own instructions, on its next run. The agent's saved profile is not changed. Up to 4000 characters.
- **Office workflow.** In **Workflow**, choose **Applies to → Whole office** before saving. The reviewer, GitHub sync, automatic publishing and automatic revision settings are then applied to every open project, and a project you add later starts from them. A project can still be changed on its own afterwards with **This project**.

Both are saved in `office-settings.json` in the Openet state directory.

## Appoint an office CTO

The office CTO is one agent for the whole office. It belongs to no team. You brief it once and it writes an objective for the lead of each project you pick.

- **Appoint it:** **Settings → Office CTO**. Choose a name, provider, model, reasoning effort, timeout, where it runs and its instructions. It is saved in `office-settings.json` beside the project folders, so every project sees the same CTO. The CTO is always read-only and never gets a worktree.
- **Brief it:** **Projects → Brief the CTO**. Enter an objective and tick the projects it applies to. The project you have open can be one of them.
- **What it sees:** for each ticked project, the name, the lead, the team and the most recent tasks with their states, plus the office instructions. It runs in the repository of the project you brief it from and does not read the files of the others.
- **What happens next:** the CTO writes one brief per project. Each brief arrives in that team's chat as a planning request to the lead. A busy lead gets it when free. The lead's plan waits for your approval unless that project assigns automatically, and technical specs and issues apply if you switched them on.
- **Cost:** one provider call for the CTO and one planning call for each briefed lead.
- **If it fails**, no briefs are sent and **Activity** shows the reason.

**Coordinate phase**, below, is the older, narrower tool: the open project's lead briefs the other projects through handoffs and cannot brief its own team.

## Coordinate projects

**Projects → Coordinate phase** lets the open project's lead act as coordinator for up to 16 other connected teams. The lead drafts a brief per selected project and forwards it through the existing lead handoff workflow. Developer assignments stay in their own repositories. Run the coordinator's own work through its team chat. Each destination has independent **Settings → Team automation** controls.

- **Automatic assignment** lets a lead start valid worker plans directly. It is off by default.
- **Automatic resumption** continues agent-reported dependencies only after all linked destination tasks are done, up to three times per chain. A continuation uses the original task's saved commit. Marking a task done records a decision and does not prove the change has deployed. The source engineer should verify the interface.
- **Action items** includes blocked work. For human intervention, inspect the request, complete the external step yourself and choose **Provide update and continue**. Share an outcome rather than secret values.

## Reuse an SBX desk

In **Edit agent**, choose Docker Sandboxes, Edit worktree and **Reuse a dedicated microVM for edit tasks**. Openet creates it on the first edit, then stops it between jobs. Tools and home files persist, including anything the agent installed there. Every task receives fresh project files. Chat and planning use separate disposable snapshots. To start clean, disable reuse, save, then re-enable it. A change to provider, CPU, memory or Claude permission mode also detaches the old VM. See **Activity** for the old name and inspect it before using `sbx rm NAME`. Interrupted jobs may leave separate temporary directories shown in the log. Keep the default disposable mode for untrusted changes or scoped stack grants.

## Install custom adapters

Use `openet --adapters /absolute/path/adapters.json` with a trusted file outside the project. The list can contain providers, execution runtimes, code reviewers, Git hosting tools or deployment tools. See **Architecture → Adapter protocol** for the request and response format. These programs execute with your operating system permissions. Install only programs you trust.

## Brand your office

Open **Settings → Company branding**. Enter a name, upload a logo or use the automatic initial, set an accent color, and preview a wall finish. Choose **Company color**, **Natural oak** or **Graphite**. PNG, JPEG and WebP files up to 5 MiB are converted locally to a compact PNG up to 96 pixels per side. The dashboard, browser tab, office and meeting signs, lighting, desk accessories, laptop lids and over-the-shoulder tools use the brand. **Dress everyone in branded hoodies** covers current and future agents. Turn it off to restore personal outfits.

**Entire office** is the default when saving. It replaces existing project branding for all checkouts sharing the same Openet data directory, including projects that are closed or added later. All projects in the current process update immediately. Restart separate CLI processes to pick up the saved office. Use a separate `--state-dir` for a different company. Demo changes are temporary and scoped to the selected demo team.

Use **This project only** for a client-specific look. To rejoin the office theme, open that project's branding editor and click **Use office branding for this project**. Older per-project branding stays in effect until the first office-wide save. **Reset** previews the original theme before you save.

## Grow a team

Each new agent gets the first available desk. Openet reuses vacancies and adds floors as needed. A floor has four desks. Each has two monitors and a laptop. Choose a vacant desk or **Enter desk number** to position an agent manually, including on a new floor. Click the arrows beside the floor number to cycle through occupied floors. Click the number to jump to a floor. Search **Agents** by name, role, status, `floor 5` or `desk 17` and select a result to move to that engineer's screens.

There is no fixed team size. Only the four visible stations animate. The roster shows 20 results per page and idle agents start no provider processes. The `--jobs` setting controls simultaneous calls separately, from 1 to 16. Very large teams consume more memory and storage. The lead receives the worker directory for planning, which counts toward the model's context limit. Direct assignments remain available.

## Choose how an agent runs

Select an agent, then **Profile → Edit agent → Execution environment**. Configure each lead as well as each engineer. Settings apply to the next call. New agents start in Native mode. The hosted demo only simulates these settings.

| Mode | Where the coding CLI runs | Network and credentials |
|---|---|---|
| Native | Directly on the host | Uses your provider sign-in and host permissions |
| Docker container | A new Linux container for each call | Provider-only gateway using an API key, or offline |
| Docker Sandboxes · SBX | A fresh microVM or a dedicated edit VM | Your SBX network policy and provisioned credentials |

Both isolated modes use only a temporary copy of tracked files at the relevant commit. No host Git metadata, home directory or Docker socket is mounted into the agent by Openet. Avoid committing credentials. Context Markdown is separately read from the main checkout and included in prompts. Read-only tasks, chat and lead planning always use disposable read-only project mounts. Successful edit results are imported into the task worktree after stopping the guest. Follow the terminal events while the sandbox runs. Its patch appears after import. The guest does not have the host Git history, untracked dependencies or initialized submodules.

Set the CPU count and memory in MiB. Suggested starting values are 1 CPU and 1024 MiB. The minimum specified memory is 512 MiB. A zero uses the runtime default, which may be unlimited. This limit applies to the worker, separate from the host supervisor, Docker gateway and external reviewers. If the runtime cannot start with the requested settings, Openet reports the failure and never retries on the host.

Leave **Remove the edit sandbox after each run** checked for automatic cleanup. If you disable it, inspect the stopped runtime and private copy named in the run log. An isolated edit run uses a fresh sandbox each time. The Docker gateway and networks are temporary even when retaining the stopped worker. After a host crash, check `docker ps -a`, `docker network ls` or `sbx ls` for leftover resources beginning with `openet-`. Only remove the specific resources you have inspected. Retained files can contain source or sensitive output.

### Docker on Linux

Install a current [Docker Engine](https://docs.docker.com/engine/install/) with Linux containers, an accessible local daemon, and support for isolated internal bridges and multiple networks. Use a trusted Docker context on the same computer as Openet. Build the optional provider image once from the embedded recipe. The build downloads dependencies and can use over 1 GB of disk before build caches and working copies. The build context contains only the recipe and gateway.

```sh
openet --build-runner
openet --doctor
```

For **Provider only**, have your secret manager set ANTHROPIC_API_KEY for Claude Code, or CODEX_API_KEY or OPENAI_API_KEY for Codex, in the environment that launches Openet. A host subscription login does not supply these keys. API usage can incur separate charges. Never paste keys into the dashboard. The short-lived gateway holds the key and can be inspected by Docker administrators. The isolated agent receives a placeholder. The gateway allows selected inference endpoints only. Features requiring unrelated hosts, package downloads or additional provider endpoints may fail. **Offline** disables networking, which also prevents calls to hosted models.

If the doctor reports unavailable CPU or memory limits, enable cgroup delegation on your Docker host or explicitly choose zero for the affected settings. For a rootless daemon that maps your UID unchanged inside containers, launch with OPENET_DOCKER_USER=host. The usual rootless mapping is container UID 0 to the non-root daemon user.

### Claude Code permissions in SBX

Select **Claude Code**, **Edit worktree** and **Docker Sandboxes · SBX** to see **Claude permissions**.

- **Full permissions in SBX** is the default since 0.5.2, including for existing Claude SBX edit profiles. On the next edit task Claude can run shell commands, edit files and run tests inside the microVM without per-tool approval. Use trusted projects and limit the network access and credentials you grant through SBX.
- **Accept edits (acceptEdits)** restores the previous behavior for that agent. Claude can edit files automatically. Commands that need confirmation can fail during an unattended task.

The task details and run log show the selected mode. Chat, lead planning, handoffs and read-only tasks still use only Read, Glob and Grep. Native and regular Docker edits keep `acceptEdits`. Codex permissions and Openet's review and merge controls are unchanged.

### Docker Sandboxes on Linux

Follow the [official SBX installation instructions](https://docs.docker.com/ai/sandboxes/install/) for a supported machine with hardware virtualization. On Ubuntu 24.04 or later, use Docker's apt repository and the docker-sbx package. A local microVM requires access to /dev/kvm. Docker Engine alone does not install SBX.

```sh
sbx --version
sbx login
sbx policy ls
openet --doctor
```

Use a recent standalone SBX CLI with the documented create and exec flags. Configure [SBX credentials](https://docs.docker.com/ai/sandboxes/configuration/credentials/) for the selected provider before dispatch. Use a noninteractive credential available to new sandboxes, such as an Anthropic API key in the SBX secret store. Openet does not change your global SBX network policy, import host logins or select cloud VMs. The optional Docker provider image is unnecessary for SBX.

#### Slow first startup in a conversation

Openet allows SBX to fetch the agent kit and start the guest within the speaker's **Profile → Limit (min)**. For group discussions the two-minute model reply timer starts after sandbox creation. The overall agent limit still applies. You can stop the conversation while SBX is starting. Each speaker still runs in a disposable read-only sandbox, even with dedicated edit machines enabled.

If startup times out, check SBX separately from Openet in a terminal. This example creates a temporary Claude sandbox with no project mounted, then removes only that test sandbox on success. The first launch may download a kit. Run it as the same user who starts Openet.

```sh
name="openet-check-$(date +%s)-$$"
time sbx create --name "$name" --skills off --static-mcp none claude && sbx rm --force "$name"
```

If this succeeds, retry **Team chat → Discuss**. If it fails, check the first error from SBX. The message about resolving a Claude kit is informational. If the standalone process is killed on Linux, check for memory pressure with `free -h` and `journalctl -k -b | grep -Ei 'oom|out of memory|killed process'`. A successful creation checks startup only. It does not test your Claude account.

## Send work between teams

Both projects must be open and have leads. In **Projects → New handoff**, select the requesting engineer and destination. Describe the needed contract or dependency. A worker can also initiate a handoff from its task response. The source lead prepares a brief in its own context. The destination lead receives the brief and plans in the destination project's context. These planning calls can incur provider fees. The proposed implementation waits for your approval unless the destination enables lead delegation.

Track both sides in **Projects**. A destination worker can send a brief reply, or you can use **Send update**. The update appears in the requesting team and is included in the requesting engineer's next assignment. A task that requests a dependency becomes blocked. Provide a manual update or use automatic resumption. Branch merges remain manual. Reopen both projects to retry an interrupted handoff.

## Inspect the office

Click a desk label or agent, or press 1–9 to select by roster position. Use the wheel or + and − to zoom, then drag to pan. The office overview shows the backs of the displays. Only the over-the-shoulder scene shows the screen contents. Each workstation has two monitors and a laptop. The read-only editor shows the assignment, tracked Git changes during a Native edit run, then the submitted patch or findings. New untracked files appear after staging. The terminal shows recorded provider events. It has no interactive shell.

Use the motion control to pause or resume and the speed control for 1×, 2× or 4×. Motion defaults to paused if your system requests reduced motion. **Stand-up** shows current task statuses. Click a status to inspect it. Use **Discuss** to invite speakers. In **Settings**, choose automatic stand-ups, idle breaks or optional office speech. Automatic model calls require a separate daily allowance.

### Hear dialogue and stand-ups

Open **Settings → Office**. Check **Speak dialogue and stand-up updates**, choose **Automatic**, then click **Test female voice** and **Test male voice**. Close Settings, resume motion and try **Coffee**, **Side chat** or **Stand-up**. The speaker button in the office controls music separately. Speech is off by default. You can test the voices even if automatic speech is off.

- **Built-in English** plays two offline synthetic voices selected by the agent profile. No setup, account, API key or external voice service is needed. The recordings cover social dialogue, example tasks and six stand-up statuses. Generated dialogue and custom task titles stay in captions when using the recorded pack.
- **Automatic** uses built-in lines and reads custom titles through a local English browser voice or, in local Linux mode, Festival or eSpeak NG. If none works, the status is still spoken using the built-in voice.
- **Browser** lets you select a local English voice for each profile type. Openet updates the choices when the browser finishes loading voices. Remote voices are excluded.
- **Festival** and **eSpeak NG** appear when the corresponding executable is on PATH in local Linux mode. They generate audio on demand. The browser plays the result. Demo mode has no access to host speech executables.

Optional Ubuntu setup for custom titles with Festival

```sh
sudo apt install festival festvox-us-slt-hts festvox-kallpc16k
openet --doctor
```

Festival uses `text2wave` directly, with SLT and Kal when available and the configured default otherwise. Leave port 1314 alone. To use eSpeak NG instead, install `espeak-ng`. Restart the CLI after installing tools. If a test stays silent, unmute the tab, check the system output and try **Built-in English**. Some browsers require a click after a reload to allow audio. Animated dialogue needs motion to be running in a visible tab with Settings closed.

### Read formatted answers

Team chat messages, lead plans, task results and review findings are rendered as Markdown: headings, bold, italic, strikethrough, inline code, code blocks, lists and task lists, quotes, tables and links. Links open in a new tab and only `http`, `https` and `mailto` addresses become links. Agent output is treated as untrusted: any HTML in it is shown as text, never run. The Activity log stays plain, and the Terminal is a real terminal.

### Open a terminal

Openet has two kinds of interactive terminal. Both are real terminals: prompts, editors, full-screen tools and Ctrl+C work. Neither is available in the demo.

- **Terminal** in the top bar is your own shell on this machine, not in a sandbox. It opens in the repository, or in any folder whose full path you type. `~` stands for your home folder. It runs PowerShell on Windows and your login shell elsewhere.
- **Terminal** on an agent (in its focus bar, its monitor view and its details) opens a shell where that agent runs, so what you see matches what the agent sees. While the agent has an interactive run in progress, the same button opens that run instead.

| Agent environment | Where the shell runs | What persists |
|---|---|---|
| Native | On your machine, in the agent's newest task worktree, or the repository when it has none | Everything, as in any host shell |
| SBX with a dedicated machine | Inside the agent's machine. A stopped machine is started first | Anything you install, until the machine is recreated |
| SBX without a dedicated machine | No shell: the sandbox exists only during a run. Turn on the dedicated machine in the agent profile | Not applicable |
| Docker | In a new container from the runner image, with the agent's folder mounted at `/project`, a read-only root file system and no network | Only changes under `/project` |

The SBX shell follows the network policy you configured in sbx, the same as the agent. When an agent's run ends, Openet stops its dedicated machine, which also ends a shell open in it. Closing the shell stops the machine unless the agent is running.

There is one shell per agent and one host terminal. **Hide** keeps the shell running and reopening shows its recent output again. **End shell** stops it, and every shell stops when Openet stops. Ctrl+C copies when text is selected and interrupts otherwise, Ctrl+Shift+C always copies, and Ctrl+V pastes.

A terminal runs with your permissions for the host shell, and with the sandbox's permissions for an agent shell. Anyone who has the private Openet link can open one, so keep the link private.

### Watch and steer an agent in its live terminal

By default an agent runs each task as one unattended command and you see its progress as log lines. Turn on **Interactive runs** in an agent's profile to run its coding tasks in the agent's own terminal interface instead. Open the agent's **Terminal** during a run to watch it work and to type into it: answer its questions, approve a prompt, correct its course.

- **Nobody types:** the task finishes when the agent ends its turn, and its changes go to review as usual.
- **You type anything:** you are driving. The task stays open across turns until you press **Finish task**. **End shell** aborts the run instead.
- **The agent asks something first:** a trust or permission prompt keeps the run waiting until you answer it or the agent's time limit ends the run. A folder you have not trusted before prompts once.

Only coding tasks use the live terminal. Chat, lead planning, reviews and office conversations stay unattended because Openet needs their structured answers. The switch needs an edit agent and a provider whose terminal interface Openet can follow; the profile lists them. It is available in every execution environment. In SBX and Docker the provider must be signed in inside the sandbox, or the terminal shows the provider's sign-in message and waits for you.

During an interactive run Openet keeps three hidden files in the task folder (`.openet-task.md`, `.openet-settings.json`, `.openet-turn.json`) and removes them before the changes are recorded.

## Review and integrate

In **Settings → Workflow → CodeRabbit**, optionally enable automatic local CLI review for new commits. This permits the reviewer to send changes outside your computer. A second option allows one automatic SBX follow-up for an unpublished submission with completed CLI findings. It asks the original SBX agent to verify the findings and fix confirmed issues. The revision is reviewed again. Incomplete reviews, GitHub comments and subsequent findings require human action. These options default to off. No automatic merge or deployment occurs.

Each new task gets a branch and worktree based on the project's committed HEAD. Successful edit jobs stage all non-ignored changes in that worktree and commit locally if files changed. Read-only tasks return findings. In **Code review**, inspect the result, file diffs, task log and commit. Run your project tests and check for sensitive files before merging or publishing. **Request changes** queues a revision for the same agent starting at the submitted commit when available. The review keeps the original base so the full change remains visible.

**Approve & mark done** records a local decision. Merge the reviewed branch yourself from your target checkout. Replace the sample name with the branch shown in the task.

```sh
git worktree list
git diff HEAD...openet/bc-101-EXAMPLE
git merge --no-ff openet/bc-101-EXAMPLE
```

For optional GitHub integration, install and authenticate the GitHub CLI (`gh auth login`), then enable **Sync GitHub pull requests** under **Settings → Workflow**. Choose You, CodeRabbit, Greptile, Copilot or a custom reviewer login. Openet checks reviewer names against existing PR feedback. Install and configure any external reviewer separately on GitHub.

**Publish PR** asks for confirmation before pushing the reviewed commit to a GitHub origin and opening or updating a PR. The origin's push address may be `git@github.com:owner/repo.git`, `https://github.com/owner/repo.git` or an `ssh://` address, including `ssh://git@ssh.github.com:443/owner/repo.git` for networks that block SSH on port 22. To switch, run `git remote set-url origin ssh://git@ssh.github.com:443/owner/repo.git` in the repository. If the origin has a separate push address, also run `git remote set-url --push origin ssh://git@ssh.github.com:443/owner/repo.git`, and check the result with `git remote get-url --push --all origin`. When the origin has several push addresses, every one of them must point at the same GitHub repository, or Openet refuses to publish. A push can succeed even if PR creation fails. Check the remote before retrying. The active project's visible dashboard checks recent PRs about every 20 seconds. Use **Sync PRs** for an immediate check. Merge on GitHub. Openet records a merge for the matching commit. No automatic merge is performed.

Worktrees remain available for inspection after review, failure or cancellation. After integrating your changes and verifying the worktree is clean, use `git worktree remove <task-folder>` and `git branch -d <task-branch>` if you want to reclaim space.

### Publish finished tasks automatically

By default nothing leaves your machine until you press **Publish PR** on a reviewed task. To have Openet publish for the agents, enable **Publish finished tasks automatically** under **Settings → Workflow**. It needs **Sync GitHub pull requests** to be on.

- When an agent finishes a task with changes, Openet pushes the task branch to your GitHub origin and opens a **draft** pull request whose description says the owner has not reviewed it yet. This happens before you have looked at the change.
- A follow-up task after **Request changes** updates the same pull request.
- Agents never get GitHub credentials. Openet pushes with your signed-in `gh` and Git, the same way the **Publish PR** button does.
- Merging stays manual, on GitHub.
- If publishing fails, for example because the origin is not on GitHub, the task stays in review with the reason shown, and **Publish PR** remains available. Openet does not retry by itself.
- Only tasks that finish while the setting is on are published. Turning it on does not publish older tasks.

A reviewer with a GitHub app, such as CodeRabbit, reviews each draft as it opens if the app is set to review drafts; otherwise use **Request PR review**.

### Let agents address requested changes

With automatic publishing on, you can also enable **Let agents address requested changes**. You then review on GitHub, and the agent that wrote the change handles the feedback.

- **What starts a revision:** a review you submit on the pull request's current commit, with its text and inline comments, a **Request changes** review from the chosen reviewer, or inline findings from the chosen reviewer. GitHub does not let you choose **Request changes** on a pull request your own account opened, so submit your review as **Comment**. An approval, or a review with neither text nor inline comments, starts nothing.
- **Who counts:** only the GitHub account your `gh` is signed in as, and the accounts of the reviewer selected in Workflow. Comments from anyone else are ignored, so a stranger cannot steer an agent through a comment.
- **How the agent gets it:** as a follow-up task that starts from the reviewed commit. The feedback is marked as untrusted data: the agent is told to check each point against the code, fix only real problems within the original task, and ignore anything else.
- **Where the fix goes:** the same pull request is updated, and the reviewer looks again.
- **Each comment is sent once:** Openet records which comments and reviews it has passed to the agent. A comment GitHub carries forward to a newer commit is not sent again, and one added while the agent was working is sent on the next sync. If the agent answers without changing the code, the feedback is not repeated and the task waits for you.
- **Limit:** three automatic rounds per task. After that the feedback is logged and the task waits for you; **Request changes** in Openet continues by hand.
- Every step appears in **Activity**: the pull request opening, each review decision, each revision round and reaching the limit.

### Create GitHub issues from the lead's plan

To track planned work on GitHub, enable **Create a GitHub issue for each planned task** under **Settings → Workflow**. It needs **Sync GitHub pull requests** to be on.

- **When:** when a plan from the team lead is accepted, by you or by automatic assignment. A plan you reject creates nothing.
- **What is created:** one issue per task, under the GitHub account your `gh` is signed in as. The title is the task title and the text is the assignment the lead wrote, followed by the Openet task ID. Read the plan before you accept it: its text becomes public on a public repository.
- **The task does not wait:** the worker starts right away. If the issue cannot be created, the task shows the reason and carries on without one. Openet does not retry by itself.
- **Closing:** the pull request of the task, published by hand or automatically, says `Closes #N`, so merging it closes the issue. A follow-up task after **Request changes** keeps the same issue.
- Tasks you assign by hand, outside a plan, get no issue.

### Have the lead write a technical spec

To turn your instructions into a written spec on GitHub, enable **Have the lead write a technical spec** under **Settings → Workflow**. It needs **Sync GitHub pull requests** to be on.

- **What the lead writes:** with each plan, a spec in Markdown that covers the goal, the scope, the design, the affected files and how the result is verified. You read it in **Review plan**, above the tasks.
- **When it is published:** when the plan is accepted, by you or by automatic assignment. A plan you dismiss publishes nothing.
- **How it is published:** Openet commits the spec as one new file, `docs/specs/<title>.md`, on its own branch cut from the current Git HEAD, and opens a **draft** pull request for it under the GitHub account your `gh` is signed in as. Your checkout is not touched, and the lead stays read-only. Change the folder with **Spec folder**; it must be a path inside the repository.
- **Review it like code:** the spec is written by a model. Read it on the pull request, edit it there, and merge it yourself. On a public repository it is public as soon as the plan is accepted.
- **With issues on:** issues are created after the spec is published, and each one links to the spec's pull request.
- **If publishing fails**, for example because a spec with the same file name exists, the reason is shown under the plan in chat and the tasks carry on. Openet does not retry by itself.

### Set CodeRabbit up for the loop

For CodeRabbit's GitHub app to take part, install it on the repository and add a `.coderabbit.yaml` to the repository root. Two settings matter for Openet:

```yaml
reviews:
  auto_review:
    enabled: true
    drafts: true
  auto_approvals:
    enabled: true
```

`drafts: true` makes CodeRabbit review the draft pull requests Openet opens; without it, it waits until a pull request is marked ready. `auto_approvals` makes it submit **Request changes** for blocking findings and approve once they are resolved. Add `path_instructions` and `knowledge_base.code_guidelines` to tell it what to look for and which of your documents define your standards. Select CodeRabbit as the reviewer in Workflow so its feedback counts.

### Request a CodeRabbit review

Open **Code review → Reviewer → CodeRabbit**. Choosing a reviewer alone sends nothing. Select a submitted edit with a commit and use either route.

- **Review with CLI** works before publishing a PR. Install the [CodeRabbit CLI](https://docs.coderabbit.ai/cli/) and run `coderabbit auth login`. Confirm the request to review the committed change from the recorded base. The CLI runs on the host in the task worktree, outside the coding sandbox. It can send the code and context to CodeRabbit. You can cancel a running review. An interrupted review or one with missed files is marked incomplete. Findings from partial runs can still be useful.
- **Request PR review** requires a connected GitHub repository, authenticated gh, an open PR and the CodeRabbit GitHub app installed on that repository. After confirmation Openet checks the PR URL and current head, then posts `@coderabbitai review` on the PR. Each submission can issue that request once. The review may take several minutes. A posted request does not guarantee the bot ran.

### Add your own reviewer

Any review tool that runs from a command line, or reviews pull requests from a GitHub account, can be added without changing Openet. Describe it in a JSON file you trust, kept outside the project, and start Openet with `openet --reviewers /absolute/path/reviewers.json`. The reviewers appear in **Code review → Reviewer** beside the built-in ones.

```json
[
  {
    "name": "Semgrep",
    "accounts": ["semgrep-app"],
    "requestComment": "@semgrep review",
    "local": {
      "executable": "semgrep",
      "arguments": ["scan", "--sarif", "--baseline-commit", "{base}"],
      "format": "sarif",
      "setupHint": "install Semgrep and run semgrep login"
    }
  }
]
```

| Field | Meaning |
|---|---|
| `name` | The name shown in the reviewer list. It cannot repeat a built-in or earlier name |
| `accounts` | GitHub accounts whose pull request comments count as this reviewer's feedback, in lower case without `[bot]` |
| `requestComment` | The comment **Request PR review** posts to ask for a review. Leave it out when the tool cannot be asked that way |
| `local.executable` | The command **Review with CLI** runs in the task worktree: a name on your PATH or a full path |
| `local.arguments` | Its arguments. `{base}` is replaced by the commit the change starts from |
| `local.format` | How to read what the command prints: `sarif` or `text` |
| `local.setupHint` | The message shown when the command is not installed |

A reviewer needs `accounts`, `local` or both. Openet reads only what the command prints to standard output.

- **`sarif`** reads a SARIF 2.1.0 log and shows each result with its file, line, level and message, up to 60. The exit code is ignored, because many tools exit with an error when they find something. Output that is not a SARIF log marks the review incomplete.
- **`text`** works with any tool. Exit code 0 means no issues and the output becomes the report message. Any other exit code means issues were found and the output is shown as one finding. A failing exit with no output marks the review incomplete.

The command runs with your permissions in the task worktree, like an adapter. Automatic review and automatic corrections work with a custom reviewer that has a local command.

Use **Sync PRs** to refresh feedback. Expand **Findings** or read notes alongside the diff. Openet matches inline GitHub comments to the submitted commit, path, line and diff side. Each source shows up to 60 findings. Review costs depend on your provider plan. GitHub comments never become automatic instructions. To follow up, choose **Request changes** and enter your own directions. Other configured reviewer accounts are tracked through GitHub feedback.

## Options

| Flag | Behavior |
|---|---|
| `--repo PATH` | Repeat for each checkout. Defaults to the current directory |
| `--demo` | Temporary simulator |
| `--port N` | Local port, default 7432. Use 0 to choose a free port |
| `--jobs N` | Shared concurrent provider limit from 1 to 16, default 2 |
| `--state-dir PATH` | Data and worktree parent outside the projects, default ~/.openet |
| `--no-open` | Print the URL without opening a browser |
| `--doctor` | Check Git, coding and review CLIs, speech tools, Docker image and daemon limit support |
| `--build-runner` | Build the optional local Docker image using the embedded recipe |
| `--version`, `--help` | Show version or help |

## Trust and recovery

Git worktrees separate file changes. They provide no operating-system sandbox. Only connect projects, hooks, integrations and providers you trust. Providers can send code, context and chats to their services. Agent-generated briefs and replies can contain sensitive information. Connect projects together only when they are allowed to share information. Provider permissions and supported non-interactive commands vary by version.

History, prompts, diffs and logs may contain sensitive data and are stored locally without encryption. Back up both the repository and its Openet data. The resolved checkout path determines the data directory. An exclusive lock prevents concurrent writers. Interrupted runs are marked failed, queued work reopens paused, and interrupted handoffs require retry. Inspect existing worktrees before retrying.

For an upgrade from 0.1, stop the older CLI. The first launch uses Python 3 once to read the earlier SQLite snapshot in read-only mode. The new JSON snapshot sits alongside the original database. Fresh installations require no Python.

## Develop Openet

Use Go 1.23 or newer from the directory containing go.mod. The only third-party Go packages are the two pseudo-terminal libraries behind the dashboard terminal, and Go downloads them on the first build. The web assets, including the vendored xterm.js under `web/thirdparty/`, are included. There is no front-end build step.

```sh
go vet ./...
go test -count=1 ./...
go build -trimpath -o openet ./cmd/openet
./openet --demo
```

A local build reports its version as `dev`. Run `go run ./cmd/package` to produce six release ZIPs, the source archive and checksums in dist. The optional Go race test requires cgo.

- [docs/architecture.md](docs/architecture.md) explains how Openet works, its limits and the browser tests.
- [docs/modules.md](docs/modules.md) holds the module rules that the tests enforce.
- [AGENTS.md](AGENTS.md) and `docs/context/` hold the working rules for contributors and AI agents.
- [art/README.md](art/README.md) covers the office assets.

## Releases

Versions are never edited by hand. Every merge to `main` runs the release workflow, which reads the conventional commits since the last `v*` tag and picks the next version:

| Commits since the last release | Next version |
|---|---|
| `fix:` or `perf:` | patch, 1.4.2 to 1.4.3 |
| `feat:` | minor, 1.4.2 to 1.5.0 |
| `!` after the type, or a `BREAKING CHANGE:` footer | major, 1.4.2 to 2.0.0 (minor while below 1.0.0) |
| only `chore:`, `docs:`, `refactor:`, `test:`, `build:`, `ci:`, `style:` | no release |

The workflow then tags the commit, builds the ZIPs with that version and publishes a GitHub release. To see what the next release would be, run `go run ./cmd/package -next -initial 0.6.1` in a clone with full history.

## License

Code is released under the [MIT License](LICENSE). The Geist font in web/ keeps its own license, in [web/Geist-LICENSE.txt](web/Geist-LICENSE.txt).
