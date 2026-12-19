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
const $ = (s) => document.querySelector(s);
const icon = (name) =>
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="' +
  paths[name] +
  '"/></svg>';
document.querySelectorAll("i[data-icon]").forEach((el) => (el.innerHTML = icon(el.dataset.icon)));
const esc = (x) =>
  String(x ?? "").replace(
    /[&<>"']/g,
    (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c],
  );
const time = (t) =>
  '<time title="' +
  esc(new Date(t).toLocaleString()) +
  '">' +
  new Date(t).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) +
  "</time>";
const token =
  location.hash.slice(1) ||
  sessionStorage.bitcrew ||
  Array.from(crypto.getRandomValues(new Uint8Array(16)), (n) => n.toString(16).padStart(2, "0")).join("");
sessionStorage.bitcrew = token;
if (location.hash) history.replaceState(null, "", location.pathname);
let state,
  view = "office",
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
const providers = { codex: "Codex", claude: "Claude Code" };
const dialog = $("#detail");
const agent = Roster.lookup;
const who = (id) => agent(id)?.name || state.former?.[id] || "You";
const lead = () => state.agents.find((a) => a.lead);
const avatar = (a, size = "") =>
  a ? Office.portrait(a, size) : '<span class="avatar user ' + size + '">' + icon("team") + "</span>";
let manual = sessionStorage.team === "custom",
  projectID = sessionStorage[manual ? "manualProject" : "project"] || "",
  watcher,
  refreshTimer;
const indicator = (t) =>
  '<span class="indicator ' +
  t.state +
  '" title="' +
  statuses[t.state] +
  '" aria-label="' +
  statuses[t.state] +
  '">' +
  icon(t.state) +
  "</span>";
const badge = (a) => '<span class="status ' + a.status + '"><i class="dot"></i>' + a.status + "</span>";
const person = (a) =>
  '<div class="person">' +
  avatar(a) +
  '<div><div class="name"><span class="ellipsis">' +
  esc(a.name) +
  "</span>" +
  (a.lead ? '<span title="Team lead">' + icon("crown") + "</span>" : "") +
  '</div><div class="role">' +
  esc(a.role) +
  "</div></div>" +
  badge(a) +
  "</div>";
const taskLine = (t) =>
  '<button class="task-line" data-task="' +
  t.id +
  '">' +
  indicator(t) +
  '<span class="ellipsis">' +
  esc(t.title) +
  "</span>" +
  avatar(agent(t.agent), "xs") +
  "</button>";
const empty = (text) => '<div class="empty">' + text + "</div>";
const action = (key, txt, css = "", id = "") =>
  '<button type="button" class="' + css + '" data-do="' + key + '" data-id="' + id + '">' + txt + "</button>";
function toast(msg) {
  if (dialog.open) {
    let box = $("#error");
    box.textContent = msg;
    box.hidden = false;
    box.scrollIntoView({ block: "nearest" });
    return;
  }
  clearTimeout(noticeTimer);
  $("#toast").textContent = msg;
  $("#toast").hidden = false;
  noticeTimer = setTimeout(() => ($("#toast").hidden = true), 4500);
}
async function api(path, body, signal) {
  const response = await fetch("/api/" + path, {
    method: body ? "POST" : "GET",
    signal,
    headers: {
      "X-Bitcrew": token,
      "X-Project": projectID,
      "X-Team": manual ? "custom" : "sample",
      "Content-Type": "application/json",
    },
    body: body && JSON.stringify(body),
  });
  if (response.status === 204) return null;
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
    $("#live").innerHTML = '<i class="dot Working"></i>Live';
    if (!data) return;
    if (state && data.brandID === state.brandID) data.brand = state.brand;
    Roster.receive(data, state);
    state = data;
    Object.assign(providers, Stack.extras("provider"));
    projectID = data.selected;
    Branding.apply();
    render();
    Team.receive();
    await Monitors.refresh();
    if (inspected && dialog.open) await inspect(inspected, true);
    if (dialogAgent && dialog.open && agent(dialogAgent)) showAgent(dialogAgent, true);
  } catch (e) {
    if (e.name === "AbortError") return;
    if (!state && projectID) {
      projectID = "";
      retry = 10;
      return;
    }
    $("#live").innerHTML = '<i class="dot failed"></i>Offline';
    if (!state || always) toast(e.message);
    retry = 4000;
  } finally {
    if (id === seq && !document.hidden) refreshTimer = setTimeout(() => update(), retry || 220);
  }
}
async function mutate(data, close = true) {
  if (busy) return;
  busy = true;
  try {
    const out = await api("action", data);
    if (close) closeDialog();
    await update(true);
    return out;
  } catch (e) {
    toast(e.message);
  } finally {
    busy = false;
  }
}
function options(id, any = false) {
  return (
    (any ? '<option value="">All agents</option>' : "") +
    state.agents
      .map(
        (a) =>
          '<option value="' +
          a.id +
          '" ' +
          (a.id === Number(id) ? "selected" : "") +
          ">" +
          esc(a.name) +
          " · " +
          esc(a.role) +
          "</option>",
      )
      .join("")
  );
}
function chatText(m) {
  const a = agent(m.agent);
  let plan = "";
  if (m.plan?.length) {
    plan = m.decision
      ? '<div class="proposal muted">' +
        (m.decision === "accept" ? "Tasks queued" : "Plan dismissed") +
        "</div>"
      : action(
          "proposal",
          "Review plan · " + m.plan.length + " task" + (m.plan.length === 1 ? "" : "s") + " " + icon("arrow"),
          "plain link",
          m.id,
        );
  } else if (m.pending) plan = action("stop-chat", "Stop", "plain link", m.id);
  return (
    '<div class="message">' +
    avatar(a, "sm") +
    '<div class="message-main"><div class="line"><b style="--tone:' +
    (a ? Office.colors[a.avatar] : "#f4f4f7") +
    '">' +
    esc(who(m.agent)) +
    "</b>" +
    (m.to ? '<span class="muted">to ' + esc(who(m.to)) + "</span>" : "") +
    (m.model ? '<small class="model-label">' + esc(m.model) + "</small>" : "") +
    time(m.time) +
    "</div><p>" +
    esc(m.body) +
    "</p>" +
    plan +
    (m.task
      ? '<button class="plain link" data-task="' + m.task + '">' + m.task + " " + icon("arrow") + "</button>"
      : "") +
    "</div></div>"
  );
}
let msgKey = "",
  drawKey = "";
