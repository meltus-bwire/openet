"use strict";
const Projects = (() => {
  const lookup = (id) => state.workspace.find((project) => project.id === id);
  const targets = () => state.workspace.filter((project) => project.id !== state.selected && project.lead);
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
  function card(project) {
    const selected = project.id === state.selected;
    return (
      '<article class="project-card panel ' +
      (selected ? selectedCurrent : "") +
      '"><div class="line">' +
      icon(nameFolder) +
      '<h2 class="ellipsis">' +
      esc(project.name) +
      "</h2>" +
      (selected ? '<span class="status Working">Open</span>' : "") +
      '</div><div class="minor">' +
      esc(project.lead || "No lead yet") +
      (project.lead ? " · Lead" : "") +
      " · " +
      project.team +
      ' agents</div><div class="metrics">' +
      [
        [textRunningValue, project.running],
        [textPlans, project.plans],
        ["In review", project.review],
      ]
        .map(([label, count]) => "<span><b>" + count + "</b>" + label + "</span>")
        .join("") +
      '</div><div class="wrap">' +
      action(keySelectRepo, selected ? "View office" : "Open project", selected ? "" : cssPrimary, project.id) +
      (selected ? action(keyContext, "Context files") + action(keyStack, "Project stack") : "") +
      "</div></article>"
    );
  }
  function route(handoff) {
    const source = lookup(handoff.source),
      dest = lookup(handoff.target),
      here = handoff.target === state.selected;
    const hop = (name, role) =>
      "<div><strong>" + esc(name) + "</strong><small>" + esc(role) + "</small></div>";
    return (
      '<article class="panel relay"><div class="wrap route">' +
      hop(handoff.sender, handoff.task || roleEngineer) +
      icon(nameArrow) +
      hop(source?.lead || nameLead, source?.name || roleSource) +
      icon(nameArrow) +
      hop(dest?.lead || nameLead, dest?.name || roleOffline) +
      '<span class="status ' +
      (handoff.status === statusError ? statusFailed : handoff.status === statusProposed ? statusReview : textWorking) +
      '">' +
      esc(stages[handoff.status] || handoff.status) +
      "</span></div>" +
      "<p>" +
      esc(handoff.brief || handoff.body || "Waiting for the source lead to send a brief.") +
      "</p>" +
      (handoff.reply ? '<p class="minor">' + esc(handoff.reply) + "</p>" : "") +
      (handoff.updates || []).map((update) => '<p class="reply-note">' + esc(update) + "</p>").join("") +
      '<div class="wrap">' +
      (here && handoff.brief ? action(keyRouteReply, "Send update", cssTiny, handoff.id) : "") +
      handoff.work
        .map((item) =>
          here
            ? '<button class="tiny" data-task="' + esc(item.split(" ")[0]) + '">' + esc(item) + "</button>"
            : '<span class="minor">' + esc(item) + "</span>",
        )
        .join("") +
      (here && handoff.status === statusProposed ? action(keyProposal, "Review plan", cssPrimary, handoff.message) : "") +
      (!here && dest
        ? action(
            keyVisitRoute,
            "Open " + esc(dest.name) + " " + icon(nameArrow),
            handoff.status === statusProposed ? cssPrimary : "",
            handoff.target,
          )
        : "") +
      (here && source ? action(keyVisitRoute, "Open " + esc(source.name), "", handoff.source) : "") +
      (handoff.status === statusError && !here ? action(keyResend, txtRetry, "", handoff.id) : "") +
      "</div></article>"
    );
  }
  function page() {
    const next = JSON.stringify([state.workspace, state.selected, state.handoffs, state.contextFiles]);
    if (next === stamp && queryElement("#project-cards")) return;
    stamp = next;
    const list = state.handoffs.slice().sort((left, right) => right.time - left.time);
    queryElement("#alternate").innerHTML =
      '<div class="toolbar"><h1>Projects</h1><div class="wrap">' +
      action(keyAddRepo, "Connect project") +
      (state.officeRules?.cto && state.workspace.some((project) => project.lead) ? action(keyBrief, "Brief the CTO") : "") +
      (targets().length && lead() ? action(keyPhase, "Coordinate phase") : "") +
      (targets().length && lead() ? action(keyHandoff, icon(nameTurn) + "New handoff", cssPrimary) : "") +
      "</div></div>" +
      '<div id="project-cards">' +
      state.workspace.map(card).join("") +
      "</div>" +
      '<div class="line context-summary">' +
      icon(nameFolder) +
      '<span id="context-summary" class="minor">Reading project context…</span></div>' +
      '<div class="toolbar"><h2>Project handoffs</h2><span class="minor">' +
      state.jobs +
      " shared job slots</span></div>" +
      '<div id="routes">' +
      (list.length
        ? list.map(route).join("")
        : '<section class="panel welcome">' +
          icon(nameTurn) +
          "<h3>Coordinate work through your leads</h3><p>" +
          (targets().length && lead()
            ? "Send a dependency to another project. Its lead will plan the work for your approval."
            : "Open two repositories and create a lead in each to route requests between teams.") +
          "</p>" +
          (targets().length && lead() ? action(keyHandoff, "New handoff", cssPrimary) : "") +
          "</section>") +
      "</div>";
    const summary = queryElement("#context-summary");
    const project = state.repo;
    api(pathContext)
      .then((data) => {
        summary.textContent =
          project + " · " + (data.names.length ? data.names.join(" · ") : "No context files found");
      })
      .catch((error) => (summary.textContent = error.message));
  }
  function context() {
    form(
      "Project context",
      nameContextForm,
      "<h3>" +
        esc(state.repo) +
        '</h3><label>Markdown paths, one per line<textarea name="paths" placeholder="AGENTS.md&#10;docs/contracts.md">' +
        esc((state.contextFiles || []).join("\n")) +
        '</textarea></label><p class="muted">The lead and team read these files from this project before each run. Leave blank to discover AGENTS.md, CLAUDE.md, docs/project.md, docs/plan.md, docs/architecture.md, .openet/context.md, CONTEXT.md and README.md. Up to eight files, first 8 KiB of each. Keep credentials out of context.</p>' +
        (state.demo ? '<p class="minor">Demo paths are illustrative. No files are read.</p>' : ""),
      "Save context",
    );
    const formElement = queryElement("#context-form");
    formElement.onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      const paths = formElement.elements.paths.value
        .split("\n")
        .map((line) => line.trim())
        .filter(Boolean);
      if (await mutate({ action: actionContext, contextFiles: paths })) toast("Project context updated.");
    };
  }
  function handoff(id) {
    if (!targets().length || !lead()) {
      navigate(whichProjects);
      return;
    }
    const sender = agent(id) || state.agents.find((agent) => !agent.lead) || lead();
    form(
      "New handoff",
      nameHandoffForm,
      '<label>Requesting engineer<select name="agent">' +
        options(sender.id) +
        "</select></label><label>Through " +
        esc(lead().name) +
        " · " +
        esc(state.repo) +
        ' lead<select name="destination">' +
        targets()
          .map((target) => '<option value="' + target.id + '">To ' + esc(target.lead) + " · " + esc(target.name) + "</option>")
          .join("") +
        '</select></label><label>What does this team need?<textarea required maxlength="3000" autofocus name="body" placeholder="We need GET /session to return the user ID and expiration time. Please confirm the response schema."></textarea></label><p class="muted">Both leads will plan in their own project. Share only the contract or dependency. Destination automation settings control when work starts. ' +
        (state.demo ? "Simulated handoff." : "This starts read-only provider calls.") +
        "</p>",
      "Send through leads",
    );
    const formElement = queryElement("#handoff-form");
    formElement.onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      if (
        await mutate({
          action: actionHandoff,
          agent: Number(formElement.elements.agent.value),
          destination: formElement.elements.destination.value,
          body: formElement.elements.body.value,
        })
      )
        navigate(whichProjects);
    };
  }
  async function select(id, stay = false) {
    if (busy) return;
    closeDialog();
    Review.leave();
    projectID = id;
    sessionStorage[manual ? sessionStorageManualProject : sessionStorageProject] = id;
    drawKey = msgKey = agentFilter = taskFilter = "";
    target = null;
    Office.reset();
    await update(true);
    navigate(stay ? whichProjects : whichOffice);
    window.scrollTo(0, 0);
  }
  function connect() {
    form(
      "Connect project",
      nameMountForm,
      "<label>" +
        (state.demo ? "Demo project name" : "Absolute path to a local Git repository") +
        '<input name="path" required autofocus placeholder="' +
        (state.demo ? demoOrbitMobile : "/path/to/service") +
        '"></label>' +
        '<p class="muted">' +
        (state.demo
          ? "Adds a separate, temporary team in this demo. No files will be read."
          : "Only connect repositories you trust. Each team has its own agents, provider context and Git worktrees. The CLI will reopen saved project data.") +
        "</p>" +
        '<p class="muted">To launch several projects together next time, repeat the repo flag.</p><pre>openet --repo ./frontend --repo ./backend --jobs 2</pre>',
      "Connect project",
    );
    const formElement = queryElement("#mount-form");
    formElement.onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      const result = await mutate({ action: actionMount, body: formElement.elements.path.value });
      if (result) await select(result.id);
    };
  }
  function reply(id) {
    form(
      "Reply through leads",
      nameRouteUpdate,
      '<label>Update for the requesting engineer<textarea required autofocus maxlength="1600" name="body" placeholder="The session response now includes expiresAt as an ISO 8601 timestamp."></textarea></label><p class="muted">Share an interface update or question. This note appears in both projects and in the requesting engineer’s next assignment.</p>',
      "Send update",
    );
    const formElement = queryElement("#route-update");
    formElement.onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      await mutate({ action: actionRouteUpdate, id, body: formElement.elements.body.value });
    };
  }
  return { page, select, connect, context, handoff, targets, reply };
})();
