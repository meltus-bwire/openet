"use strict";
const Projects = (() => {
  const lookup = (id) => state.workspace.find((p) => p.id === id);
  const targets = () => state.workspace.filter((p) => p.id !== state.selected && p.lead);
  const stages = {
    lead: "Waiting for lead",
    relaying: "Preparing brief",
    sent: "Sent to lead",
    planning: "Planning",
    proposed: "Plan ready",
    answered: "Answered",
    error: "Needs attention",
    assigned: "Assigned",
    done: "Done",
    dismissed: "Dismissed",
    offline: "Project offline",
  };
  let stamp = "";
  function card(p) {
    const selected = p.id === state.selected;
    return (
      '<article class="project-card panel ' +
      (selected ? "current" : "") +
      '"><div class="line">' +
      icon("folder") +
      '<h2 class="ellipsis">' +
      esc(p.name) +
      "</h2>" +
      (selected ? '<span class="status Working">Open</span>' : "") +
      '</div><div class="minor">' +
      esc(p.lead || "No lead yet") +
      (p.lead ? " · Lead" : "") +
      " · " +
      p.team +
      ' agents</div><div class="metrics">' +
      [
        ["Running", p.running],
        ["Plans", p.plans],
        ["In review", p.review],
      ]
        .map(([label, n]) => "<span><b>" + n + "</b>" + label + "</span>")
        .join("") +
      '</div><div class="wrap">' +
      action("select-repo", selected ? "View office" : "Open project", selected ? "" : "primary", p.id) +
      (selected ? action("context", "Context files") + action("stack", "Project stack") : "") +
      "</div></article>"
    );
  }
  function route(h) {
    const source = lookup(h.source),
      dest = lookup(h.target),
      here = h.target === state.selected;
    const hop = (name, role) =>
      "<div><strong>" + esc(name) + "</strong><small>" + esc(role) + "</small></div>";
    return (
      '<article class="panel relay"><div class="wrap route">' +
      hop(h.sender, h.task || "Engineer") +
      icon("arrow") +
      hop(source?.lead || "Lead", source?.name || "Source") +
      icon("arrow") +
      hop(dest?.lead || "Lead", dest?.name || "Offline") +
      '<span class="status ' +
      (h.status === "error" ? "failed" : h.status === "proposed" ? "Review" : "Working") +
      '">' +
      esc(stages[h.status] || h.status) +
      "</span></div>" +
      "<p>" +
      esc(h.brief || h.body || "Waiting for the source lead to send a brief.") +
      "</p>" +
      (h.reply ? '<p class="minor">' + esc(h.reply) + "</p>" : "") +
      (h.updates || []).map((u) => '<p class="reply-note">' + esc(u) + "</p>").join("") +
      '<div class="wrap">' +
      (here && h.brief ? action("route-reply", "Send update", "tiny", h.id) : "") +
      h.work
        .map((item) =>
          here
            ? '<button class="tiny" data-task="' + esc(item.split(" ")[0]) + '">' + esc(item) + "</button>"
            : '<span class="minor">' + esc(item) + "</span>",
        )
        .join("") +
      (here && h.status === "proposed" ? action("proposal", "Review plan", "primary", h.message) : "") +
      (!here && dest
        ? action(
            "visit-route",
            "Open " + esc(dest.name) + " " + icon("arrow"),
            h.status === "proposed" ? "primary" : "",
            h.target,
          )
        : "") +
      (here && source ? action("visit-route", "Open " + esc(source.name), "", h.source) : "") +
      (h.status === "error" && !here ? action("resend", "Retry", "", h.id) : "") +
      "</div></article>"
    );
  }
  function page() {
    const next = JSON.stringify([state.workspace, state.selected, state.handoffs, state.contextFiles]);
    if (next === stamp && $("#project-cards")) return;
    stamp = next;
    const list = state.handoffs.slice().sort((a, b) => b.time - a.time);
    $("#alternate").innerHTML =
      '<div class="toolbar"><h1>Projects</h1><div class="wrap">' +
      action("add-repo", "Connect project") +
      (targets().length && lead() ? action("phase", "Coordinate phase") : "") +
      (targets().length && lead() ? action("handoff", icon("turn") + "New handoff", "primary") : "") +
      "</div></div>" +
      '<div id="project-cards">' +
      state.workspace.map(card).join("") +
      "</div>" +
      '<div class="line context-summary">' +
      icon("folder") +
      '<span id="context-summary" class="minor">Reading project context…</span></div>' +
      '<div class="toolbar"><h2>Project handoffs</h2><span class="minor">' +
      state.jobs +
      " shared job slots</span></div>" +
      '<div id="routes">' +
      (list.length
        ? list.map(route).join("")
        : '<section class="panel welcome">' +
          icon("turn") +
          "<h3>Coordinate work through your leads</h3><p>" +
          (targets().length && lead()
            ? "Send a dependency to another project. Its lead will plan the work for your approval."
            : "Open two repositories and create a lead in each to route requests between teams.") +
          "</p>" +
          (targets().length && lead() ? action("handoff", "New handoff", "primary") : "") +
          "</section>") +
      "</div>";
    const summary = $("#context-summary");
    const project = state.repo;
    api("context")
      .then((data) => {
        summary.textContent =
          project + " · " + (data.names.length ? data.names.join(" · ") : "No context files found");
      })
      .catch((e) => (summary.textContent = e.message));
  }
  function context() {
    form(
      "Project context",
      "context-form",
      "<h3>" +
        esc(state.repo) +
        '</h3><label>Markdown paths, one per line<textarea name="paths" placeholder="AGENTS.md&#10;docs/contracts.md">' +
        esc((state.contextFiles || []).join("\n")) +
        '</textarea></label><p class="muted">The lead and team read these files from this project before each run. Leave blank to discover AGENTS.md, CLAUDE.md, docs/project.md, docs/plan.md, docs/architecture.md, .bitcrew/context.md, CONTEXT.md and README.md. Up to eight files, first 8 KiB of each. Keep credentials out of context.</p>' +
        (state.demo ? '<p class="minor">Demo paths are illustrative. No files are read.</p>' : ""),
      "Save context",
    );
    const f = $("#context-form");
    f.onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      const paths = f.elements.paths.value
        .split("\n")
        .map((x) => x.trim())
        .filter(Boolean);
      if (await mutate({ action: "context", contextFiles: paths })) toast("Project context updated.");
    };
  }
  function handoff(id) {
    if (!targets().length || !lead()) {
      navigate("projects");
      return;
    }
    const a = agent(id) || state.agents.find((a) => !a.lead) || lead();
    form(
      "New handoff",
      "handoff-form",
      '<label>Requesting engineer<select name="agent">' +
        options(a.id) +
        "</select></label><label>Through " +
        esc(lead().name) +
        " · " +
        esc(state.repo) +
        ' lead<select name="destination">' +
        targets()
          .map((p) => '<option value="' + p.id + '">To ' + esc(p.lead) + " · " + esc(p.name) + "</option>")
          .join("") +
        '</select></label><label>What does this team need?<textarea required maxlength="3000" autofocus name="body" placeholder="We need GET /session to return the user ID and expiration time. Please confirm the response schema."></textarea></label><p class="muted">Both leads will plan in their own project. Share only the contract or dependency. Destination automation settings control when work starts. ' +
        (state.demo ? "Simulated handoff." : "This starts read-only provider calls.") +
        "</p>",
      "Send through leads",
    );
    const f = $("#handoff-form");
    f.onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      if (
        await mutate({
          action: "handoff",
          agent: Number(f.elements.agent.value),
          destination: f.elements.destination.value,
          body: f.elements.body.value,
        })
      )
        navigate("projects");
    };
  }
  async function select(id, stay = false) {
    if (busy) return;
    closeDialog();
    Review.leave();
    projectID = id;
    sessionStorage[manual ? "manualProject" : "project"] = id;
    drawKey = msgKey = agentFilter = taskFilter = "";
    target = null;
    Office.reset();
    await update(true);
    navigate(stay ? "projects" : "office");
    window.scrollTo(0, 0);
  }
  function connect() {
    form(
      "Connect project",
      "mount-form",
      "<label>" +
        (state.demo ? "Demo project name" : "Absolute path to a local Git repository") +
        '<input name="path" required autofocus placeholder="' +
        (state.demo ? "orbit-mobile" : "/path/to/service") +
        '"></label>' +
        '<p class="muted">' +
        (state.demo
          ? "Adds a separate, temporary team in this demo. No files will be read."
          : "Only connect repositories you trust. Each team has its own agents, provider context and Git worktrees. The CLI will reopen saved project data.") +
        "</p>" +
        '<p class="muted">To launch several projects together next time, repeat the repo flag.</p><pre>bitcrew --repo ./frontend --repo ./backend --jobs 2</pre>',
      "Connect project",
    );
    const f = $("#mount-form");
    f.onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      const result = await mutate({ action: "mount", body: f.elements.path.value });
      if (result) await select(result.id);
    };
  }
  function reply(id) {
    form(
      "Reply through leads",
      "route-update",
      '<label>Update for the requesting engineer<textarea required autofocus maxlength="1600" name="body" placeholder="The session response now includes expiresAt as an ISO 8601 timestamp."></textarea></label><p class="muted">Share an interface update or question. This note appears in both projects and in the requesting engineer’s next assignment.</p>',
      "Send update",
    );
    const f = $("#route-update");
    f.onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      await mutate({ action: "route-update", id, body: f.elements.body.value });
    };
  }
  return { page, select, connect, context, handoff, targets, reply };
})();
