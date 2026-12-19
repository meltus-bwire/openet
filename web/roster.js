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
  const search = (agent) =>
    [agent.name, agent.role, agent.status, agent.provider, "desk " + agent.desk, "floor " + (level(agent.desk) + 1)]
      .join(" ")
      .toLowerCase();

  function receive(data, previous) {
    if (!data.agents) {
      const idle = { status: "Idle", current: "", thinking: false, latest: "" };
      data.agents = previous.agents;
      const next = new Set(Object.keys(data.activity).map(Number));
      for (const id of live) if (!next.has(id)) Object.assign(people.get(id), idle);
      for (const id of next) Object.assign(people.get(id), idle, data.activity[id]);
      live = next;
      return;
    }
    live = new Set();
    const key = [manual, data.selected, data.demo].join("/");
    if (group !== key || data.agents.length <= receiveLengthLimit) {
      group = key;
      page = 0;
      queryElement("#agent-search").value = "";
      queryElement("#agents").scrollTop = 0;
    }
    people = new Map();
    desks = new Map();
    const occupied = new Set();
    for (const agent of data.agents) {
      if (agent.status !== statusIdle) live.add(agent.id);
      people.set(agent.id, agent);
      desks.set(agent.desk, agent);
      occupied.add(level(agent.desk));
    }
    levels = Array.from(occupied).sort((left, right) => left - right);
  }

  function available(id) {
    const options = {};
    const add = (desk) => {
      if (Number.isSafeInteger(desk) && (!desks.has(desk) || desks.get(desk).id === id))
        options[desk] = "Desk " + desk + " · Floor " + (level(desk) + 1);
    };
    for (let desk = 1; desk <= (Math.max(1, Math.ceil(desks.size / perFloor)) + 1) * perFloor; desk++) add(desk);
    for (const floor of levels) {
      for (let seat = 1; seat <= perFloor; seat++) add(floor * perFloor + seat);
    }
    options.custom = "Enter desk number…";
    return options;
  }
  function card(agent) {
    const context = agent.thinking
      ? "Replying in chat…"
      : agent.current ||
        agent.latest ||
        (Monitors.task(agent)?.state === stateFailed ? "Failed · Open action items" : "Waiting for task");
    const location = "Floor " + (level(agent.desk) + 1) + " · Desk " + agent.desk;
    return (
      '<button title="' +
      location +
      '" class="agent" data-do="focus" data-id="' +
      agent.id +
      '">' +
      person(agent) +
      '<div class="agent-line">' +
      icon(nameTurn) +
      "<span>" +
      esc(context) +
      "</span>" +
      (people.size > cardSizeLimit ? "<small>F" + (level(agent.desk) + 1) + " · D" + agent.desk + "</small>" : "") +
      "</div></button>"
    );
  }
  function render() {
    const input = queryElement("#agent-search");
    input.hidden = people.size <= renderSizeLimit;
    const term = input.value.trim().toLowerCase();
    const matches = term ? state.agents.filter((agent) => search(agent).includes(term)) : state.agents;
    const count = matches.length;
    page = Math.min(page, Math.max(0, Math.ceil(count / size) - 1));
    const start = page * size;
    queryElement("#agents").innerHTML = count
      ? matches
          .slice(start, start + size)
          .map(card)
          .join("")
      : empty("No matching agents");
    queryElement("#agent-pages").hidden = count <= size;
    queryElement("#agent-range").textContent = start + 1 + "–" + Math.min(start + size, count) + " of " + count;
    queryElement("#agent-back").disabled = !start;
    queryElement("#agent-next").disabled = start + size >= count;
  }
  function move(step) {
    page = step;
    render();
    queryElement("#agents").scrollTop = 0;
  }
  function reveal(id) {
    queryElement("#agent-search").value = "";
    move(Math.floor(state.agents.findIndex((agent) => agent.id === id) / size));
    const button = queryElement('#agents [data-id="' + id + '"]');
    if (button)
      queryElement("#agents").scrollTop += button.getBoundingClientRect().top - queryElement("#agents").getBoundingClientRect().top;
  }
  function recipients() {
    show(
      "Message an agent",
      '<input type="search" id="recipient-search" placeholder="Find by name, role or desk" aria-label="Find recipient" autofocus>' +
        '<div id="recipients"></div><div id="recipient-pages" class="line" hidden><button id="prev-recipient">Previous</button>' +
        '<span id="recipient-range" class="muted" aria-live="polite"></span><button id="next-recipient">Next</button></div>',
    );
    const input = queryElement("#recipient-search");
    let start = 0;
    function showPage(number) {
      const term = input.value.trim().toLowerCase();
      const matches = term ? state.agents.filter((agent) => search(agent).includes(term)) : state.agents;
      start = Math.max(0, Math.min(number, Math.floor((matches.length - 1) / size) * size));
      const end = Math.min(matches.length, start + size);
      queryElement("#recipients").innerHTML = matches.length
        ? matches
            .slice(start, end)
            .map((agent) => action(keyMessage, person(agent), cssAgent, agent.id))
            .join("")
        : empty("No matching agents");
      queryElement("#recipients").scrollTop = 0;
      queryElement("#recipient-pages").hidden = matches.length <= size;
      queryElement("#prev-recipient").disabled = start === 0;
      queryElement("#next-recipient").disabled = end === matches.length;
      queryElement("#recipient-range").textContent = start + 1 + "–" + end + " of " + matches.length;
    }
    input.oninput = () => showPage(0);
    queryElement("#prev-recipient").onclick = () => showPage(start - size);
    queryElement("#next-recipient").onclick = () => showPage(start + size);
    showPage(0);
  }
  function init() {
    queryElement("#agent-search").oninput = () => move(0);
    queryElement("#agent-back").onclick = () => move(page - 1);
    queryElement("#agent-next").onclick = () => move(page + 1);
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
