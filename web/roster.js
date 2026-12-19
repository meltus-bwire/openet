// Keep one small page of agent cards in the DOM. Desks are sparse, so a
// custom desk number doesn't allocate the intervening floors.
"use strict";
const Roster = (() => {
  const size = 20,
    perFloor = 4;
  let page = 0,
    group,
    people = new Map(),
    desks = new Map(),
    levels = [],
    live = new Set();
  const level = (desk) => Math.floor((desk - 1) / perFloor);
  const search = (a) =>
    [a.name, a.role, a.status, a.provider, "desk " + a.desk, "floor " + (level(a.desk) + 1)]
      .join(" ")
      .toLowerCase();

  function receive(data, previous) {
    if (!data.agents) {
      const idle = { status: "Idle", current: "", thinking: false, latest: "" };
      // Preserve profile and floor indexes when just the job status changed.
      data.agents = previous.agents;
      const next = new Set(Object.keys(data.activity).map(Number));
      for (const id of live) if (!next.has(id)) Object.assign(people.get(id), idle);
      for (const id of next) Object.assign(people.get(id), idle, data.activity[id]);
      live = next;
      return;
    }
    live = new Set();
    const key = [manual, data.selected, data.demo].join("/");
    if (group !== key || data.agents.length <= 4) {
      group = key;
      page = 0;
      $("#agent-search").value = "";
      $("#agents").scrollTop = 0;
    }
    people = new Map();
    desks = new Map();
    const occupied = new Set();
    for (const a of data.agents) {
      if (a.status !== "Idle") live.add(a.id);
      people.set(a.id, a);
      desks.set(a.desk, a);
      occupied.add(level(a.desk));
    }
    levels = Array.from(occupied).sort((a, b) => a - b);
  }

  function available(id) {
    const options = {};
    const add = (i) => {
      if (Number.isSafeInteger(i) && (!desks.has(i) || desks.get(i).id === id))
        options[i] = "Desk " + i + " · Floor " + (level(i) + 1);
    };
    // Existing vacancies plus room to start another floor. Direct input
    // handles widely separated teams without an enormous select menu.
    for (let i = 1; i <= (Math.max(1, Math.ceil(desks.size / perFloor)) + 1) * perFloor; i++) add(i);
    for (const floor of levels) {
      for (let n = 1; n <= perFloor; n++) add(floor * perFloor + n);
    }
    options.custom = "Enter desk number…";
    return options;
  }
  function card(a) {
    const context = a.thinking
      ? "Replying in chat…"
      : a.current ||
        a.latest ||
        (Monitors.task(a)?.state === "failed" ? "Failed · Open action items" : "Waiting for task");
    const location = "Floor " + (level(a.desk) + 1) + " · Desk " + a.desk;
    return (
      '<button title="' +
      location +
      '" class="agent" data-do="focus" data-id="' +
      a.id +
      '">' +
      person(a) +
      '<div class="agent-line">' +
      icon("turn") +
      "<span>" +
      esc(context) +
      "</span>" +
      (people.size > 4 ? "<small>F" + (level(a.desk) + 1) + " · D" + a.desk + "</small>" : "") +
      "</div></button>"
    );
  }
  function render() {
    const input = $("#agent-search");
    input.hidden = people.size <= 4;
    const q = input.value.trim().toLowerCase();
    const matches = q ? state.agents.filter((a) => search(a).includes(q)) : state.agents;
    const count = matches.length;
    page = Math.min(page, Math.max(0, Math.ceil(count / size) - 1));
    const i = page * size;
    $("#agents").innerHTML = count
      ? matches
          .slice(i, i + size)
          .map(card)
          .join("")
      : empty("No matching agents");
    $("#agent-pages").hidden = count <= size;
    $("#agent-range").textContent = i + 1 + "–" + Math.min(i + size, count) + " of " + count;
    $("#agent-back").disabled = !i;
    $("#agent-next").disabled = i + size >= count;
  }
  function move(n) {
    page = n;
    render();
    $("#agents").scrollTop = 0;
  }
  function reveal(id) {
    $("#agent-search").value = "";
    move(Math.floor(state.agents.findIndex((a) => a.id === id) / size));
    const button = $('#agents [data-id="' + id + '"]');
    if (button)
      $("#agents").scrollTop += button.getBoundingClientRect().top - $("#agents").getBoundingClientRect().top;
  }
  function recipients() {
    show(
      "Message an agent",
      '<input type="search" id="recipient-search" placeholder="Find by name, role or desk" aria-label="Find recipient" autofocus>' +
        '<div id="recipients"></div><div id="recipient-pages" class="line" hidden><button id="prev-recipient">Previous</button>' +
        '<span id="recipient-range" class="muted" aria-live="polite"></span><button id="next-recipient">Next</button></div>',
    );
    const input = $("#recipient-search");
    let start = 0;
    function showPage(n) {
      const q = input.value.trim().toLowerCase();
      const matches = q ? state.agents.filter((a) => search(a).includes(q)) : state.agents;
      start = Math.max(0, Math.min(n, Math.floor((matches.length - 1) / size) * size));
      const end = Math.min(matches.length, start + size);
      $("#recipients").innerHTML = matches.length
        ? matches
            .slice(start, end)
            .map((a) => action("message", person(a), "agent", a.id))
            .join("")
        : empty("No matching agents");
      $("#recipients").scrollTop = 0;
      $("#recipient-pages").hidden = matches.length <= size;
      $("#prev-recipient").disabled = start === 0;
      $("#next-recipient").disabled = end === matches.length;
      $("#recipient-range").textContent = start + 1 + "–" + end + " of " + matches.length;
    }
    input.oninput = () => showPage(0);
    $("#prev-recipient").onclick = () => showPage(start - size);
    $("#next-recipient").onclick = () => showPage(start + size);
    showPage(0);
  }
  function init() {
    $("#agent-search").oninput = () => move(0);
    $("#agent-back").onclick = () => move(page - 1);
    $("#agent-next").onclick = () => move(page + 1);
  }
  return {
    init,
    receive,
    render,
    reveal,
    recipients,
    available,
    level,
    lookup: (id) => people.get(Number(id)),
    at: (desk) => desks.get(desk),
    get floors() {
      return levels;
    },
  };
})();
