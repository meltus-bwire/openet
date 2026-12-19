// Camera-projected desk positions come from art/studio.py. A depth matte places
// the desktop and screens in front of a seated developer. Only occupied stations redraw while visible.
"use strict";
const Office = (() => {
  const colors = ["#c9a9ff", "#77d9ca", "#83b2ff", "#ffb58a", "#c6cede", "#f7c670", "#89a5ff", "#aadc9c"];
  const images = new Map();
  const el = (id) => document.getElementById(id);
  let canvas,
    g,
    people = [],
    floor = 0,
    mode = "desk",
    sequence = 0,
    zoom = 1,
    dx = 0,
    dy = 0,
    drag,
    turn = 0,
    beganTurn = 0,
    timer,
    returnTimer,
    ending = false,
    autoScene = false;
  let spoken = null,
    needsSpeech = false;
  let lastTask = null,
    lastPeople = "",
    front,
    pauseTimer,
    socialStep = 0;
  const poses = [
    [549, 192, 257],
    [1051, 192, 257],
    [398, 337, 348],
    [1202, 337, 348],
  ];
  function picture(name) {
    if (!images.has(name)) {
      let img = new Image();
      img.src = "/" + name + ".webp";
      images.set(
        name,
        img
          .decode()
          .then(() => img)
          .catch((e) => {
            images.delete(name);
            throw e;
          }),
      );
    }
    return images.get(name);
  }
  function foreground(desk, mask) {
    if (front?.revision === state.brandID) return front;
    const c = document.createElement("canvas");
    c.width = 1600;
    c.height = 800;
    const x = c.getContext("2d");
    x.drawImage(mask, 0, 0);
    x.globalCompositeOperation = "source-in";
    x.drawImage(desk, 0, 0);
    front = c;
    front.revision = state.brandID;
    return front;
  }
  function portrait(a, size) {
    const k = a.avatar,
      position = [6.1, 35.6, 64.5, 94][k % 4];
    return (
      '<span aria-hidden="true" class="avatar ' +
      size +
      '" style="--tone:' +
      colors[k] +
      ";--face:url(/cast" +
      (Math.floor(k / 4) + 1) +
      ".webp);--pos:" +
      position +
      '%"></span>'
    );
  }
  function shade(x, y, w, h) {
    g.save();
    g.translate(x, y);
    g.scale(w, h);
    const grad = g.createRadialGradient(0, 0, 0, 0, 0, 1);
    grad.addColorStop(0, "#1e1012b5");
    grad.addColorStop(0.62, "#21162362");
    grad.addColorStop(1, "#23142200");
    g.fillStyle = grad;
    g.fillRect(-1, -1, 2, 2);
    g.restore();
  }
  function tag(a, x, y, h, i) {
    const btn = document.createElement("button"),
      label = document.createElement("span");
    btn.className = "desk";
    btn.style.left = x / 16 + "%";
    btn.style.top = y / 8 + "%";
    btn.style.height = h / 8 + "%";
    if (a) {
      btn.dataset.do = "focus";
      btn.dataset.id = a.id;
      btn.title = a.name + " · Desk " + a.desk + " · View screens";
      btn.setAttribute("aria-label", btn.title);
      const dot = document.createElement("i");
      dot.className = "dot " + a.status;
      label.append(dot, document.createTextNode(a.name));
      const wave = document.createElement("i");
      wave.className = "wave";
      wave.innerHTML = "<i></i><i></i><i></i>";
      label.append(wave);
    } else {
      btn.dataset.do = "add";
      btn.dataset.desk = 1 + floor * 4 + i;
      label.textContent = "+ Add agent";
      btn.classList.add("vacant");
    }
    btn.append(label);
    el("tags").append(btn);
    return btn;
  }
  function statusCard() {
    const area = el("progress");
    area.replaceChildren();
    delete area.dataset.clip;
    area.hidden = true;
    if (!people.length) return;
    const entries = seats().filter(Boolean);
    if (!entries.length) return;
    if (
      (!state.demo || state.dialogueModel) &&
      mode !== "desk" &&
      (spoken || mode !== "stand" || state.conversation)
    ) {
      area.hidden = false;
      area.className = "smalltalk live-dialogue";
      if (spoken && agent(spoken.agent)) {
        const a = agent(spoken.agent),
          b = document.createElement("b");
        area.classList.toggle("from-right", a.desk % 2 === 0);
        b.textContent = a.name + " · " + spoken.model;
        b.style.color = colors[a.avatar];
        area.append(b, document.createTextNode(spoken.parts[spoken.index]));
      } else if (state.conversation) {
        area.textContent =
          who(state.conversation.speakers[state.conversation.next % state.conversation.speakers.length]) +
          (state.conversation.startingSBX ? " is starting SBX. The first kit download can take a few minutes…" : " is thinking…");
      } else {
        area.innerHTML =
          '<button data-do="talk" data-scene-type="' +
          mode +
          '">Start a model conversation ' +
          icon("arrow") +
          "</button>";
      }
      return;
    }
    if (mode === "stand") {
      area.hidden = false;
      area.className = "stand-board";
      const title = document.createElement("strong");
      title.textContent = "Team stand-up";
      area.append(title);
      for (const a of entries) {
        const row = document.createElement("button");
        row.dataset.agent = a.id;
        const task = state.tasks
          .filter((t) => t.agent === a.id && !["canceled", "continued"].includes(t.state))
          .reverse()
          .sort(
            (x, y) =>
              ["blocked", "failed", "running", "review", "queued", "done"].indexOf(x.state) -
              ["blocked", "failed", "running", "review", "queued", "done"].indexOf(y.state),
          )[0];
        if (task) row.dataset.task = task.id;
        row.dataset.clip = task?.state || "idle";
        if (state.demo && task) {
          const sample = {
            "running:Plan authentication flow": "plan",
            "running:Build sign-in page": "signin",
            "review:Add session endpoints": "session",
            "queued:Test password reset": "password",
          };
          row.dataset.clip = sample[task.state + ":" + task.title] || task.state;
        }
        const b = document.createElement("b"),
          s = document.createElement("span");
        b.textContent = a.name;
        b.style.color = colors[a.avatar];
        s.textContent = task
          ? {
              running: "Working on",
              review: "Ready for review",
              done: "Finished",
              queued: "Up next",
              blocked: "Waiting on",
              failed: "Blocked on",
            }[task.state] +
            " · " +
            task.title
          : "Available for a task";
        row.title = b.textContent + " · " + s.textContent;
        row.append(b, s);
        if (a.id === entries[turn % entries.length].id) row.className = "speaking";
        area.append(row);
      }
    } else if (mode === "coffee" || mode === "talk") {
      area.hidden = false;
      area.className = "smalltalk";
      area.dataset.clip = mode + (turn % 4);
      const a = entries[turn % entries.length],
        b = document.createElement("b");
      area.classList.toggle("from-right", a.desk % 2 === 0);
      b.textContent = a.name;
      b.style.color = colors[a.avatar];
      area.append(b, document.createTextNode(Lines[area.dataset.clip].text));
    }
  }

  function seats() {
    return Array.from({ length: 4 }, (_, i) => (people.length ? Roster.at(floor * 4 + i + 1) : undefined));
  }
  const standing = [
    [380, 173, 490],
    [1220, 173, 490],
    [153, 175, 508],
    [1447, 175, 508],
  ];
  const reduced = matchMedia("(prefers-reduced-motion: reduce)");
  let onScreen = true,
    paused =
      localStorage.getItem("bitcrew-motion") === "off" ||
      (!localStorage.getItem("bitcrew-motion") && reduced.matches);
  let cast = [],
    elapsed = 0,
    lastFrame = 0,
    meeting = false,
    focused = null,
    surface,
    matte,
    speed = 1;
  function stop() {
    clearTimeout(timer);
    timer = 0;
    lastFrame = 0;
  }
  function speak() {
    if (
      paused ||
      document.hidden ||
      !onScreen ||
      el("office").hidden ||
      dialog.open ||
      el("chat").classList.contains("expanded") ||
      mode === "desk" ||
      !cast.length
    )
      return;
    if (spoken) {
      if (needsSpeech) {
        needsSpeech = false;
        Speech.say("generated", agent(spoken.agent)?.gender || "woman", spoken.parts[spoken.index], true);
      }
      return;
    }
    const speaker = cast[turn % cast.length].a;
    const line = mode === "stand" ? document.querySelector("#progress .speaking") : el("progress");
    const key = line?.dataset.clip;
    if (!Lines[key]) return;
    const title = !!line.dataset.task && ["running", "review", "queued", "done", "failed"].includes(key);
    const words = title ? line.querySelector("span").textContent.replace(" · ", ", ") : Lines[key].text;
    Speech.say(key, speaker.gender, words, title);
  }
  function sync() {
    stop();
    const run =
      !paused &&
      !document.hidden &&
      !el("office").hidden &&
      onScreen &&
      cast.length > 0 &&
      !dialog.open &&
      !el("chat").classList.contains("expanded");
    const b = el("motion");
    b.title = b.ariaLabel = paused ? "Play motion" : "Pause motion";
    b.innerHTML = icon(paused ? "play" : "pause");
    el("room").classList.toggle("still", !run);
    if (!run) Speech.stop();
    if (run) {
      lastFrame = performance.now();
      timer = setTimeout(frame, 64);
    }
  }
  function frame() {
    timer = 0;
    if (document.hidden || !onScreen || dialog.open || el("office").hidden || paused) return;
    const now = performance.now();
    elapsed += Math.min(0.2, (now - lastFrame) / 1000) * speed;
    lastFrame = now;
    if (
      !spoken &&
      ((state.demo && !state.dialogueModel) || (mode === "stand" && !state.conversation)) &&
      !ending &&
      mode !== "desk" &&
      elapsed - beganTurn >= (mode === "stand" ? 3 : 4.15) &&
      !Speech.busy
    ) {
      turn++;
      beganTurn = elapsed;
      statusCard();
      speak();
    }
    paint(false);
    // Idle seats need a much lower update rate than typing hands.
    timer = setTimeout(frame, mode === "desk" && !cast.some((c) => c.rig.working) ? 145 : 65);
  }
  function paint(first) {
    if (mirrorAgent && !first) {
      typeFrame(elapsed);
      shoulder.forEach((s) => s.paint(elapsed, Actors.active(mirrorAgent)));
      return;
    }
    const speaker =
      mode === "desk" ||
      ((!state.demo || state.dialogueModel) && !spoken && (mode !== "stand" || state.conversation))
        ? -1
        : spoken
          ? cast.findIndex((c) => c.a.id === spoken.agent)
          : turn % cast.length;
    const beat = (elapsed - beganTurn) % (mode === "stand" ? 3 : 4.15);
    for (const [j, c] of cast.entries()) {
      const { rig, x, y, h, i, button } = c;
      const scale = h / 440;
      const speaking = speaker === j;
      button.classList.toggle("speaking", speaking);
      button.classList.toggle("typing", mode === "desk" && Actors.keys(rig, elapsed) > 0.25);
      if (!first && mode === "desk" && !rig.working && c.prev === Math.floor(elapsed * 6)) continue;
      c.prev = Math.floor(elapsed * 6);
      const x0 = Math.floor(x - 146 * scale),
        y0 = Math.floor(y - 16 * scale);
      const width = Math.ceil(292 * scale),
        height = Math.ceil(282 * scale);
      if (!first) g.drawImage(surface, x0, y0, width, height, x0, y0, width, height);
      function actor(hands) {
        g.save();
        if (!first) {
          g.beginPath();
          g.rect(x0, y0, width, height);
          g.clip();
        }
        g.translate(x, y);
        g.scale((i % 2 ? -1 : 1) * scale, scale);
        g.translate(-110, 0);
        Actors.paint(g, rig, elapsed, speaking, beat, hands);
        g.restore();
      }
      actor(false);
      if (!meeting) {
        const n = first ? Math.ceil(h + 26) : height;
        g.drawImage(matte, x0, y0, width, n, x0, y0, width, n);
        if (mode === "desk") actor(true);
      }
    }
  }
  async function build(pose, entries) {
    entries = entries.map(Branding.dressed);
    const use = new Set();
    for (const a of entries) {
      use.add(a.avatar >> 2);
      if (a.outfit === "hoodie" || a.outfit === "branded")
        use.add(a.gender === "man" || a.avatar === 6 ? 1 : 0);
    }
    const logo = el("wall-logo");
    const atlases = [];
    if (pose === "coffee") atlases.shirts = await Promise.all([picture("cast1"), picture("cast2")]);
    await Promise.all([...use].map(async (i) => (atlases[i] = await picture(pose + (i + 1)))));
    await logo.decode().catch(() => {});
    return entries.map((a) => Actors.make(a, pose, atlases, logo));
  }
  async function preview(a, c) {
    const key = (c.counter = (c.counter || 0) + 1);
    const [r] = await build("stand", [a]);
    if (key !== c.counter || !c.isConnected) return;
    const ctx = c.getContext("2d");
    ctx.clearRect(0, 0, c.width, c.height);
    ctx.save();
    ctx.scale(c.width / 217, c.width / 217);
    Actors.paint(ctx, r, 0, false, 0);
    ctx.restore();
  }
  async function draw() {
    stop();
    const ticket = ++sequence;
    const group = seats(),
      entries = group.filter(Boolean);
    const stand = mode === "stand" || mode === "talk";
    const pose = stand ? "stand" : mode === "coffee" ? "coffee" : "cast";
    const [base, mask, rigs] = await Promise.all([
      picture(stand ? "huddle" : "studio"),
      stand ? null : picture("mask"),
      build(pose, entries),
    ]);
    if (ticket !== sequence) return;
    meeting = stand;
    const bg = Interior.room(base, stand ? "huddle" : "studio");
    surface = bg;
    matte = stand ? null : foreground(bg, mask);
    cast = [];
    el("tags").replaceChildren();
    el("wall").classList.toggle("meeting", stand);
    el("room").dataset.mode = mode;
    g.drawImage(bg, 0, 0, 1600, 800);
    group.forEach((a, i) => {
      if (stand && !a) return;
      const [x, y, h] = (stand ? standing : poses)[i];
      const button = tag(a, x, y - (stand ? 0 : 4), h * (stand ? 1 : 0.62), i);
      if (!a) return;
      if (stand) shade(x, y + h - 13, h * 0.29, h * 0.048);
      else shade(x, y + h - 18, h * 0.49, h * 0.126);

      cast.push({ a, x, y, h, i, button, rig: rigs[cast.length] });
    });
    statusCard();
    paint(true);
    sync();
    follow();
    if (!elapsed || needsSpeech) speak();
  }
  let typeFrame;
  // Six key poses of a 3D hand model, rendered in Blender at the keyboard.
  // Alternate fingers independently on the two hands; keep shadows on the keys.
  function keyboard(g, sheet, a, bg, cell) {
    const atlas = document.createElement("canvas");
    atlas.width = 960;
    atlas.height = 756;
    const ctx = atlas.getContext("2d");
    ctx.drawImage(sheet, 0, 0);
    const tint = ctx.getImageData(0, 0, 960, 756),
      p = tint.data;
    const base = ["#e3ad91", "#b77b5b", "#71402c", "#f3c3a6", "#e5ae8e", "#ac684b", "#78442f", "#b77e58"][
      a.avatar
    ]
      .slice(1)
      .match(/../g)
      .map((x) => parseInt(x, 16));
    for (let i = 0; i < p.length; i += 4)
      if (p[i + 3]) {
        const l = (p[i] * 0.42 + p[i + 1] * 0.46 + p[i + 2] * 0.12) / 176;
        for (let j = 0; j < 3; j++) p[i + j] = Math.min(255, base[j] * l + Math.max(0, l - 1) * 40);
      }
    ctx.putImageData(tint, 0, 0);
    const pattern = [0, 1, 0, 3, 2, 0, 4, 0, 2, 0, 1, 0, 5, 3, 0, 1, 4, 0, 2, 0, 0, 0];
    let last = -1;
    return (now) => {
      const t = now + a.id * 0.9;
      const tick = Math.floor(t * 11);
      if (tick === last) return;
      last = tick;
      const typing = Actors.active(a) && tick % 43 < 35;
      g.drawImage(bg, 0, 180, 780, 620, 0, 180, 780, 620);
      g.save();
      g.translate(315, 548);
      g.rotate(0.07);
      for (let side = 0; side < 2; side++) {
        const pose = typing ? pattern[(tick + side * 9) % pattern.length] : 0;
        g.shadowColor = "#12101bbd";
        g.shadowBlur = 12;
        g.shadowOffsetY = 10;
        const x = side ? 248 : 0,
          w = side ? 232 : 248;
        g.drawImage(
          atlas,
          (pose % 2) * 480 + x,
          Math.floor(pose / 2) * 252,
          w,
          252,
          x * 0.9 + (typing ? Math.sin(t * 4 + side) * 8 : 0),
          pose === 0 ? 0 : 6,
          w * 0.9,
          274,
        );
      }
      g.restore();
      g.drawImage(cell, -162 + Math.sin(t * 1.85) * 5, 204 + Math.sin(t * 2.8) * 3, 501, 670);
    };
  }
  let shoulder = [],
    patchTimer,
    cameraSeq = 0,
    cameraKey = "",
    mirrorAgent = null;
  function exitCamera() {
    clearTimeout(patchTimer);
    cameraKey = "";
    typeFrame = null;
    cameraSeq++;
    shoulder = [];
    mirrorAgent = null;
    el("shoulder").hidden = true;
    el("shoulder").replaceChildren();
    el("room").classList.remove("behind");
    el("tags").inert = false;
  }
  async function shoulderView(a) {
    const t = Monitors.task(a),
      k = JSON.stringify([a, t, state.brandID, state.workflow.reviewer]);
    if (k === cameraKey) {
      shoulder.forEach((s) => s.layout());
      return;
    }
    clearTimeout(patchTimer);
    cameraKey = k;
    const first = !shoulder.length;
    const ticket = ++cameraSeq;
    let area = el("shoulder");
    const [base, backs, hands, info] = await Promise.all([
      picture("focus"),
      picture("backs"),
      picture("typing"),
      Monitors.details(t).catch(() => null),
      el("wall-logo")
        .decode()
        .catch(() => {}),
      new Promise((resolve) => setTimeout(resolve, first && !paused ? 510 : 0)),
    ]);
    if (ticket !== cameraSeq || focused !== a.id) return;
    a = Branding.dressed(a);
    const bg = Interior.room(base, "focus");
    area.replaceChildren();
    delete area.dataset.clip;
    const canvas = document.createElement("canvas");
    canvas.width = 1600;
    canvas.height = 800;
    const g = canvas.getContext("2d", { alpha: false });
    g.drawImage(bg, 0, 0);
    const cell = document.createElement("canvas");
    cell.width = 256;
    cell.height = 342;
    const x = cell.getContext("2d");
    x.drawImage(backs, (a.avatar % 4) * 256, Math.floor(a.avatar / 4) * 342, 256, 342, 0, 0, 256, 342);
    if (a.outfit === "branded" || a.outfit === "hoodie") {
      x.globalCompositeOperation = "source-atop";
      const dye = x.createLinearGradient(0, 180, 0, 268);
      dye.addColorStop(0, "transparent");
      dye.addColorStop(1, a.fabric || Branding.color);
      x.globalAlpha = 0.64;
      x.fillStyle = dye;
      x.fillRect(0, 174, 256, 168);
      x.globalAlpha = 1;
      if (a.outfit === "branded") {
        const logo = el("wall-logo");
        const k = 34 / Math.max(logo.naturalWidth, logo.naturalHeight);
        const w = k * logo.naturalWidth,
          h = k * logo.naturalHeight;
        x.drawImage(logo, 185 - w / 2, 280 - h / 2, w, h);
      }
    }
    typeFrame = keyboard(g, hands, a, bg, cell);
    typeFrame(elapsed);
    area.append(canvas);
    area.hidden = false;
    el("room").classList.add("behind");
    el("tags").inert = true;
    mirrorAgent = a;
    shoulder = [0, 1, 2].map((i) => Monitors.create(a, i, info));
    shoulder.forEach((s) => s.paint(elapsed, Actors.active(a)));
    // Files can change even if the provider emits no more log events.
    if (info?.live || info?.liveError) {
      let patch = info.diff;
      async function refreshPatch() {
        if (ticket !== cameraSeq) return;
        if (!document.hidden && onScreen && !el("office").hidden && !dialog.open) {
          const result = await api("live/" + t.id).catch(() => null);
          if (ticket !== cameraSeq) return;
          if (result && result.diff !== patch) {
            patch = result.diff;
            shoulder[0].setPatch(patch);
            shoulder[0].paint(elapsed, Actors.active(a));
          }
        }
        patchTimer = setTimeout(refreshPatch, 3000);
      }
      patchTimer = setTimeout(refreshPatch, 3000);
    }
    if (first) {
      dx = dy = 0;
      zoom = 1;
    }
    position();
  }
  function focus(id) {
    const a = Roster.lookup(id);
    if (!a) return;
    exitCamera();
    focused = a.id;
    floor = Math.floor((a.desk - 1) / 4);
    clearTimeout(returnTimer);
    clearTimeout(pauseTimer);
    autoScene = false;
    if (mode !== "desk") {
      Speech.stop();
      mode = "desk";
      turn = beganTurn = elapsed = 0;
      lastPeople = "";
      controls();
    }
    zoom = 1;
    refresh(people, floor);
    follow();
  }
  function follow() {
    const bar = el("focus-bar"),
      a = Roster.lookup(focused);
    bar.hidden = !a;
    if (!a) return;
    const i = (a.desk - 1) % 4,
      [x, y, h] = poses[i],
      r = el("room");
    const t = Monitors.task(a);
    bar.innerHTML =
      action("overview", icon("close"), "plain icon") +
      "<div><b>" +
      esc(a.name) +
      " · Desk " +
      a.desk +
      '</b><small class="ellipsis">' +
      esc(a.latest || t?.title || a.role) +
      "</small></div>" +
      badge(a) +
      '<button data-do="monitor" data-id="' +
      a.id +
      '" data-panel="1">' +
      icon("terminal") +
      "<span>Terminal</span></button>" +
      (Projects.targets().length ? action("handoff", "Handoff", "", a.id) : "") +
      action("profile", "Profile", "", a.id) +
      (t?.state === "review" ? action("review", "Review", "", t.id) : "");
    bar.firstChild.ariaLabel = "Back to office";
    shoulderView(a);
    if (zoom === 1 && !mirrorAgent) {
      zoom = i < 2 ? 3.15 : 2.45;
      dx = (0.5 - (x + (i % 2 ? -1 : 1) * h * 0.205) / 1600) * r.clientWidth * zoom;
      dy = (0.5 - (y + h * 0.39) / 800) * r.clientHeight * zoom;
      position();
    }
  }
  function overview() {
    exitCamera();
    focused = null;
    el("focus-bar").hidden = true;
    zoom = 1;
    position();
    idle();
  }
  function controls() {
    document
      .querySelectorAll("[data-scene]")
      .forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.scene === mode)));
  }
  function playLine(m) {
    const a = agent(m.agent);
    if (!a) return;
    floor = Roster.level(a.desk);
    el("level").textContent = "Floor " + (floor + 1);
    switchTo(m.scene, false, m);
  }
  function finishLine() {
    if (spoken && !state.conversation) switchTo("desk");
  }
  function switchTo(next, automatic = false, line = null) {
    spoken = line;
    needsSpeech = !!line;
    if (automatic && (!state.demo || state.dialogueModel)) Team.automatic(next, seats().filter(Boolean));
    if (!people.length && next !== "desk") return;
    clearTimeout(returnTimer);
    stop();
    Speech.stop();
    elapsed = beganTurn = turn = 0;
    ending = false;
    autoScene = automatic;
    mode = next;
    overview();
    controls();
    draw();
    idle();
    if (automatic) {
      function returnWhenQuiet() {
        ending = true;
        if (Speech.busy || state?.conversation) returnTimer = setTimeout(returnWhenQuiet, 200);
        else switchTo("desk");
      }
      returnTimer = setTimeout(returnWhenQuiet, 13000);
    }
  }
  function idle() {
    clearTimeout(pauseTimer);
    if (
      mode !== "desk" ||
      focused ||
      paused ||
      document.hidden ||
      localStorage.getItem("bitcrew-breaks") === "off" ||
      people.length < 2
    )
      return;
    if (people.some((p) => p.thinking || p.status === "Working" || p.status === "Planning")) return;
    pauseTimer = setTimeout(() => {
      if (document.hidden || el("office").hidden || el("detail").open || zoom !== 1 || el("body").value) {
        idle();
        return;
      }
      switchTo(socialStep++ % 2 === 0 ? "coffee" : "talk", true);
    }, 90000);
  }
  function refresh(arr, page = floor) {
    people = arr;
    const levels = Roster.floors;
    if (focused && !Roster.lookup(focused)) overview();
    floor = focused ? Roster.level(Roster.lookup(focused).desk) : page;
    if (!levels.includes(floor)) floor = levels[0] ?? 0;
    el("floor-picker").hidden = levels.length <= 1 && floor === 0;
    el("floor-prev").disabled = el("floor-next").disabled = levels.length < 2;
    el("level").textContent = "Floor " + (floor + 1);
    el("scene-controls").hidden = !arr.length;
    const visible = JSON.stringify([seats(), floor, state.brandID]);
    const signal = state.tasks.map((t) => t.id + t.state).join(",");

    const change = lastTask !== null && signal !== lastTask;
    const first = !lastPeople;
    const auto = localStorage.getItem("bitcrew-stage") !== "off";
    if (!people.length) switchTo("desk");
    else if (
      auto &&
      !spoken &&
      !focused &&
      !paused &&
      !el("office").hidden &&
      !first &&
      change &&
      state.tasks.length &&
      (mode === "desk" || autoScene) &&
      !document.hidden
    ) {
      switchTo("stand", true);
    } else if (lastPeople !== visible + signal || mode === "stand") draw();
    lastPeople = visible + signal;
    lastTask = signal;
    idle();
  }
  function reset() {
    people = [];
    lastPeople = "";
    lastTask = null;
    floor = 0;
    switchTo("desk");
  }
  function position() {
    let frame = el("room"),
      w = (frame.clientWidth * (zoom - 1)) / 2,
      h = (frame.clientHeight * (zoom - 1)) / 2;
    dx = Math.max(-w, Math.min(w, dx));
    dy = Math.max(-h, Math.min(h, dy));
    (mirrorAgent ? el("shoulder") : canvas.parentElement).style.transform =
      "translate(" + dx + "px," + dy + "px) scale(" + zoom + ")";
    frame.classList.toggle("zoomed", zoom > 1);
    el("zoom").textContent = Math.round(zoom * 100) + "%";
  }
  function init() {
    canvas = el("scene");
    g = canvas.getContext("2d", { alpha: false });
    g.imageSmoothingQuality = "low";
    el("motion").onclick = () => {
      paused = !paused;
      localStorage.setItem("bitcrew-motion", paused ? "off" : "on");
      sync();
      idle();
    };
    reduced.addEventListener("change", () => {
      if (!localStorage.getItem("bitcrew-motion")) {
        paused = reduced.matches;
        sync();
      }
    });
    el("speed").onclick = (e) => {
      speed = speed === 4 ? 1 : speed * 2;
      e.currentTarget.textContent = speed + "×";
    };
    document.addEventListener("visibilitychange", sync);
    new IntersectionObserver(([e]) => {
      onScreen = e.isIntersecting;
      sync();
    }).observe(el("room"));
    const visibility = new MutationObserver(sync);
    for (const el of [dialog, document.getElementById("chat"), document.getElementById("office")])
      visibility.observe(el, { attributes: true, attributeFilter: ["open", "hidden", "class"] });
    document.addEventListener("keydown", (e) => {
      if (dialog.open || e.target.closest("input,textarea,select")) return;
      if (e.key === "Escape" && (focused || zoom > 1)) overview();
      else if (!el("office").hidden && !e.altKey && !e.ctrlKey && !e.metaKey) {
        if (/^[1-9]$/.test(e.key) && people[+e.key - 1]) focus(people[+e.key - 1].id);
        if (e.key === "+" || e.key === "=") el("more").click();
        if (e.key === "-") el("less").click();
      }
    });
    document.addEventListener("visibilitychange", idle);
    const root = el("room");
    root.onpointerdown = (e) => {
      if (zoom > 1 && !e.target.closest(".hud"))
        drag = [e.clientX - dx, e.clientY - dy, e.clientX, e.clientY];
    };
    root.onpointermove = (e) => {
      if (drag && e.buttons && Math.abs(e.clientX - drag[2]) + Math.abs(e.clientY - drag[3]) > 5) {
        root.classList.add("dragging");
        root.setPointerCapture(e.pointerId);
        dx = e.clientX - drag[0];
        dy = e.clientY - drag[1];
        position();
      }
    };
    root.onpointerup = root.onpointercancel = () => {
      drag = null;
      root.classList.remove("dragging");
    };
    root.addEventListener(
      "wheel",
      (e) => {
        if (e.ctrlKey || e.target.closest(".hud")) return;
        if (zoom === 1 && !mirrorAgent && !e.shiftKey && e.deltaY > 0) return;
        e.preventDefault();
        const rect = root.getBoundingClientRect(),
          old = zoom;
        zoom = Math.max(1, Math.min(4, zoom + (e.deltaY < 0 ? 0.25 : -0.25)));
        dx = (dx * zoom) / old + (e.clientX - rect.left - rect.width / 2) * (1 - zoom / old);
        dy = (dy * zoom) / old + (e.clientY - rect.top - rect.height / 2) * (1 - zoom / old);
        if (zoom === 1 && !mirrorAgent) overview();
        else position();
      },
      { passive: false },
    );
    el("more").onclick = () => {
      zoom = Math.min(4, zoom + 0.25);
      position();
    };
    el("less").onclick = () => {
      zoom = Math.max(1, zoom - 0.25);
      if (zoom === 1 && !mirrorAgent) overview();
      position();
    };
    el("zoom").onclick = () => {
      if (mirrorAgent && zoom > 1) {
        zoom = 1;
        position();
      } else overview();
    };
    function goTo(level) {
      if (!Roster.floors.includes(level)) return toast("That floor has no agents.");
      if (dialog.open) closeDialog();
      floor = level;
      switchTo("desk");
      refresh(people, level);
      Roster.reveal(seats().find(Boolean).id);
    }
    function step(direction) {
      const levels = Roster.floors;
      goTo(levels[(levels.indexOf(floor) + direction + levels.length) % levels.length]);
    }
    el("floor-prev").onclick = () => step(-1);
    el("floor-next").onclick = () => step(1);
    el("floor").onclick = () => {
      const levels = Roster.floors;
      form(
        "Office floors",
        "floor-form",
        '<label>Jump to floor<input type="number" min="1" name="level" value="' +
          (floor + 1) +
          '" required autofocus></label>' +
          '<div id="floor-list"></div><small class="muted">' +
          levels.length +
          " occupied " +
          (levels.length === 1 ? "floor" : "floors") +
          " · " +
          people.length +
          " agents</small>",
        "Go to floor",
      );
      const formEl = el("floor-form");
      const input = formEl.elements.level;
      function nearby() {
        const n = Number(input.value) - 1;
        let index = levels.findIndex((i) => i >= n);
        if (index < 0) index = levels.length;
        const start = Math.max(0, Math.min(index - 2, levels.length - 6));
        el("floor-list").replaceChildren(
          ...levels.slice(start, start + 6).map((i) => {
            const row = document.createElement("button");
            row.type = "button";
            const occupants = Array.from({ length: 4 }, (_, j) => Roster.at(i * 4 + j + 1)?.name).filter(
              Boolean,
            );
            row.innerHTML =
              "<b>Floor " +
              (i + 1) +
              '</b><span class="ellipsis">' +
              esc(occupants.join(", ")) +
              "</span>" +
              icon("right");
            row.setAttribute("aria-current", String(i === floor));
            row.onclick = () => goTo(i);
            return row;
          }),
        );
      }
      input.oninput = nearby;
      input.select();
      nearby();
      formEl.onsubmit = (event) => {
        event.preventDefault();
        event.stopPropagation();
        goTo(Number(input.value) - 1);
      };
    };
    document.querySelectorAll("[data-scene]").forEach(
      (b) =>
        (b.onclick = () => {
          const scene = b.dataset.scene;
          switchTo(scene);
          if (state.demo && state.dialogueModel && scene !== "desk" && !state.paused && !state.conversation) {
            const ids = seats()
              .filter(Boolean)
              .slice(0, scene === "stand" ? 4 : 2)
              .map((x) => x.id);
            if (ids.length >= 2)
              mutate({ action: "conversation", scene, assignments: ids, turns: ids.length }, false);
          }
        }),
    );
    new ResizeObserver(() => {
      if (focused) {
        zoom = 1;
        follow();
        position();
      } else position();
      shoulder.forEach((m) => m.layout());
    }).observe(root);
  }
  return {
    playLine,
    finishLine,
    init,
    refresh,
    reset,
    portrait,
    colors,
    switchTo,
    idle,
    focus,
    overview,
    preview,
    picture,
  };
})();
