"use strict";
const paths = {
  coffee: "M3 9h14v6a5 5 0 0 1-5 5H8a5 5 0 0 1-5-5ZM17 10h2a3 3 0 0 1 0 6h-2M6 3v2m4-2v2m4-2v2",
  folder: "M3 6a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z M3 10h18",
  down: "m6 9 6 6 6-6",
  right: "m9 6 6 6-6 6",
  office: "M4 21V5a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v16M2 21h20M8 7h1m6 0h1m-8 4h1m6 0h1m-6 10v-6h4v6",
  board: "M3 5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2ZM8 8v6m4-6v9m4-9v3",
  activity: "M2 12h5L10 3l4 18 3-9h5",
  settings:
    "M9 5 10 2h4l1 3 2 1 3-.2 2 3.6-2.2 2.1v1.2L22 15l-2 3.5-3-.5-2 1-1 3h-4l-1-3-2-1-3 .5L2 15l2.2-2.3v-1.2L2 9.4l2-3.6 3 .2Z M15.5 12a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0",
  plus: "M5 12h14M12 5v14",
  minus: "M5 12h14",
  up: "M12 20V4m-7 7 7-7 7 7",
  arrow: "M4 12h16m-7-7 7 7-7 7",
  mute: "M3 9h4l5-5v16l-5-5H3Zm13 0 6 6m-6 0 6-6",
  volume: "M3 9h4l5-5v16l-5-5H3Zm13 0q3 3 0 6m3-9q6 6 0 12",
  expand: "M4 9V4h5m6 0h5v5M4 15v5h5m6 0h5v-5",
  shrink: "M9 4v5H4m11-5v5h5M9 20v-5H4m11 5v-5h5",
  team: "M16 21v-2a5 5 0 0 0-5-5H7a5 5 0 0 0-5 5v2M13 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0m4-3.8a4 4 0 0 1 0 7.6m1 3.6c3 .6 4 2.5 4 5V21",
  chat: "M21 15a3 3 0 0 1-3 3H9l-6 4V6a3 3 0 0 1 3-3h12a3 3 0 0 1 3 3ZM7.5 9h9M7.5 13h6",
  tasks: "M3 6l1.5 1.5L7 4m3 2h11M3 12l1.5 1.5L7 10m3 2h11M3 18l1.5 1.5L7 16m3 2h11",
  pause: "M6 4h4v16H6Zm8 0h4v16h-4Z",
  play: "M6 4v16l14-8Z",
  close: "M5 5l14 14M5 19 19 5",
  crown: "m3 6 5 4 4-7 4 7 5-4-2 11H5ZM6 20h12",
  turn: "M5 4v9a3 3 0 0 0 3 3h12m-5-5 5 5-5 5",
  terminal: "m4 5 7 7-7 7m9 0h7",
  blocked: "M9 6v12m6-12v12M12 2a10 10 0 1 0 0 20 10 10 0 1 0 0-20",
  continued: "M4 12h16m-6-6 6 6-6 6",
  queued: "M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0",
  running: "M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0 M12 6a6 6 0 0 1 0 12Z",
  review: "M2 12q10-16 20 0-10 16-20 0ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0",
  done: "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M8 12l3 3 5-6",
  failed: "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5m0 4v.1",
  canceled: "M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M6 18 18 6",
  branch: "M6 3v12m3 3a3 3 0 1 1-6 0 3 3 0 1 1 6 0M21 6a3 3 0 1 1-6 0 3 3 0 1 1 6 0m-3 3q0 9-9 9",
  download: "M12 3v12m-5-5 5 5 5-5M3 16v4h18v-4",
};
const queryElement = (selector) => document.querySelector(selector);
const icon = (name) =>
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="' +
  paths[name] +
  '"/></svg>';
