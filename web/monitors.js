// Project the three interactive screens at each station onto Blender's four
// exported glass corners. The tiny displays are illustrative. Opening a screen
// loads that task's actual log, result and patch from the Go process.
"use strict";
const Monitors = (() => {
  const corners = [
    [
      [637.6, 204.5],
      [1176.7, 219.4],
      [1146.5, 511.9],
      [649.7, 477.0],
    ],
    [
      [1232.6, 161.2],
      [1479.2, 167.2],
      [1410.5, 541.8],
      [1190.5, 521.8],
    ],
    [
      [264.4, 389.4],
      [484.9, 380.0],
      [491.5, 500.2],
      [272.6, 512.9],
    ],
  ];
  const code = [
    "import { session } from './api'",
    "import { route } from './routes'",
    "export async function signIn() {",
    "  const user = await session()",
    "  if (!user) return showForm()",
    "  return route('/workspace')",
    "}",
    "// Resolve existing sessions",
    "export function start(app) {",
    "  app.on('login', signIn)",
    "  app.on('exit', signOut)",
    "  return app.ready()",
    "}",
  ];
  const palette = ["#ff98cf", "#92dfff", "#afacff", "#ffe59b", "#60f1d2", "#ecf3ff"];
  const type = ["Editor", "Terminal", "Tools", "Git"];
  function task(a) {
    const order = ["running", "review", "failed", "queued", "done"];
    const list = state.tasks.filter((t) => t.agent === a.id && t.state !== "canceled").reverse();
    return order.map((s) => list.find((t) => t.state === s)).find(Boolean);
  }
  function project(el, i, w, h) {
    // The projective terms map a unit rectangle to an arbitrary quadrilateral.
    const [[a, b], [c, d], [e, f], [j, k]] = corners[i];
    const u = c - e,
      v = j - e,
      m = d - f,
      n = k - f,
      det = u * n - v * m;
    const x = a - c + e - j,
      y = b - d + f - k,
      p = (x * n - v * y) / det,
      q = (u * y - x * m) / det;
    const sx = el.parentElement.clientWidth / 1600,
      sy = el.parentElement.clientHeight / 800;
    const matrix = [
      ((c - a + p * c) * sx) / w,
      ((d - b + p * d) * sy) / w,
      0,
      p / w,
      ((j - a + q * j) * sx) / h,
      ((k - b + q * k) * sy) / h,
      0,
      q / h,
      0,
      0,
      1,
      0,
      a * sx,
      b * sy,
      0,
      1,
    ];
    el.style.transform = "matrix3d(" + matrix.join(",") + ")";
  }
  function create(a, index, info) {
    const w = [540, 238, 260][index],
      h = [298, 380, 147][index];
    const button = document.createElement("button"),
      canvas = document.createElement("canvas");
    button.className = "screen";
    button.dataset.do = "monitor";
    button.dataset.id = a.id;
    button.dataset.panel = index;
    button.title = a.name + " · " + type[index] + " · Desk " + a.desk;
    button.setAttribute("aria-label", button.title);
    button.style.width = w + "px";
    button.style.height = h + "px";
    canvas.width = w;
    canvas.height = h;
    button.append(canvas);
    $("#shoulder").append(button);
    const layout = () => project(button, index, w, h);
    layout();
    const g = canvas.getContext("2d", { alpha: false }),
      color = "#a6ceff",
      demo = state.demo;
    const ink = (paint, x, y, w, h) => {
      g.fillStyle = paint;
      g.fillRect(x, y, w, h);
    };
    const txt = (s, x, y, paint = "#ddedff", size = 14) => {
      g.font = "600 " + size + "px monospace";
      g.fillStyle = paint;
      if (y === 20) g.fillText(s, x, y, w - x - 6);
      else g.fillText(s, x, y);
    };
    const log = info?.log || [];
    let patch, lines, sidebar, last;
    function setPatch(diff) {
      patch = diff;
      last = -1;
      lines = patch
        ? patch.split("\n")
        : demo && Actors.active(a)
          ? code
          : [
              info?.title || "No assignment",
              ...(info?.details || a.role).split("\n"),
              ...(info?.result || "").split("\n"),
            ];
      sidebar = patch
        ? ["Changes", ...lines.filter((l) => l.startsWith("+++ b/")).map((l) => l.slice(6))]
        : demo
          ? ["src", "session", "routes", "server", "api", "tests"]
          : ["Project", state.repo, info?.id || "Idle", a.provider];
    }
    setPatch(info?.diff);
    function paint(t, work) {
      const step = Math.floor(t * 7 + a.id * 13);
      if (last >= 0 && (!work || last === step || index === 2)) return;
      last = step;
      ink(index === 1 ? "#101b2d" : "#18243b", 0, 0, w, h);
      ink(Branding.chrome, 0, 0, w, 28);
      for (let j = 0; j < 3; j++) {
        g.fillStyle = ["#ff877b", "#ffe384", "#67f2b5"][j];
        g.beginPath();
        g.arc(13 + 14 * j, 14, 4.3, 0, 6.29);
        g.fill();
      }
      txt(
        index === 0
          ? patch
            ? "Changes · git diff"
            : demo && work
              ? "session.ts   ·   Demo editor"
              : "Assignment   ·   Read only"
          : index === 1
            ? ">_  Terminal"
            : "Tools · " + Branding.name,
        61,
        20,
        "#eef0ff",
        16,
      );
      if (index === 0) {
        ink("#213047", 0, 28, 104, h);
        for (let j = 0; j < sidebar.length && j < 8; j++) {
          ink(j % 3 === 0 ? color : "#9e8cdf", 7, 46 + 25 * j, 7, 9);
          txt(sidebar[j].slice(0, 10), 20, 55 + 25 * j, "#b8ccea", 13);
        }
        ink(Branding.color, 105, 28, 156, 3);
        txt(info?.id || "Workspace", 424, 20, color, 15);
        const typing = work && demo && !patch,
          cursor = typing ? Math.floor(step / 11) % lines.length : 0;
        for (let row = 0; row < 11; row++) {
          const id = typing ? (cursor + row) % lines.length : row;
          if (id >= lines.length) break;
          const current = row === 8 && typing,
            y = 49 + 21 * row;
          const line = lines[id];
          if (current) ink("#3a527b", 105, y - 15, 435, 21);
          if (patch && /^[+-]/.test(line)) ink(line[0] === "+" ? "#145849" : "#7b334b", 105, y - 15, 435, 21);
          txt(String(id + 1), 114, y, "#9fb1ca");
          let x = 144;
          const visible = current
            ? line.slice(0, 1 + Math.floor((line.length * ((step % 11) + 1)) / 11))
            : line;
          visible
            .slice(0, 51)
            .split(/(\s+)/)
            .forEach((word, j) => {
              if (word.trim()) txt(word, x, y, typing ? palette[(j + id) % 6] : "#e0e9ff", 15);
              x += word.length * 9;
            });
          if (current && step % 5 < 4) ink("#e6ff85", x, y - 13, 3, 16);
        }
        ink(Branding.color, 0, h - 23, w, 23);
        txt(a.name + "   ·   " + a.status, 12, h - 6, "#ffffff", 15);
      } else if (index === 1) {
        const extra =
          demo && work
            ? [
                "$ git status",
                "  " + (a.lead ? "planning" : "editing"),
                "$ " + a.provider + " exec",
                "  " + (info?.id || ""),
              ]
            : [];
        const rows = log
          .concat(extra)
          .flatMap((l) => l.match(/.{1,25}/g) || [])
          .slice(-14);
        rows.forEach((line, j) =>
          txt(line, 9, 55 + j * 20, j === 0 || line.startsWith("$") ? "#69ffc5" : "#bed5fb"),
        );
        txt("> " + a.provider, 9, 357, "#61f6ca", 16);
        if (work && step % 6 < 3) ink("#ffffff", 94, 344, 8, 16);
      } else {
        [
          providers[a.provider],
          a.access === "edit" ? "Git worktree" : "Read only",
          info?.state === "review" ? "Review · " + (state.workflow.reviewer || "You") : a.status,
        ].forEach((label, j) => {
          ink([color, "#6ff2cd", "#ffb1b8"][j], 14, 45 + 34 * j, 14, 14);
          txt(label, 42, 58 + 34 * j, "#ecf5ff", 17);
        });
      }
      const shine = g.createLinearGradient(0, 0, w, h);
      shine.addColorStop(0, "#78dcff20");
      shine.addColorStop(0.7, "#ffffff00");
      g.fillStyle = shine;
      g.fillRect(0, 0, w, h);
    }
    return { paint, layout, setPatch };
  }
  async function details(t) {
    if (!t) return null;
    const info = await api("tasks/" + t.id);
    if (!state.demo && info.state === "running" && info.access === "edit") {
      if (["sbx", "docker"].includes(info.sandbox?.mode)) return { ...info, isolated: true };
      try {
        const live = await api("live/" + t.id);
        info.diff = live.diff;
        info.live = true;
      } catch {
        info.liveError = true;
      }
    }
    return info;
  }
  let selected,
    serial = 0,
    refreshID;
  async function open(id, index = 0, updating = false) {
    const a = agent(id);
    if (!a) {
      if (updating) closeDialog();
      return;
    }
    const t = task(a),
      n = ++serial;
    selected = { id, index };
    const info = await details(t);
    if (n !== serial || selected?.id !== id || (updating && !dialog.open)) return;
    clearTimeout(refreshID);
    if (!state.demo && index === 0 && info?.state === "running" && info.access === "edit" && !info.isolated) {
      refreshID = setTimeout(() => {
        if (!document.hidden) refresh()?.catch((e) => toast(e.message));
      }, 3000);
    }
    const keep = $("#console-output")?.scrollTop;
    const tab = type
      .map(
        (s, i) =>
          '<button class="plain" aria-pressed="' +
          (i === index) +
          '" data-do="monitor" data-id="' +
          a.id +
          '" data-panel="' +
          i +
          '">' +
          icon(["board", "terminal", "settings", "branch"][i]) +
          s +
          "</button>",
      )
      .join("");
    let body = "";
    const pre = (lines) => '<pre id="console-output">' + esc(lines) + "</pre>";
    if (index === 0) {
      const source =
        state.demo && t?.state === "running"
          ? code.join("\n")
          : info?.diff || info?.result || info?.details || a.instructions;
      body =
        '<p class="muted">' +
        (state.demo
          ? "Illustrative demo · Read only"
          : info?.isolated
            ? "Sandbox running · See Terminal for activity. The patch appears after the run."
            : info?.liveError
              ? "Live diff unavailable · Showing assignment"
              : info?.live
                ? info.diff
                  ? "Live Git diff · Tracked files · Read only"
                  : "No tracked changes yet · Showing assignment"
                : info?.diff
                  ? "Git patch · Read only"
                  : "Assignment and findings · Read only") +
        "</p>";
      body += source
        ? '<pre id="console-output">' +
          source
            .split("\n")
            .map(
              (s, i) =>
                '<span class="' +
                (s.startsWith("+") ? "plus" : s.startsWith("-") ? "minus" : "") +
                '"><i>' +
                String(i + 1).padStart(3) +
                "</i> " +
                esc(s) +
                "</span>",
            )
            .join("\n") +
          "</pre>"
        : empty("No changes available. Completed edits appear here.");
    } else if (index === 1) body = pre(info?.log?.join("\n") || "Waiting for command output.");
    else if (index === 2)
      body =
        '<div class="console-grid">' +
        [
          ["Provider", providers[a.provider]],
          ["Model", a.model || "Default"],
          ["Access", a.access === "edit" ? "Edit worktree" : "Read only"],
          ["Task limit", a.timeout + " min"],
          ["Execution", Isolation.summary(info?.sandbox || a.sandbox)],
          ["Reviewer", state.workflow.reviewer || "You"],
          ["Desk", a.desk],
        ]
          .map(([k, v]) => '<div><span class="muted">' + k + "</span><b>" + esc(v) + "</b></div>")
          .join("") +
        "</div>" +
        pre(
          info?.log
            ?.filter((l) => /^(\$ |Edited |Read|Write|Glob|Grep|Bash|Edit|Starting )/.test(l))
            .join("\n") || "No tool calls recorded for this task.",
        );
    else
      body = pre(
        [info?.branch || state.branch, info?.folder, info?.commit, info?.diff || "No recorded patch."]
          .filter(Boolean)
          .join("\n"),
      );
    show(
      esc(a.name) + " · Desk " + a.desk,
      '<div class="line">' +
        badge(a) +
        '<span class="ellipsis">' +
        esc(t?.title || a.role) +
        '</span></div><div class="console-tabs">' +
        tab +
        "</div>" +
        body +
        '<div class="wrap">' +
        action("focus", "View desk", "", a.id) +
        action("edit", "Profile", "", a.id) +
        (t
          ? '<button data-task="' + t.id + '">Open task</button>'
          : action("assign", "Assign task", "", a.id)) +
        (t?.state === "review" ? action("review", "Code review", "primary", t.id) : "") +
        "</div>",
      true,
      updating,
    );
    const box = $("#console-output");
    if (box) box.scrollTop = index === 1 ? box.scrollHeight : updating ? keep || 0 : 0;
  }
  function clear() {
    clearTimeout(refreshID);
    selected = null;
    serial++;
  }
  function refresh() {
    if (selected && dialog.open && $(".console-tabs")) return open(selected.id, selected.index, true);
  }
  return { create, task, open, refresh, clear, details };
})();