function render() {
  const { agents, tasks, messages, repo, paused } = state;
  $("#switch-team").hidden = !state.demo;
  $("#switch-team").textContent = manual ? "Example team" : "My team";
  $("#download").hidden = !state.downloads;
  $("#composer").hidden = !agents.length;
  $(".new").innerHTML = icon("plus") + (agents.length ? "New task" : "Create agent");
  $(".new").dataset.do = agents.length ? "new" : "add";
  $("#pause").hidden = !agents.length;
  const open = tasks.filter((t) => !["done", "canceled", "continued"].includes(t.state));
  $("#repo").textContent = repo;
  $("#mode").innerHTML = '<i class="dot"></i>' + (state.demo ? "Demo mode" : "Local mode");
  $("#nagents").textContent = agents.length;
  $("#ntasks").textContent = open.length;
  $("#pause").innerHTML = icon(paused ? "play" : "pause") + (paused ? "Resume queue" : "Pause queue");
  $("#pause").title = paused ? "Start queued tasks" : "Let running tasks finish and hold new ones";
  Review.indicators();
  const remotePlans = state.workspace.reduce((n, p) => n + (p.id === state.selected ? 0 : p.plans), 0);
  $("#pcount").hidden = !remotePlans;
  $("#pcount").textContent = remotePlans;
  const key = JSON.stringify([state.rosterID, state.activity, tasks, state.brandID]);
  if (drawKey !== key) {
    drawKey = key;
    Office.refresh(agents);
    Roster.render();
  }
  if (!agents.length) {
    $("#agents").innerHTML =
      '<div class="welcome">' +
      icon("team") +
      "<h3>Build your team</h3><p>Create your first coding agent. They’ll lead the team until you choose another lead.</p>" +
      action("add", icon("plus") + "Create agent", "primary") +
      "</div>";
    $("#messages").innerHTML = empty("Create a lead agent to start planning here.");
    $("#queue").innerHTML = empty("Assigned work will appear here.");
    msgKey = "";
    target = null;
    if (view !== "office") renderPage();
    return;
  }
  $("#queue").innerHTML = open.length
    ? open.slice(-4).map(taskLine).join("")
    : empty("No open tasks.<br>" + action("new", "Create a task", "plain link"));
  if (!agent(target)) target = lead().id;
  $("#recipient").innerHTML = '<span class="ellipsis">@' + esc(who(target)) + "</span>" + icon("down");
  const nextKey = JSON.stringify([messages, state.rosterID]);
  if (nextKey !== msgKey) {
    const box = $("#messages"),
      auto = !msgKey || box.scrollHeight - box.clientHeight - box.scrollTop < 70 || messages.at(-1)?.pending;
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
  if (view !== "office") renderPage();
}
function renderPage() {
  if (view === "projects") {
    renderPage.last = "";
    Projects.page();
    return;
  }
  if (view === "review") {
    renderPage.last = "";
    Review.page();
    return;
  }
  const select =
    '<select aria-label="Filter by agent" id="agent-filter">' + options(agentFilter, true) + "</select>";
  const filtered = (t) => !agentFilter || t.agent === Number(agentFilter);
  let content = "";
  if (view === "tasks") {
    const list = state.tasks.filter(filtered).filter((t) => !taskFilter || t.state === taskFilter);
    content =
      '<div class="toolbar"><div class="line"><h1>Task board</h1>' +
      (state.paused ? '<span class="status Review">Queue paused</span>' : "") +
      '</div><div class="row">' +
      select +
      '<select id="task-filter" aria-label="Filter by status"><option value="">All statuses</option>' +
      Object.entries(statuses)
        .map(
          ([v, n]) =>
            '<option value="' + v + '" ' + (taskFilter === v ? "selected" : "") + ">" + n + "</option>",
        )
        .join("") +
      '</select></div></div><div id="board">';
    for (let group of [
      ["queued"],
      ["running"],
      ["blocked"],
      ["review"],
      ["done"],
      ["failed"],
      ["canceled"],
      ["continued"],
    ]) {
      const tasks = list.filter((t) => group.includes(t.state)).reverse();
      if (!tasks.length && (["failed", "canceled", "blocked", "continued"].includes(group[0]) || taskFilter))
        continue;
      content +=
        '<div class="column"><h2>' +
        indicator({ state: group[0] }) +
        statuses[group[0]] +
        '<span class="count">' +
        tasks.length +
        "</span></h2>";
      for (let t of tasks)
        content +=
          '<button class="card" data-task="' +
          t.id +
          '"><span class="minor">' +
          t.id +
          "</span><div>" +
          esc(t.title) +
          '</div><div class="line">' +
          avatar(agent(t.agent), "xs") +
          '<span class="minor ellipsis">' +
          esc(who(t.agent)) +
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
          (e) =>
            '<div class="event">' +
            avatar(agent(e.agent), "sm") +
            "<div><b>" +
            esc(who(e.agent)) +
            '</b><p class="minor">' +
            esc(e.body) +
            "</p></div>" +
            time(e.time) +
            "</div>",
        )
        .join("") || empty("Your team’s activity will appear here.")) +
      "</section>";
  }
  const el = $("#alternate");
  if (renderPage.last !== content) {
    el.innerHTML = content;
    renderPage.last = content;
  }
}
function navigate(which) {
  if (which !== view) Review.leave();
  view = which;
  $("#office").hidden = which !== "office";
  $("#alternate").hidden = which === "office";
  document
    .querySelectorAll("nav button")
    .forEach((btn) => btn.classList.toggle("active", btn.dataset.view === view));
  Branding.title();
  if (view === "office") {
    $("#messages").scrollTop = $("#messages").scrollHeight;
    Office.refresh(state.agents);
  } else renderPage();
}
function show(title, html, wide = false, refresh = false) {
  if ($("#speech-settings")) Speech.stop();
  const scroll = refresh ? dialog.scrollTop : 0;
  dialog.classList.toggle("wide", wide);
  dialog.innerHTML =
    '<div class="title-line"><h2>' +
    title +
    "</h2>" +
    action("close", icon("close"), "plain icon") +
    '</div><div class="content">' +
    html +
    '<div class="note bad" id="error" hidden></div></div>';
  dialog.querySelector('[data-do="close"]').ariaLabel = "Close";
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
dialog.addEventListener("close", () => {
  if ($("#speech-settings")) Speech.stop();
});
dialog.addEventListener("cancel", () => {
  Monitors.clear();
  inspected = null;
  dialogAgent = null;
});
dialog.onclick = (e) => {
  if (e.target !== dialog) return;
  const r = dialog.getBoundingClientRect();
  if (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom) closeDialog();
};
function showAgent(id, refresh = false) {
  inspected = null;
  dialogAgent = Number(id);
  const a = agent(id),
    assigned = state.tasks.filter((t) => t.agent === a.id).reverse();
  show(
    "Agent details",
    person(a) +
      '<div class="line"><span class="muted">' +
      esc(providers[a.provider] || a.provider) +
      " · " +
      esc(a.model || "Default model") +
      " · " +
      (a.access === "read" ? "Read only" : "Edit worktree") +
      " · " +
      esc(a.effort || "Default") +
      " effort · " +
      a.timeout +
      " min" +
      "</span></div>" +
      '<p class="muted">' +
      esc(Isolation.summary(a.sandbox)) +
      "</p>" +
      (a.sandbox?.reuse
        ? '<p class="minor">Dedicated edit machine · <code>bitcrew-desk-' +
          esc(a.sandbox.machine?.slice(0, 18)) +
          "</code> · Created on first edit</p>"
        : "") +
      (a.instructions ? "<p>" + esc(a.instructions) + "</p>" : "") +
      '<div class="wrap">' +
      action("assign", icon("plus") + "Assign task", "primary", a.id) +
      action("message", "Message", "", a.id) +
      (Projects.targets().length ? action("handoff", "Handoff", "", a.id) : "") +
      action("edit", "Edit agent", "", a.id) +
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
      action("close", "Cancel") +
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
          '<option value="' + key + '" ' + (key === current ? "selected" : "") + ">" + text + "</option>",
      )
      .join("") +
    "</select>"
  );
}
function editAgent(id, chosenDesk) {
  const old = agent(id);
  const pick =
    [0, 1, 2, 3, 4, 5, 6, 7].find((x) => !state.agents.some((a) => a.avatar === x)) ??
    state.agents.length % 8;
  const gender = lookups.woman.includes(pick) ? "woman" : "man";
  const a = old || {
    name: "",
    role: "",
    gender,
    tone: lookups[gender].indexOf(pick),
    avatar: pick,
    model: "",
    provider: state.demo || state.providers.codex || !state.providers.claude ? "codex" : "claude",
    access: "edit",
    timeout: 30,
    effort: "",
  };
  const choice = providers;
  const desks = Roster.available(a.id);
  const profile =
    '<div class="appearance"><div id="portrait">' +
    avatar(a, "lg") +
    "</div><label>Gender" +
    field("gender", { woman: "Woman", man: "Man" }, a.gender) +
    '</label><fieldset><legend>Skin tone</legend><div id="tones">' +
    tones
      .map(
        (name, i) =>
          '<label title="' +
          name +
          '"><input aria-label="' +
          name +
          '" type="radio" name="tone" value="' +
          i +
          '" ' +
          (a.tone === i ? "checked" : "") +
          '><span style="background:' +
          ["#f5ceae", "#ce946c", "#a16a49", "#613c32"][i] +
          '"></span></label>',
      )
      .join("") +
    '</div></fieldset></div><div class="wardrobe"><canvas width="212" height="212" id="outfit-view" aria-label="Outfit preview"></canvas><div><div class="row"><label>Desk' +
    field("desk", desks, String(a.desk || chosenDesk || Object.keys(desks)[0])) +
    '</label><label hidden id="desk-input">Desk number<input type="number" name="customDesk" min="1" max="9007199254740991" disabled></label><label>Outfit' +
    field(
      "outfit",
      { original: "Original outfit", hoodie: "Hoodie", branded: "Branded hoodie" },
      a.outfit || "original",
    ) +
    '</label></div><div id="fabric-controls" class="line"><label class="check"><input name="follow" type="checkbox" ' +
    (!a.fabric ? "checked" : "") +
    '>Company color</label><input aria-label="Hoodie color" type="color" name="fabric" value="' +
    (a.fabric || Branding.color) +
    '"></div></div></div>';
  form(
    old ? "Edit agent" : "Create agent",
    "agent-form",
    '<input type="hidden" name="id" value="' +
      (a.id || "") +
      '">' +
      profile +
      (Branding.theme.uniform
        ? '<p class="muted">The office hoodie is on. Your personal outfit is saved and returns when the uniform is off.</p>'
        : "") +
      '<div class="row"><label>Name<input name="name" maxlength="22" required autofocus placeholder="Sam" value="' +
      esc(a.name) +
      '"></label><label>Role<input required name="role" maxlength="48" placeholder="Backend developer" value="' +
      esc(a.role) +
      '"></label></div>' +
      '<div class="row"><label>Provider' +
      field("provider", choice, a.provider) +
      '</label><label>Model ID<input name="model" maxlength="100" placeholder="Provider default" value="' +
      esc(a.model) +
      '"></label></div>' +
      '<div class="row"><label>Task permissions' +
      field("access", { edit: "Edit worktree", read: "Read only" }, a.access) +
      "</label><label>Reasoning effort" +
      field("effort", { "": "Provider default", low: "Low", medium: "Medium", high: "High" }, a.effort) +
      '</label><label>Limit (min)<input type="number" required name="timeout" min="1" max="180" value="' +
      a.timeout +
      '"></label></div>' +
      Isolation.fields(a) +
      '<label>Instructions<textarea name="instructions" maxlength="4000" placeholder="Describe this agent’s expertise, conventions and checks.">' +
      esc(a.instructions) +
      "</textarea></label>" +
      (lead() && !a.lead
        ? '<label class="check"><input type="checkbox" name="lead">Make team lead in place of ' +
          esc(lead().name) +
          "</label>"
        : '<p class="muted">Team lead · Proposes assignments for your approval.</p>') +
      (state.demo ? '<p class="muted">Temporary demo · Coding jobs are simulated.</p>' : ""),
    old ? "Save changes" : "Create agent",
    old && (!a.lead || state.agents.length === 1) ? action("remove", "Remove", "danger", id) : "",
  );
  const f = $("#agent-form");
  function dress() {
    const d = f.elements;
    const custom = d.desk.value === "custom";
    $("#desk-input").hidden = d.customDesk.disabled = !custom;
    d.customDesk.required = custom;
    const follow = d.follow.checked;
    $("#fabric-controls").hidden = d.outfit.value === "original";
    d.fabric.disabled = follow;
    if (follow) d.fabric.value = Branding.color;
    Office.preview(
      {
        id: 1,
        gender: d.gender.value,
        avatar: lookups[d.gender.value][d.tone.value],
        outfit: d.outfit.value,
        fabric: d.fabric.value,
      },
      $("#outfit-view"),
    );
    $("#portrait").innerHTML = avatar(
      { avatar: lookups[f.elements.gender.value][f.elements.tone.value] },
      "lg",
    );
  }
  Isolation.bind(f, a);
  f.onchange = dress;
  dress();
}
function newTask(id) {
  if (!state.agents.length) {
    editAgent();
    return;
  }
  const a =
    agent(id) ||
    state.agents.find((a) => a.status === "Idle" && !a.lead) ||
    state.agents.find((a) => !a.lead) ||
    lead();
  form(
    "New task",
    "task-form",
    '<label>Task title<input name="title" maxlength="120" required autofocus placeholder="What needs to be done?"></label><label>Instructions<textarea name="details" maxlength="6000" placeholder="Describe the work, relevant files, and how to verify it."></textarea></label><label>Assign to<select name="agent">' +
      options(a.id) +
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
  const t = await api("tasks/" + id);
  if (inspected !== id || (refresh && !dialog.open)) return;
  const logs = $("#logs"),
    bottom = !logs || logs.scrollTop + logs.clientHeight >= logs.scrollHeight - 20;
  const logTop = logs?.scrollTop || 0;
  const diff = (t.diff || "")
    .split("\n")
    .map(
      (l) =>
        '<span class="' +
        (l.startsWith("+") ? "plus" : l.startsWith("-") ? "minus" : "") +
        '">' +
        esc(l) +
        "</span>",
    )
    .join("\n");
  const html =
    "<div><h3>" +
    esc(t.title) +
    '</h3><div class="wrap" style="margin-top:12px">' +
    avatar(agent(t.agent), "xs") +
    esc(who(t.agent)) +
    '<span class="status ' +
    t.state +
    '">' +
    indicator(t) +
    statuses[t.state] +
    "</span>" +
    time(t.time) +
    "</div></div>" +
    '<div class="minor">' +
    esc(Isolation.summary(t.sandbox)) +
    "</div>" +
    (t.technologies?.length
      ? '<div class="minor">Stack · ' + esc(t.technologies.join(" · ")) + "</div>"
      : "") +
    Stack.tools(t) +
    (t.state === "blocked"
      ? '<section class="note"><h4>' +
        (t.waiting ? "Waiting on another team" : "Action needed") +
        "</h4><p>" +
        esc(t.need) +
        "</p>" +
        action("resume-task", "Provide update and continue", "primary", t.id) +
        "</section>"
      : "") +
    (t.details ? "<p>" + esc(t.details) + "</p>" : "") +
    (t.branch
      ? '<div class="muted">' +
        icon("branch") +
        " <code>" +
        esc(t.branch) +
        "</code><br>" +
        esc(t.folder) +
        (t.commit ? "<br>Commit <code>" + esc(t.commit.slice(0, 12)) + "</code>" : "") +
        "</div>"
      : "") +
    (t.log?.length ? '<div><h4>Run log</h4><pre id="logs">' + esc(t.log.join("\n")) + "</pre></div>" : "") +
    (t.result
      ? '<div class="' +
        (t.state === "failed" ? "note bad" : "") +
        '"><h4>Result</h4><p>' +
        esc(t.result) +
        "</p></div>"
      : "") +
    (t.diff ? "<div><h4>Changes</h4><pre>" + diff + "</pre></div>" : "") +
    (t.state === "review" ? action("review", icon("review") + "Open code review", "", t.id) : "") +
    (t.next ? "<p>Changes requested · " + esc(t.next) + "</p>" : "") +
    (t.state === "review"
      ? '<p class="muted">' +
        (state.demo
          ? "Sample diff only."
          : t.access === "read"
            ? "Read-only assignment. Review the findings above."
            : "Marking done records your review. To integrate this branch yourself, run <code>git merge --no-ff " +
              esc(t.branch) +
              "</code> from your target branch.") +
        "</p>"
      : "") +
    '<div class="foot">' +
    (["queued", "running", "review", "blocked"].includes(t.state)
      ? action("cancel", t.state === "review" ? "Decline" : "Cancel task", "danger", id)
      : "") +
    (t.state === "review" ? action("done", "Mark done", "primary", id) : "") +
    (["failed", "canceled"].includes(t.state) && !t.next && agent(t.agent)
      ? action("retry", "Retry as new task", "primary", id)
      : "") +
    "</div>";
  show(t.id, html, true, refresh);
  if ($("#logs")) $("#logs").scrollTop = bottom ? $("#logs").scrollHeight : logTop;
}
function proposal(id) {
  const m = state.messages.find((msg) => msg.id === id);
  const rows = m.plan
    .map(
      (task, i) =>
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
    "<p>" +
      esc(m.body) +
      "</p>" +
      rows +
      '<div class="note">' +
      (state.demo
        ? "Simulates each task with no repository changes."
        : "Each task starts from the current Git HEAD in its own worktree. Independent tasks can run in parallel.") +
      '</div><div class="foot">' +
      action("dismiss", "Dismiss", "", id) +
      action(
        "accept",
        (state.paused ? "Queue " : "Start ") + m.plan.length + " task" + (m.plan.length > 1 ? "s" : ""),
        "primary",
        id,
      ) +
      "</div>",
  );
}
function downloads() {
  const link = (name, label, cls = "") =>
    '<a class="btn ' + cls + '" href="/' + name + '" download>' + label + "</a>";
  show(
    "Download Bitcrew " + esc(state.release),
    "<p>One native executable. No installation or language runtime required.</p>" +
      link("bitcrew-source.zip", icon("download") + "Source, architecture & tests", "primary") +
      ["windows", "darwin", "linux"]
        .map(
          (os, i) =>
            '<div class="line platform"><b>' +
            ["Windows", "macOS", "Linux"][i] +
            "</b>" +
            ["amd64", "arm64"]
              .map((cpu) =>
                link(
                  "bitcrew-" + os + "-" + cpu + ".zip",
                  cpu === "amd64" ? "Intel / AMD" : os === "darwin" ? "Apple silicon" : "ARM64",
                ),
              )
              .join("") +
            "</div>",
        )
        .join("") +
      '<div><h4>Unzip your build, then run it from a terminal</h4><pre>./bitcrew --repo /path/to/repo</pre><p class="muted">Windows users can run <code>.&#92;bitcrew.exe --repo .</code> in PowerShell. Local work needs Git and a signed-in provider. The builds are unsigned.</p></div>' +
      link("SHA256SUMS.txt", "SHA-256 checksums"),
  );
}
function projectInfo(settings = false) {
  show(
    settings ? "Settings" : "Project",
    "<div><h3>" +
      esc(state.repo) +
      '</h3><p class="muted">' +
      esc(state.root) +
      " · " +
      icon("branch") +
      " " +
      esc(state.branch) +
      " · v" +
      esc(state.release) +
      "</p></div>" +
      '<button class="brand-link" data-do="brand"><img alt="" src="' +
      esc($(".brand img").getAttribute("src")) +
      '"><span>Company branding<small class="ellipsis">' +
      esc(Branding.name) +
      (state.projectBrand ? " · Project override" : " · Entire office") +
      "</small></span>" +
      icon("right") +
      "</button>" +
      action("stack", icon("board") + "Project stack · " + state.stackSize) +
      action("automation", icon("team") + "Team automation") +
      action("talk", icon("chat") + "Agent conversations") +
      action("workflow", icon("branch") + "Workflow · " + esc(state.workflow.reviewer || "You")) +
      (state.demo
        ? '<div class="note">Temporary demo. Your two teams stay separate. Coding jobs are simulated.</div><div class="wrap">' +
          action("toggle-team", manual ? "Example team" : "Build my team", "primary") +
          (state.downloads ? action("download", "Get Bitcrew & source") : "") +
          "</div>"
        : "<div><h4>Installed tools</h4>" +
          Object.keys(state.providers)
            .map(
              (p) =>
                '<div class="line platform">' +
                esc(
                  providers[p] ||
                    {
                      gh: "GitHub CLI",
                      docker: "Docker",
                      sbx: "Docker Sandboxes",
                      coderabbit: "CodeRabbit CLI",
                    }[p],
                ) +
                '<span class="status ' +
                (state.providers[p] ? "Working" : "Review") +
                '">' +
                (state.providers[p] ? "Installed" : "Missing") +
                "</span></div>",
            )
            .join("") +
          '<p class="muted">Checks executable discovery only. Choose isolation in each agent’s execution settings. Use trusted repositories and Git hooks.</p></div>') +
      '<div class="section"><h4>Office</h4><label class="check"><input id="auto-stage" type="checkbox" ' +
      (localStorage.getItem("bitcrew-stage") !== "off" ? "checked" : "") +
      '>Show a stand-up when task status changes</label><label class="check"><input id="auto-breaks" type="checkbox" ' +
      (localStorage.getItem("bitcrew-breaks") !== "off" ? "checked" : "") +
      '>Coffee and side chats while the team is idle</label><label class="check"><input type="checkbox" id="speak">Speak dialogue and stand-up updates</label>' +
      '<div id="speech-settings"><label>Voice source<select id="speech-engine"></select></label>' +
      '<div id="voice-picks" class="row" hidden><label>Female voice<select id="pick-woman"></select></label><label>Male voice<select id="pick-man"></select></label></div>' +
      '<div class="wrap"><button type="button" class="tiny" id="test-woman">' +
      icon("volume") +
      "Test female voice</button>" +
      '<button type="button" class="tiny" id="test-man">' +
      icon("volume") +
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
      action("pause", state.paused ? "Resume queue" : "Pause queue") +
      action("add", "Add agent") +
      "</div>",
  );
  Speech.settings();
  $("#auto-breaks").onchange = (e) => {
    localStorage.setItem("bitcrew-breaks", e.target.checked ? "on" : "off");
    Office.idle();
  };
  $("#auto-stage").onchange = (e) => localStorage.setItem("bitcrew-stage", e.target.checked ? "on" : "off");
}
function expand(el) {
  let mode = el.classList.toggle("expanded");
  const button = el === room ? $("#expand") : $("#expand-chat");
  button.innerHTML = icon(mode ? "shrink" : "expand");
  button.title = button.ariaLabel = (mode ? "Restore " : "Expand ") + (el === room ? "office" : "team chat");
  document.body.style.overflow = mode ? "hidden" : "";
  if (el !== room) $("#messages").scrollTop = $("#messages").scrollHeight;
}
const room = $("#room");
$("#expand").onclick = () => expand(room);
$("#expand-chat").onclick = () => expand($("#chat"));
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !dialog.open && $(".expanded")) expand($(".expanded"));
});
let sound, beat;
$("#sound").onclick = async () => {
  if (sound) {
    clearInterval(beat);
    await sound.close();
    sound = null;
  } else {
    sound = new AudioContext();
    let n = 0;
    function note() {
      const start = sound.currentTime,
        o = sound.createOscillator(),
        v = sound.createGain();
      o.type = "sine";
      o.frequency.value = [
        220, 329.63, 440, 493.88, 261.63, 329.63, 392, 523.25, 196, 293.66, 392, 440, 174.61, 261.63, 329.63,
        392,
      ][n++ % 16];
      v.gain.setValueAtTime(0.0001, start);
      v.gain.exponentialRampToValueAtTime(0.035, start + 0.06);
      v.gain.exponentialRampToValueAtTime(0.0001, start + 1.8);
      o.connect(v);
      v.connect(sound.destination);
      o.start(start);
      o.stop(start + 1.85);
    }
    note();
    beat = setInterval(note, 470);
  }
  $("#sound").innerHTML = icon(sound ? "volume" : "mute");
  $("#sound").title = $("#sound").ariaLabel = sound ? "Mute office music" : "Turn on office music";
};
document.addEventListener("click", async (e) => {
  const b = e.target.closest("button");
  if (!b || !state) return;
  const { do: key, id, view: page, task, agent: personId } = b.dataset;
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
  switch (key) {
    case "stack":
      Stack.open();
      break;
    case "automation":
      Team.settings();
      break;
    case "phase":
      Team.phase();
      break;
    case "resume-task":
      Team.resume(id);
      break;
    case "talk":
      Team.chat(b.dataset.sceneType);
      break;
    case "end-talk":
      if (await mutate({ action: key, id })) Team.clear();
      break;
    case "extension":
      await Stack.invoke(id);
      break;
    case "toggle-team":
      closeDialog();
      manual = !manual;
      projectID = sessionStorage[manual ? "manualProject" : "project"] || "";
      sessionStorage.team = manual ? "custom" : "sample";
      drawKey = msgKey = agentFilter = taskFilter = "";
      target = null;
      navigate("office");
      Office.reset();
      await update(true);
      break;
    case "visit-route":
      await Projects.select(id, true);
      break;
    case "select-repo":
      await Projects.select(id);
      break;
    case "add-repo":
      Projects.connect();
      break;
    case "context":
      Projects.context();
      break;
    case "handoff":
      Projects.handoff(id);
      break;
    case "route-reply":
      Projects.reply(id);
      break;
    case "resend":
      await mutate({ action: "resend", id });
      break;
    case "overview":
      Office.overview();
      break;
    case "focus":
      closeDialog();
      if (view !== "office") navigate("office");
      Office.focus(id);
      break;
    case "monitor":
      inspected = dialogAgent = null;
      try {
        await Monitors.open(id, +b.dataset.panel || 0);
      } catch (e) {
        toast(e.message);
      }
      break;
    case "profile":
      showAgent(id);
      break;
    case "review":
      Review.goto(id);
      break;
    case "workflow":
      Review.workflow();
      break;
    case "actions":
      Review.actions();
      break;
    case "brand":
      Branding.edit();
      break;
    case "download":
      downloads();
      break;
    case "settings":
    case "project":
      projectInfo(key === "settings");
      break;
    case "close":
      closeDialog();
      break;
    case "pause":
      if (await mutate({ action: key }))
        toast(state.paused ? "Queue paused. Running tasks can finish." : "Queue resumed.");
      break;
    case "new":
    case "assign":
      newTask(id);
      break;
    case "add":
    case "edit":
      editAgent(id, b.dataset.desk);
      break;
    case "remove":
      show(
        "Remove agent",
        "<p>Remove " +
          esc(who(id)) +
          ' from this team? Task history and worktrees are kept.</p><div class="foot">' +
          action("close", "Keep agent") +
          action("confirm-remove", "Remove agent", "danger", id) +
          "</div>",
      );
      break;
    case "confirm-remove":
      await mutate({ action: "remove", id: Number(id) });
      break;
    case "message":
      closeDialog();
      target = Number(id);
      if (room.classList.contains("expanded")) expand(room);
      if (view !== "office") navigate("office");
      render();
      $("#body").focus();
      break;
    case "target":
      Roster.recipients();
      break;
    case "proposal":
      proposal(id);
      break;
    case "stop-chat":
      await mutate({ action: key, id }, false);
      break;
    case "accept":
    case "dismiss":
    case "cancel":
    case "done":
    case "retry": {
      const assignments =
        key === "accept"
          ? Array.from(dialog.querySelectorAll(".assignment"), (s) => Number(s.value))
          : undefined;
      const out = await mutate({ action: key, id, assignments });
      if (out?.id) await inspect(out.id);
      if (out && key === "accept") toast("Plan approved. Tasks added to the queue.");
      break;
    }
  }
});
document.addEventListener("change", (e) => {
  if (e.target.id === "agent-filter") {
    agentFilter = e.target.value;
    renderPage();
  }
  if (e.target.id === "task-filter") {
    taskFilter = e.target.value;
    renderPage();
  }
});
$("#body").oninput = (e) => {
  e.target.style.height = "auto";
  e.target.style.height = e.target.scrollHeight + "px";
};
$("#body").onkeydown = (e) => {
  if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
    e.preventDefault();
    $("#composer").requestSubmit();
  }
};
document.addEventListener("submit", async (e) => {
  e.preventDefault();
  const f = e.target,
    d = Object.fromEntries(new FormData(f));
  if (f.getAttribute("id") === "composer") {
    const body = $("#body").value.trim();
    if (!body) return;
    const out = await mutate({ action: "chat", agent: target, body }, false);
    if (out) {
      $("#body").value = "";
      $("#body").style.height = "auto";
      $("#messages").scrollTop = $("#messages").scrollHeight;
    }
  } else if (f.getAttribute("id") === "agent-form") {
    const out = await mutate({
      action: "agent",
      profile: {
        ...d,
        sandbox: Isolation.read(d),
        id: Number(d.id),
        avatar: lookups[d.gender][d.tone],
        tone: Number(d.tone),
        desk: Number(d.desk === "custom" ? d.customDesk : d.desk),
        fabric: d.follow ? "" : d.fabric,
        timeout: Number(d.timeout),
        lead: !!d.lead,
      },
    });
    if (out) {
      Office.overview();
      Office.switchTo("desk");
      Roster.reveal(out.id);
      const idx = agent(out.id).desk - 1;
      Office.refresh(state.agents, Math.floor(idx / 4));
      toast(d.id ? "Agent updated." : "Agent added on floor " + (Math.floor(idx / 4) + 1) + ".");
    }
  } else if (f.getAttribute("id") === "task-form") {
    const out = await mutate({ ...d, action: "task", agent: Number(d.agent) });
    if (out) await inspect(out.id);
  }
});
Roster.init();
Office.init();
update(true);
document.addEventListener("visibilitychange", () => {
  if (document.hidden) {
    watcher?.abort();
    clearTimeout(refreshTimer);
  } else update(true);
});