document.querySelectorAll("i[data-icon]").forEach((el) => (el.innerHTML = icon(el.dataset.icon)));
const esc = (value) =>
  String(value ?? "").replace(
    /[&<>"']/g,
    (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[character],
  );
const time = (timestamp) =>
  '<time title="' +
  esc(new Date(timestamp).toLocaleString()) +
  '">' +
  new Date(timestamp).toLocaleTimeString([], { hour: hour2Digit, minute: minute2Digit }) +
  "</time>";
const token =
  location.hash.slice(1) ||
  sessionStorage.openet ||
  Array.from(crypto.getRandomValues(new Uint8Array(appUint8ArrayArgument1)), (byte) => byte.toString(appToStringRadix).padStart(appPadStartLength, fill0)).join("");
sessionStorage.openet = token;
if (location.hash) history.replaceState(null, "", location.pathname);
let state,
  view = viewOffice,
  target,
  agentFilter = "",
  taskFilter = "",
  inspected = null,
  dialogAgent = null,
  busy = false,
  seq = 0,
  noticeTimer;
const statuses = {
  queued: "Queued",
  blocked: "Blocked",
  continued: "Continued",
  running: "In progress",
  review: "In review",
  done: "Done",
  failed: "Failed",
  canceled: "Canceled",
};
const providers = {};
const dialog = queryElement("#detail");
const agent = (id) => Roster.lookup(id) || (Number(id) === officeCtoId ? state.officeRules?.cto : undefined);
const who = (id) => agent(id)?.name || state.former?.[id] || textYou;
const lead = () => state.agents.find((agent) => agent.lead);
const avatar = (agent, size = "") =>
  agent ? Office.portrait(agent, size) : '<span class="avatar user ' + size + '">' + icon(nameTeam) + "</span>";
let manual = sessionStorage.team === teamCustom,
  projectID = sessionStorage[manual ? sessionStorageManualProject : sessionStorageProject] || "",
  watcher,
  refreshTimer;
const indicator = (task) =>
  '<span class="indicator ' +
  task.state +
  '" title="' +
  statuses[task.state] +
  '" aria-label="' +
  statuses[task.state] +
  '">' +
  icon(task.state) +
  "</span>";
const badge = (agent) => '<span class="status ' + agent.status + '"><i class="dot"></i>' + agent.status + "</span>";
const person = (agent) =>
  '<div class="person">' +
  avatar(agent) +
  '<div><div class="name"><span class="ellipsis">' +
  esc(agent.name) +
  "</span>" +
  (agent.lead ? '<span title="Team lead">' + icon(nameCrown) + "</span>" : "") +
  '</div><div class="role">' +
  esc(agent.role) +
  "</div></div>" +
  badge(agent) +
  "</div>";
const taskLine = (task) =>
  '<button class="task-line" data-task="' +
  task.id +
  '">' +
  indicator(task) +
  '<span class="ellipsis">' +
  esc(task.title) +
  "</span>" +
  avatar(agent(task.agent), sizeXs) +
  "</button>";
const empty = (text) => '<div class="empty">' + text + "</div>";
const action = (key, txt, css = "", id = "") =>
  '<button type="button" class="' + css + '" data-do="' + key + '" data-id="' + id + '">' + txt + "</button>";
function toast(msg) {
  if (dialog.open) {
    let box = queryElement("#error");
    box.textContent = msg;
    box.hidden = false;
    box.scrollIntoView({ block: blockNearest });
    return;
  }
  clearTimeout(noticeTimer);
  queryElement("#toast").textContent = msg;
  queryElement("#toast").hidden = false;
  noticeTimer = setTimeout(() => (queryElement("#toast").hidden = true), toastSetTimeoutDelay);
}
const requestHeaders = () => ({
  "X-Openet": token,
  "X-Project": projectID,
  "X-Team": manual ? xTeamCustom : xTeamSample,
  "Content-Type": contentTypeApplicationJson,
});
async function api(path, body, signal) {
  const response = await fetch("/api/" + path, {
    method: body ? methodPOST : methodGET,
    signal,
    headers: requestHeaders(),
    body: body && JSON.stringify(body),
  });
  if (response.status === apiStatus) return null;
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || "Request failed");
  return data;
}
async function update(always = false) {
  const id = ++seq;
  clearTimeout(refreshTimer);
  watcher?.abort();
  watcher = new AbortController();
  let retry = 0;
  try {
    const data = await api(
      "state?v=" +
        (always ? "" : state?.version || "") +
        (always ? "" : "&wait=1") +
        "&brand=" +
        (state?.brandID || "") +
        "&roster=" +
        (state?.rosterID || ""),
      null,
      watcher.signal,
    );
    if (id !== seq) return;
    queryElement("#live").innerHTML = '<i class="dot Working"></i>Live';
    if (!data) return;
    if (state && data.brandID === state.brandID) data.brand = state.brand;
    Roster.receive(data, state);
    state = data;
    for (const definition of state.catalog || []) providers[definition.id] = definition.label;
    Object.assign(providers, Stack.extras(argument1Provider));
    projectID = data.selected;
    Branding.apply();
    render();
    Team.receive();
    await Monitors.refresh();
    if (inspected && dialog.open) await inspect(inspected, true);
    if (dialogAgent && dialog.open && agent(dialogAgent)) showAgent(dialogAgent, true);
  } catch (error) {
    if (error.name === nameAbortError) return;
    if (!state && projectID) {
      projectID = "";
      retry = updateRetry;
      return;
    }
    queryElement("#live").innerHTML = '<i class="dot failed"></i>Offline';
    if (!state || always) toast(error.message);
    retry = updateRetryValue;
  } finally {
    if (id === seq && !document.hidden) refreshTimer = setTimeout(() => update(), retry || updateSetTimeoutDelay);
  }
}
async function mutate(data, close = true) {
  if (busy) return;
  busy = true;
  try {
    const out = await api(pathAction, data);
    if (close) closeDialog();
    await update(true);
    return out;
  } catch (error) {
    toast(error.message);
  } finally {
    busy = false;
  }
}
function options(id, any = false) {
  return (
    (any ? '<option value="">All agents</option>' : "") +
    state.agents
      .map(
        (agent) =>
          '<option value="' +
          agent.id +
          '" ' +
          (agent.id === Number(id) ? idSelected : "") +
          ">" +
          esc(agent.name) +
          " · " +
          esc(agent.role) +
          "</option>",
      )
      .join("")
  );
}
function specStatus(spec) {
  if (!spec) return "";
  if (spec.note) return '<div class="note bad">Spec publishing failed · ' + esc(spec.note) + "</div>";
  if (!/^https:\/\/github\.com\//.test(spec.url || "")) return "";
  return (
    '<div class="proposal"><a href="' +
    esc(spec.url) +
    '" target="_blank" rel="noopener noreferrer">Technical spec · ' +
    esc(spec.title) +
    " " +
    icon(nameArrow) +
    "</a></div>"
  );
}
function chatText(message) {
  const author = agent(message.agent);
  let plan = "";
  if (message.plan?.length) {
    plan = message.decision
      ? '<div class="proposal muted">' +
        (message.decision === decisionAccept ? "Tasks queued" : "Plan dismissed") +
        "</div>" +
        specStatus(message.spec)
      : action(
          keyProposal,
          "Review plan · " + message.plan.length + " task" + (message.plan.length === 1 ? "" : textS) + " " + icon(nameArrow),
          "plain link",
          message.id,
        );
  } else if (message.pending) plan = action(keyStopChat, txtStop, "plain link", message.id);
  return (
    '<div class="message">' +
    avatar(author, sizeSm) +
    '<div class="message-main"><div class="line"><b style="--tone:' +
    (author ? Office.colors[author.avatar] : "#f4f4f7") +
    '">' +
    esc(who(message.agent)) +
    "</b>" +
    (message.to ? '<span class="muted">to ' + esc(who(message.to)) + "</span>" : "") +
    (message.model ? '<small class="model-label">' + esc(message.model) + "</small>" : "") +
    time(message.time) +
    "</div>" +
    Markdown.render(message.body) +
    plan +
    (message.task
      ? '<button class="plain link" data-task="' + message.task + '">' + message.task + " " + icon(nameArrow) + "</button>"
      : "") +
    "</div></div>"
  );
}
let msgKey = "",
  drawKey = "";
function render() {
  const { agents, tasks, messages, repo, paused } = state;
  queryElement("#switch-team").hidden = !state.demo;
  queryElement("#open-terminal").hidden = state.demo;
  queryElement("#switch-team").textContent = manual ? "Example team" : "My team";
  queryElement("#download").hidden = !state.downloads;
  queryElement("#composer").hidden = !agents.length;
  queryElement(".new").innerHTML = icon(namePlus) + (agents.length ? "New task" : "Create agent");
  queryElement(".new").dataset.do = agents.length ? doNew : doAdd;
  queryElement("#pause").hidden = !agents.length;
  const open = tasks.filter((task) => ![stateDone, stateCanceled, stateContinued].includes(task.state));
  queryElement("#repo").textContent = repo;
  queryElement("#mode").innerHTML = '<i class="dot"></i>' + (state.demo ? "Demo mode" : "Local mode");
  queryElement("#nagents").textContent = agents.length;
  queryElement("#ntasks").textContent = open.length;
  queryElement("#pause").innerHTML = icon(paused ? namePlay : namePause) + (paused ? "Resume queue" : "Pause queue");
  queryElement("#pause").title = paused ? "Start queued tasks" : "Let running tasks finish and hold new ones";
  Review.indicators();
  const remotePlans = state.workspace.reduce((total, project) => total + (project.id === state.selected ? 0 : project.plans), 0);
  queryElement("#pcount").hidden = !remotePlans;
  queryElement("#pcount").textContent = remotePlans;
  const key = JSON.stringify([state.rosterID, state.activity, tasks, state.brandID]);
  if (drawKey !== key) {
    drawKey = key;
    Office.refresh(agents);
    Roster.render();
  }
  if (!agents.length) {
    queryElement("#agents").innerHTML =
      '<div class="welcome">' +
      icon(nameTeam) +
      "<h3>Build your team</h3><p>Create your first coding agent. They’ll lead the team until you choose another lead.</p>" +
      action(keyAdd, icon(namePlus) + "Create agent", cssPrimary) +
      "</div>";
    queryElement("#messages").innerHTML = empty("Create a lead agent to start planning here.");
    queryElement("#queue").innerHTML = empty("Assigned work will appear here.");
    msgKey = "";
    target = null;
    if (view !== viewOffice) renderPage();
    return;
  }
  queryElement("#queue").innerHTML = open.length
    ? open.slice(-renderSliceStart).map(taskLine).join("")
    : empty("No open tasks.<br>" + action(keyNew, "Create a task", "plain link"));
  if (!agent(target)) target = lead().id;
  queryElement("#recipient").innerHTML = '<span class="ellipsis">@' + esc(who(target)) + "</span>" + icon(nameDown);
  const nextKey = JSON.stringify([messages, state.rosterID]);
  if (nextKey !== msgKey) {
    const box = queryElement("#messages"),
      auto = !msgKey || box.scrollHeight - box.clientHeight - box.scrollTop < renderLimit || messages.at(-1)?.pending;
    box.innerHTML = messages.length
      ? messages.map(chatText).join("")
      : empty(
          "Tell " +
            esc(lead().name) +
            " what you want to build. Review the proposed tasks here before starting them.",
        );
    if (auto) box.scrollTop = box.scrollHeight;
    msgKey = nextKey;
  }
  if (view !== viewOffice) renderPage();
}
function renderPage() {
  if (view === viewProjects) {
    renderPage.last = "";
    Projects.page();
    return;
  }
  if (view === viewReview) {
    renderPage.last = "";
    Review.page();
    return;
  }
  const select =
    '<select aria-label="Filter by agent" id="agent-filter">' + options(agentFilter, true) + "</select>";
  const filtered = (task) => !agentFilter || task.agent === Number(agentFilter);
  let content = "";
  if (view === viewTasks) {
    const list = state.tasks.filter(filtered).filter((task) => !taskFilter || task.state === taskFilter);
    content =
      '<div class="toolbar"><div class="line"><h1>Task board</h1>' +
      (state.paused ? '<span class="status Review">Queue paused</span>' : "") +
      '</div><div class="row">' +
      select +
      '<select id="task-filter" aria-label="Filter by status"><option value="">All statuses</option>' +
      Object.entries(statuses)
        .map(
          ([value, label]) =>
            '<option value="' + value + '" ' + (taskFilter === value ? taskFilterSelected : "") + ">" + label + "</option>",
        )
        .join("") +
      '</select></div></div><div id="board">';
    for (let group of [
      [textQueued],
      [textRunning],
      [textBlocked],
      [textReview],
      [textDone],
      [textFailed],
      [textCanceled],
      [textContinued],
    ]) {
      const tasks = list.filter((task) => group.includes(task.state)).reverse();
      if (!tasks.length && ([groupFailed, groupCanceled, groupBlocked, groupContinued].includes(group[0]) || taskFilter))
        continue;
      content +=
        '<div class="column"><h2>' +
        indicator({ state: group[0] }) +
        statuses[group[0]] +
        '<span class="count">' +
        tasks.length +
        "</span></h2>";
      for (let task of tasks)
        content +=
          '<button class="card" data-task="' +
          task.id +
          '"><span class="minor">' +
          task.id +
          "</span><div>" +
          esc(task.title) +
          '</div><div class="line">' +
          avatar(agent(task.agent), sizeXs) +
          '<span class="minor ellipsis">' +
          esc(who(task.agent)) +
          "</span></div></button>";
      content += (tasks.length ? "" : empty("No tasks")) + "</div>";
    }
    content += (list.length ? "" : empty("No matching tasks")) + "</div>";
  } else {
    const events = state.events.filter(filtered).reverse();
    content =
      '<div class="toolbar"><h1>Activity</h1>' +
      select +
      '</div><section class="panel history">' +
      (events
        .map(
          (event) =>
            '<div class="event">' +
            avatar(agent(event.agent), sizeSm) +
            "<div><b>" +
            esc(who(event.agent)) +
            '</b><p class="minor">' +
            esc(event.body) +
            "</p></div>" +
            time(event.time) +
            "</div>",
        )
        .join("") || empty("Your team’s activity will appear here.")) +
      "</section>";
  }
  const el = queryElement("#alternate");
  if (renderPage.last !== content) {
    el.innerHTML = content;
    renderPage.last = content;
  }
}
function navigate(which) {
  if (which !== view) Review.leave();
  view = which;
  queryElement("#office").hidden = which !== whichOffice;
  queryElement("#alternate").hidden = which === whichOffice;
  document
    .querySelectorAll("nav button")
    .forEach((btn) => btn.classList.toggle(classNameActive, btn.dataset.view === view));
  Branding.title();
  if (view === viewOffice) {
    queryElement("#messages").scrollTop = queryElement("#messages").scrollHeight;
    Office.refresh(state.agents);
  } else renderPage();
}
function show(title, html, wide = false, refresh = false) {
  if (queryElement("#speech-settings")) Speech.stop();
  const scroll = refresh ? dialog.scrollTop : 0;
  dialog.classList.toggle(classNameWide, wide);
  dialog.innerHTML =
    '<div class="title-line"><h2>' +
    title +
    "</h2>" +
    action(keyClose, icon(nameClose), "plain icon") +
    '</div><div class="content">' +
    html +
    '<div class="note bad" id="error" hidden></div></div>';
  dialog.querySelector('[data-do="close"]').ariaLabel = ariaLabelClose;
  if (!dialog.open) dialog.showModal();
  dialog.scrollTop = scroll;
  if (!refresh) dialog.querySelector("[autofocus]")?.focus();
}
function closeDialog() {
  Monitors.clear();
  inspected = null;
  dialogAgent = null;
  dialog.close();
}
dialog.addEventListener(eventClose, () => {
  if (queryElement("#speech-settings")) Speech.stop();
});
dialog.addEventListener(eventCancel, () => {
  Monitors.clear();
  inspected = null;
  dialogAgent = null;
});
dialog.onclick = (event) => {
  if (event.target !== dialog) return;
  const bounds = dialog.getBoundingClientRect();
  if (event.clientX < bounds.left || event.clientX > bounds.right || event.clientY < bounds.top || event.clientY > bounds.bottom) closeDialog();
};
function showAgent(id, refresh = false) {
  inspected = null;
  dialogAgent = Number(id);
  const member = agent(id),
    assigned = state.tasks.filter((task) => task.agent === member.id).reverse();
  show(
    "Agent details",
    person(member) +
      '<div class="line"><span class="muted">' +
      esc(providers[member.provider] || member.provider) +
      " · " +
      esc(member.model || "Default model") +
      " · " +
      (member.access === accessRead ? "Read only" : "Edit worktree") +
      " · " +
      esc(member.effort || valueDefault) +
      " effort · " +
      member.timeout +
      " min" +
      "</span></div>" +
      '<p class="muted">' +
      esc(Isolation.summary(member.sandbox)) +
      "</p>" +
      (member.sandbox?.reuse
        ? '<p class="minor">Dedicated edit machine · <code>openet-desk-' +
          esc(member.sandbox.machine?.slice(0, showAgentSliceEnd)) +
          "</code> · Created on first edit</p>"
        : "") +
      (member.instructions ? "<p>" + esc(member.instructions) + "</p>" : "") +
      '<div class="wrap">' +
      action(keyAssign, icon(namePlus) + "Assign task", cssPrimary, member.id) +
      action(keyMessage, txtMessage, "", member.id) +
      (Projects.targets().length ? action(keyHandoff, txtHandoff, "", member.id) : "") +
      action(keyEdit, "Edit agent", "", member.id) +
      Terminals.button(member.id) +
      '</div><div class="section"><h4>Tasks</h4>' +
      (assigned.map(taskLine).join("") || empty("No tasks assigned")) +
      "</div>",
    false,
    refresh,
  );
}
function form(title, name, html, label, extra = "") {
  inspected = dialogAgent = null;
  show(
    title,
    '<form id="' +
      name +
      '" class="content" style="padding:0">' +
      html +
      '<div class="foot">' +
      extra +
      action(keyClose, txtCancel) +
      '<button type="submit" class="primary">' +
      label +
      "</button></div></form>",
  );
}
const lookups = { woman: [3, 0, 5, 6], man: [4, 1, 7, 2] };
const tones = ["Light", "Medium light", "Medium brown", "Deep"];
function field(name, values, current) {
  return (
    '<select name="' +
    name +
    '">' +
    Object.entries(values)
      .map(
        ([key, text]) =>
          '<option value="' + key + '" ' + (key === current ? keySelected : "") + ">" + text + "</option>",
      )
      .join("") +
    "</select>"
  );
}
function editAgent(id, chosenDesk) {
  const old = agent(id);
  const pick =
    [0, 1, editAgentValue, editAgentValueValue, editAgentValue2, editAgentValue3, editAgentValue4, editAgentValue5].find((avatar) => !state.agents.some((agent) => agent.avatar === avatar)) ??
    state.agents.length % editAgentLengthCycle;
  const gender = lookups.woman.includes(pick) ? genderWoman : genderMan;
  const draft = old || {
    name: "",
    role: "",
    gender,
    tone: lookups[gender].indexOf(pick),
    avatar: pick,
    model: "",
    provider: ((state.catalog || []).find((definition) => state.demo || state.providers[definition.id]) || (state.catalog || [])[0] || {}).id,
    access: accessEdit,
    timeout: editAgentTimeout,
    effort: "",
  };
  const choice = providers;
  const desks = Roster.available(draft.id);
  const profile =
    '<div class="appearance"><div id="portrait">' +
    avatar(draft, sizeLg) +
    "</div><label>Gender" +
    field(nameGender, { woman: womanWoman, man: manMan }, draft.gender) +
    '</label><fieldset><legend>Skin tone</legend><div id="tones">' +
    tones
      .map(
        (name, index) =>
          '<label title="' +
          name +
          '"><input aria-label="' +
          name +
          '" type="radio" name="tone" value="' +
          index +
          '" ' +
          (draft.tone === index ? toneChecked : "") +
          '><span style="background:' +
          ["#f5ceae", "#ce946c", "#a16a49", "#613c32"][index] +
          '"></span></label>',
      )
      .join("") +
    '</div></fieldset></div><div class="wardrobe"><canvas width="212" height="212" id="outfit-view" aria-label="Outfit preview"></canvas><div><div class="row"><label>Desk' +
    field(nameDesk, desks, String(draft.desk || chosenDesk || Object.keys(desks)[0])) +
    '</label><label hidden id="desk-input">Desk number<input type="number" name="customDesk" min="1" max="9007199254740991" disabled></label><label>Outfit' +
    field(
      nameOutfit,
      { original: "Original outfit", hoodie: hoodieHoodie, branded: "Branded hoodie" },
      draft.outfit || currentOriginal,
    ) +
    '</label></div><div id="fabric-controls" class="line"><label class="check"><input name="follow" type="checkbox" ' +
    (!draft.fabric ? fabricChecked : "") +
    '>Company color</label><input aria-label="Hoodie color" type="color" name="fabric" value="' +
    (draft.fabric || Branding.color) +
    '"></div></div></div>';
  form(
    old ? "Edit agent" : "Create agent",
    nameAgentForm,
    '<input type="hidden" name="id" value="' +
      (draft.id || "") +
      '">' +
      profile +
      (Branding.theme.uniform
        ? '<p class="muted">The office hoodie is on. Your personal outfit is saved and returns when the uniform is off.</p>'
        : "") +
      '<div class="row"><label>Name<input name="name" maxlength="22" required autofocus placeholder="Sam" value="' +
      esc(draft.name) +
      '"></label><label>Role<input required name="role" maxlength="48" placeholder="Backend developer" value="' +
      esc(draft.role) +
      '"></label></div>' +
      '<div class="row"><label>Provider' +
      field(nameProvider, choice, draft.provider) +
      '</label><label>Model ID<input name="model" maxlength="100" placeholder="Provider default" value="' +
      esc(draft.model) +
      '"></label></div>' +
      '<div class="row"><label>Task permissions' +
      field(nameAccess, { edit: "Edit worktree", read: "Read only" }, draft.access) +
      "</label><label>Reasoning effort" +
      field(nameEffort, { "": "Provider default", low: lowLow, medium: mediumMedium, high: highHigh }, draft.effort) +
      '</label><label>Limit (min)<input type="number" required name="timeout" min="1" max="180" value="' +
      draft.timeout +
      '"></label></div>' +
      Isolation.fields(draft) +
      Terminals.option(draft) +
      '<label>Instructions<textarea name="instructions" maxlength="4000" placeholder="Describe this agent’s expertise, conventions and checks.">' +
      esc(draft.instructions) +
      "</textarea></label>" +
      (lead() && !draft.lead
        ? '<label class="check"><input type="checkbox" name="lead">Make team lead in place of ' +
          esc(lead().name) +
          "</label>"
        : '<p class="muted">Team lead · Proposes assignments for your approval.</p>') +
      (state.demo ? '<p class="muted">Temporary demo · Coding jobs are simulated.</p>' : ""),
    old ? "Save changes" : "Create agent",
    old && (!draft.lead || state.agents.length === 1) ? action(keyRemove, txtRemove, cssDanger, id) : "",
  );
  const formElement = queryElement("#agent-form");
  function dress() {
    const fields = formElement.elements;
    const custom = fields.desk.value === valueCustom;
    queryElement("#desk-input").hidden = fields.customDesk.disabled = !custom;
    fields.customDesk.required = custom;
    const follow = fields.follow.checked;
    queryElement("#fabric-controls").hidden = fields.outfit.value === valueOriginal;
    fields.fabric.disabled = follow;
    if (follow) fields.fabric.value = Branding.color;
    Office.preview(
      {
        id: 1,
        gender: fields.gender.value,
        avatar: lookups[fields.gender.value][fields.tone.value],
        outfit: fields.outfit.value,
        fabric: fields.fabric.value,
      },
      queryElement("#outfit-view"),
    );
    queryElement("#portrait").innerHTML = avatar(
      { avatar: lookups[formElement.elements.gender.value][formElement.elements.tone.value] },
      sizeLg,
    );
  }
  Isolation.bind(formElement, draft);
  formElement.onchange = dress;
  dress();
}
function newTask(id) {
  if (!state.agents.length) {
    editAgent();
    return;
  }
  const profile =
    agent(id) ||
    state.agents.find((agent) => agent.status === statusIdle && !agent.lead) ||
    state.agents.find((agent) => !agent.lead) ||
    lead();
  form(
    "New task",
    nameTaskForm,
    '<label>Task title<input name="title" maxlength="120" required autofocus placeholder="What needs to be done?"></label><label>Instructions<textarea name="details" maxlength="6000" placeholder="Describe the work, relevant files, and how to verify it."></textarea></label><label>Assign to<select name="agent">' +
      options(profile.id) +
      '</select></label><div class="note">' +
      (state.demo
        ? "Demo mode simulates a run. No files will change."
        : "Starts from the current commit using the assigned agent’s execution settings. Review the result before merging.") +
      (state.paused ? " The queue is paused." : "") +
      "</div>",
    state.paused ? "Queue task" : "Create task",
  );
}
async function inspect(id, refresh = false) {
  dialogAgent = null;
  inspected = id;
  const task = await api(idTasks + id);
  if (inspected !== id || (refresh && !dialog.open)) return;
  const logs = queryElement("#logs"),
    bottom = !logs || logs.scrollTop + logs.clientHeight >= logs.scrollHeight - inspectScrollHeightOffset;
  const logTop = logs?.scrollTop || 0;
  const diff = (task.diff || "")
    .split("\n")
    .map(
      (line) =>
        '<span class="' +
        (line.startsWith("+") ? startsWithPlus : line.startsWith("-") ? startsWithMinus : "") +
        '">' +
        esc(line) +
        "</span>",
    )
    .join("\n");
  const html =
    "<div><h3>" +
    esc(task.title) +
    '</h3><div class="wrap" style="margin-top:12px">' +
    avatar(agent(task.agent), sizeXs) +
    esc(who(task.agent)) +
    '<span class="status ' +
    task.state +
    '">' +
    indicator(task) +
    statuses[task.state] +
    "</span>" +
    time(task.time) +
    "</div></div>" +
    '<div class="minor">' +
    esc(Isolation.summary(task.sandbox)) +
    "</div>" +
    (task.technologies?.length
      ? '<div class="minor">Stack · ' + esc(task.technologies.join(" · ")) + "</div>"
      : "") +
    Stack.tools(task) +
    (task.state === stateBlocked
      ? '<section class="note"><h4>' +
        (task.waiting ? "Waiting on another team" : "Action needed") +
        "</h4><p>" +
        esc(task.need) +
        "</p>" +
        action(keyResumeTask, "Provide update and continue", cssPrimary, task.id) +
        "</section>"
      : "") +
    (task.details ? "<p>" + esc(task.details) + "</p>" : "") +
    (task.branch
      ? '<div class="muted">' +
        icon(nameBranch) +
        " <code>" +
        esc(task.branch) +
        "</code><br>" +
        esc(task.folder) +
        (task.commit ? "<br>Commit <code>" + esc(task.commit.slice(0, inspectSliceEnd)) + "</code>" : "") +
        "</div>"
      : "") +
    (task.log?.length ? '<div><h4>Run log</h4><pre id="logs">' + esc(task.log.join("\n")) + "</pre></div>" : "") +
    (task.result
      ? '<div class="' +
        (task.state === stateFailed ? "note bad" : "") +
        '"><h4>Result</h4>' +
        Markdown.render(task.result) +
        "</div>"
      : "") +
    (task.diff ? "<div><h4>Changes</h4><pre>" + diff + "</pre></div>" : "") +
    (task.state === stateReview ? action(keyReview, icon(nameReview) + "Open code review", "", task.id) : "") +
    (task.next ? "<p>Changes requested · " + esc(task.next) + "</p>" : "") +
    (task.state === stateReview
      ? '<p class="muted">' +
        (state.demo
          ? "Sample diff only."
          : task.access === accessRead
            ? "Read-only assignment. Review the findings above."
            : "Marking done records your review. To integrate this branch yourself, run <code>git merge --no-ff " +
              esc(task.branch) +
              "</code> from your target branch.") +
        "</p>"
      : "") +
    '<div class="foot">' +
    ([stateQueued, stateRunning, stateReview, stateBlocked].includes(task.state)
      ? action(keyCancel, task.state === stateReview ? txtDecline : "Cancel task", cssDanger, id)
      : "") +
    (task.state === stateReview ? action(keyDone, "Mark done", cssPrimary, id) : "") +
    ([stateFailed, stateCanceled].includes(task.state) && !task.next && agent(task.agent)
      ? action(keyRetry, "Retry as new task", cssPrimary, id)
      : "") +
    "</div>";
  show(task.id, html, true, refresh);
  if (queryElement("#logs")) queryElement("#logs").scrollTop = bottom ? queryElement("#logs").scrollHeight : logTop;
}
function proposal(id) {
  const message = state.messages.find((msg) => msg.id === id);
  const rows = message.plan
    .map(
      (task, index) =>
        '<div class="section"><h4>' +
        esc(task.title) +
        '</h4><p class="muted">' +
        esc(task.details) +
        '</p><label>Assign to<select class="assignment">' +
        options(task.agent) +
        "</select></label></div>",
    )
    .join("");
  show(
    "Review plan",
    Markdown.render(message.body) +
      (message.spec
        ? "<details><summary>Technical spec · " +
          esc(message.spec.title) +
          "</summary>" +
          Markdown.render(message.spec.body) +
          '</details><div class="note">Accepting the plan publishes this spec to GitHub as a draft pull request.</div>'
        : "") +
      rows +
      '<div class="note">' +
      (state.demo
        ? "Simulates each task with no repository changes."
        : "Each task starts from the current Git HEAD in its own worktree. Independent tasks can run in parallel.") +
      '</div><div class="foot">' +
      action(keyDismiss, txtDismiss, "", id) +
      action(
        keyAccept,
        (state.paused ? "Queue " : "Start ") + message.plan.length + " task" + (message.plan.length > 1 ? lengthS : ""),
        cssPrimary,
        id,
      ) +
      "</div>",
  );
}
function downloads() {
  const link = (name, label, cls = "") =>
    '<a class="btn ' + cls + '" href="/' + name + '" download>' + label + "</a>";
  show(
    "Download Openet " + esc(state.release),
    "<p>One native executable. No installation or language runtime required.</p>" +
      link(nameOpenetSourceZip, icon(nameDownload) + "Source, architecture & tests", clsPrimary) +
      [textWindows, textDarwin, textLinux]
        .map(
          (os, index) =>
            '<div class="line platform"><b>' +
            [textWindowsValue, textMacOS, textLinuxValue][index] +
            "</b>" +
            [textAmd64, textArm64]
              .map((cpu) =>
                link(
                  osOpenet + os + "-" + cpu + ".zip",
                  cpu === cpuAmd64 ? "Intel / AMD" : os === osDarwin ? "Apple silicon" : labelARM64,
                ),
              )
              .join("") +
            "</div>",
        )
        .join("") +
      '<div><h4>Unzip your build, then run it from a terminal</h4><pre>./openet --repo /path/to/repo</pre><p class="muted">Windows users can run <code>.&#92;openet.exe --repo .</code> in PowerShell. Local work needs Git and a signed-in provider. The builds are unsigned.</p></div>' +
      link(nameSHA256SUMSTxt, "SHA-256 checksums"),
  );
}
function projectInfo(settings = false) {
  show(
    settings ? titleSettings : titleProject,
    "<div><h3>" +
      esc(state.repo) +
      '</h3><p class="muted">' +
      esc(state.root) +
      " · " +
      icon(nameBranch) +
      " " +
      esc(state.branch) +
      " · v" +
      esc(state.release) +
      "</p></div>" +
      '<button class="brand-link" data-do="brand"><img alt="" src="' +
      esc(queryElement(".brand img").getAttribute(attributeSrc)) +
      '"><span>Company branding<small class="ellipsis">' +
      esc(Branding.name) +
      (state.projectBrand ? " · Project override" : " · Entire office") +
      "</small></span>" +
      icon(nameRight) +
      "</button>" +
      action(keyStack, icon(nameBoard) + "Project stack · " + state.stackSize) +
      action(keyAutomation, icon(nameTeam) + "Team automation") +
      (state.demo ? "" : action(keyOfficeRules, icon(nameOffice) + "Office instructions" + (state.officeRules?.instructions ? " · set" : ""))) +
      action(keyOfficeCto, icon(nameOffice) + "Office CTO" + (state.officeRules?.cto ? " · " + esc(state.officeRules.cto.name) : "")) +
      action(keyTalk, icon(nameChat) + "Agent conversations") +
      action(keyWorkflow, icon(nameBranch) + "Workflow · " + esc(state.workflow.reviewer || valueYou)) +
      (state.demo
        ? '<div class="note">Temporary demo. Your two teams stay separate. Coding jobs are simulated.</div><div class="wrap">' +
          action(keyToggleTeam, manual ? "Example team" : "Build my team", cssPrimary) +
          (state.downloads ? action(keyDownload, "Get Openet & source") : "") +
          "</div>"
        : "<div><h4>Installed tools</h4>" +
          Object.keys(state.providers)
            .map(
              (entry) =>
                '<div class="line platform">' +
                esc(
                  providers[entry] ||
                    {
                      gh: "GitHub CLI",
                      docker: dockerDocker,
                      sbx: "Docker Sandboxes",
                    }[entry] ||
                    (state.reviewers || [])
                      .filter((reviewer) => reviewer.executable === entry)
                      .map((reviewer) => reviewer.name + " CLI")[0],
                ) +
                '<span class="status ' +
                (state.providers[entry] ? providersWorking : textReviewValue) +
                '">' +
                (state.providers[entry] ? providersInstalled : textMissing) +
                "</span></div>",
            )
            .join("") +
          '<p class="muted">Checks executable discovery only. Choose isolation in each agent’s execution settings. Use trusted repositories and Git hooks.</p></div>') +
      '<div class="section"><h4>Office</h4><label class="check"><input id="auto-stage" type="checkbox" ' +
      (localStorage.getItem(storageKeyOpenetStage) !== getItemOff ? getItemChecked : "") +
      '>Show a stand-up when task status changes</label><label class="check"><input id="auto-breaks" type="checkbox" ' +
      (localStorage.getItem(storageKeyOpenetBreaks) !== getItemOff ? getItemChecked : "") +
      '>Coffee and side chats while the team is idle</label><label class="check"><input type="checkbox" id="speak">Speak dialogue and stand-up updates</label>' +
      '<div id="speech-settings"><label>Voice source<select id="speech-engine"></select></label>' +
      '<div id="voice-picks" class="row" hidden><label>Female voice<select id="pick-woman"></select></label><label>Male voice<select id="pick-man"></select></label></div>' +
      '<div class="wrap"><button type="button" class="tiny" id="test-woman">' +
      icon(nameVolume) +
      "Test female voice</button>" +
      '<button type="button" class="tiny" id="test-man">' +
      icon(nameVolume) +
      "Test male voice</button></div>" +
      '<p id="speech-info" role="status" class="muted"></p></div>' +
      '<p class="muted">' +
      (state.demo
        ? state.dialogueModel
          ? "Use Discuss for live model dialogue. A local browser voice can speak the replies."
          : "Demo voices use sample dialogue."
        : "Discuss uses live models. For spoken replies, choose a browser voice, Festival or eSpeak NG. Automatic calls are opt-in.") +
      "</p></div>" +
      '<div class="section"><h4>Team</h4><p class="muted">' +
      state.jobs +
      ' concurrent jobs · one per agent. Pausing lets active jobs finish.</p></div><div class="wrap">' +
      action(keyPause, state.paused ? "Resume queue" : "Pause queue") +
      action(keyAdd, "Add agent") +
      "</div>",
  );
  Speech.settings();
  queryElement("#auto-breaks").onchange = (event) => {
    localStorage.setItem(storageKeyOpenetBreaks, event.target.checked ? storedOn : storedOff);
    Office.idle();
  };
  queryElement("#auto-stage").onchange = (event) => localStorage.setItem(storageKeyOpenetStage, event.target.checked ? storedOn : storedOff);
}
function expand(el) {
  let mode = el.classList.toggle(classNameExpanded);
  const button = el === room ? queryElement("#expand") : queryElement("#expand-chat");
  button.innerHTML = icon(mode ? nameShrink : nameExpand);
  button.title = button.ariaLabel = (mode ? "Restore " : "Expand ") + (el === room ? elOffice : "team chat");
  document.body.style.overflow = mode ? overflowHidden : "";
  if (el !== room) queryElement("#messages").scrollTop = queryElement("#messages").scrollHeight;
}
const room = queryElement("#room");
queryElement("#expand").onclick = () => expand(room);
queryElement("#expand-chat").onclick = () => expand(queryElement("#chat"));
document.addEventListener(eventKeydown, (event) => {
  if (event.key === keyEscape && !dialog.open && queryElement(".expanded")) expand(queryElement(".expanded"));
});
let sound, beat;
queryElement("#sound").onclick = async () => {
  if (sound) {
    clearInterval(beat);
    await sound.close();
    sound = null;
  } else {
    sound = new AudioContext();
    let step = 0;
    function note() {
      const start = sound.currentTime,
        oscillator = sound.createOscillator(),
        gain = sound.createGain();
      oscillator.type = typeSine;
      oscillator.frequency.value = [
        noteValueItem1, noteValueItem2, noteValueItem3, noteValueItem4, noteValueItem5, noteValueItem6, noteValueItem7, noteValueItem8, noteValueItem9, noteValueItem10, noteValueItem11, noteValueItem12, noteValueItem13, noteValueItem14, noteValueItem15,
        noteValueItem16,
      ][step++ % noteCycle];
      gain.gain.setValueAtTime(noteSetValueAtTimeArgument1, start);
      gain.gain.exponentialRampToValueAtTime(noteExponentialRampToValueAtTimeArgument1, start + noteStartOffset);
      gain.gain.exponentialRampToValueAtTime(noteExponentialRampToValueAtTimeArgument1Value, start + noteStartOffsetValue);
      oscillator.connect(gain);
      gain.connect(sound.destination);
      oscillator.start(start);
      oscillator.stop(start + noteStartOffset2);
    }
    note();
    beat = setInterval(note, onclickSetIntervalInterval);
  }
  queryElement("#sound").innerHTML = icon(sound ? nameVolume : nameMute);
  queryElement("#sound").title = queryElement("#sound").ariaLabel = sound ? "Mute office music" : "Turn on office music";
};
document.addEventListener(eventClick, async (event) => {
  const button = event.target.closest(selectorButton);
  if (!button || !state) return;
  const { do: key, id, view: page, task, agent: personId } = button.dataset;
  if (page) {
    navigate(page);
    return;
  }
  if (task) {
    await inspect(task);
    return;
  }
  if (personId) {
    showAgent(personId);
    return;
  }
  if (Terminals.handles(key)) {
    await Terminals.act(key, id);
    return;
  }
  switch (key) {
    case keyStack:
      Stack.open();
      break;
    case keyOfficeRules:
      Team.office();
      break;
    case keyAutomation:
      Team.settings();
      break;
    case keyPhase:
      Team.phase();
      break;
    case keyOfficeCto:
      Team.cto();
      break;
    case keyOfficeCtoRemove:
      Team.dismiss();
      break;
    case keyBrief:
      Team.brief();
      break;
    case keyResumeTask:
      Team.resume(id);
      break;
    case keyTalk:
      Team.chat(button.dataset.sceneType);
      break;
    case keyEndTalk:
      if (await mutate({ action: key, id })) Team.clear();
      break;
    case keyExtension:
      await Stack.invoke(id);
      break;
    case keyToggleTeam:
      closeDialog();
      manual = !manual;
      projectID = sessionStorage[manual ? sessionStorageManualProject : sessionStorageProject] || "";
      sessionStorage.team = manual ? teamCustom : teamSample;
      drawKey = msgKey = agentFilter = taskFilter = "";
      target = null;
      navigate(whichOffice);
      Office.reset();
      await update(true);
      break;
    case keyVisitRoute:
      await Projects.select(id, true);
      break;
    case keySelectRepo:
      await Projects.select(id);
      break;
    case keyAddRepo:
      Projects.connect();
      break;
    case keyContext:
      Projects.context();
      break;
    case keyHandoff:
      Projects.handoff(id);
      break;
    case keyRouteReply:
      Projects.reply(id);
      break;
    case keyResend:
      await mutate({ action: actionResend, id });
      break;
    case keyOverview:
      Office.overview();
      break;
    case keyFocus:
      closeDialog();
      if (view !== viewOffice) navigate(whichOffice);
      Office.focus(id);
      break;
    case keyMonitor:
      inspected = dialogAgent = null;
      try {
        await Monitors.open(id, +button.dataset.panel || 0);
      } catch (error) {
        toast(error.message);
      }
      break;
    case keyProfile:
      showAgent(id);
      break;
    case keyReview:
      Review.goto(id);
      break;
    case keyWorkflow:
      Review.workflow();
      break;
    case keyActions:
      Review.actions();
      break;
    case keyBrand:
      Branding.edit();
      break;
    case keyDownload:
      downloads();
      break;
    case keySettings:
    case keyProject:
      projectInfo(key === keySettings);
      break;
    case keyClose:
      closeDialog();
      break;
    case keyPause:
      if (await mutate({ action: key }))
        toast(state.paused ? "Queue paused. Running tasks can finish." : "Queue resumed.");
      break;
    case keyNew:
    case keyAssign:
      newTask(id);
      break;
    case keyAdd:
    case keyEdit:
      editAgent(id, button.dataset.desk);
      break;
    case keyRemove:
      show(
        "Remove agent",
        "<p>Remove " +
          esc(who(id)) +
          ' from this team? Task history and worktrees are kept.</p><div class="foot">' +
          action(keyClose, "Keep agent") +
          action(keyConfirmRemove, "Remove agent", cssDanger, id) +
          "</div>",
      );
      break;
    case keyConfirmRemove:
      await mutate({ action: actionRemove, id: Number(id) });
      break;
    case keyMessage:
      closeDialog();
      target = Number(id);
      if (room.classList.contains(classNameExpanded)) expand(room);
      if (view !== viewOffice) navigate(whichOffice);
      render();
      queryElement("#body").focus();
      break;
    case keyTarget:
      Roster.recipients();
      break;
    case keyProposal:
      proposal(id);
      break;
    case keyStopChat:
      await mutate({ action: key, id }, false);
      break;
    case keyAccept:
    case keyDismiss:
    case keyCancel:
    case keyDone:
    case keyRetry: {
      const assignments =
        key === keyAccept
          ? Array.from(dialog.querySelectorAll(".assignment"), (choice) => Number(choice.value))
          : undefined;
      const out = await mutate({ action: key, id, assignments });
      if (out?.id) await inspect(out.id);
      if (out && key === keyAccept) toast("Plan approved. Tasks added to the queue.");
      break;
    }
  }
});
document.addEventListener(eventChange, (event) => {
  if (event.target.id === idAgentFilter) {
    agentFilter = event.target.value;
    renderPage();
  }
  if (event.target.id === idTaskFilter) {
    taskFilter = event.target.value;
    renderPage();
  }
});
queryElement("#body").oninput = (event) => {
  event.target.style.height = heightAuto;
  event.target.style.height = event.target.scrollHeight + scrollHeightPx;
};
queryElement("#body").onkeydown = (event) => {
  if (event.key === keyEnter && !event.shiftKey && !event.isComposing) {
    event.preventDefault();
    queryElement("#composer").requestSubmit();
  }
};
document.addEventListener(eventSubmit, async (event) => {
  event.preventDefault();
  const form = event.target,
    fields = Object.fromEntries(new FormData(form));
  if (form.getAttribute(attributeId) === getAttributeComposer) {
    const body = queryElement("#body").value.trim();
    if (!body) return;
    const out = await mutate({ action: actionChat, agent: target, body }, false);
    if (out) {
      queryElement("#body").value = "";
      queryElement("#body").style.height = heightAuto;
      queryElement("#messages").scrollTop = queryElement("#messages").scrollHeight;
    }
  } else if (form.getAttribute(attributeId) === getAttributeAgentForm) {
    const out = await mutate({
      action: actionAgent,
      profile: {
        ...fields,
        sandbox: Isolation.read(fields),
        id: Number(fields.id),
        avatar: lookups[fields.gender][fields.tone],
        tone: Number(fields.tone),
        desk: Number(fields.desk === deskCustom ? fields.customDesk : fields.desk),
        fabric: fields.follow ? "" : fields.fabric,
        timeout: Number(fields.timeout),
        lead: !!fields.lead,
        interactive: !!fields.interactive,
      },
    });
    if (out) {
      Office.overview();
      Office.switchTo(argument1Desk);
      Roster.reveal(out.id);
      const idx = agent(out.id).desk - 1;
      Office.refresh(state.agents, Math.floor(idx / appIdxDivisor));
      toast(fields.id ? "Agent updated." : "Agent added on floor " + (Math.floor(idx / appIdxDivisor) + 1) + ".");
    }
  } else if (form.getAttribute(attributeId) === getAttributeTaskForm) {
    const out = await mutate({ ...fields, action: actionTask, agent: Number(fields.agent) });
    if (out) await inspect(out.id);
  }
});
Roster.init();
Office.init();
update(true);
document.addEventListener(eventVisibilitychange, () => {
  if (document.hidden) {
    watcher?.abort();
    clearTimeout(refreshTimer);
  } else update(true);
});
