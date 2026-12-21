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
  const type = ["Editor", "Activity", "Tools", "Git"];
  function task(agent) {
    const order = ["running", "review", "failed", "queued", "done"];
    const list = state.tasks.filter((task) => task.agent === agent.id && task.state !== stateCanceled).reverse();
    return order.map((status) => list.find((task) => task.state === status)).find(Boolean);
  }
  function project(el, screen, width, height) {
    const [[cornerAX, cornerAY], [cornerBX, cornerBY], [cornerCX, cornerCY], [cornerDX, cornerDY]] = corners[screen];
    const edgeBX = cornerBX - cornerCX,
      edgeDX = cornerDX - cornerCX,
      edgeBY = cornerBY - cornerCY,
      edgeDY = cornerDY - cornerCY,
      det = edgeBX * edgeDY - edgeDX * edgeBY;
    const sumX = cornerAX - cornerBX + cornerCX - cornerDX,
      sumY = cornerAY - cornerBY + cornerCY - cornerDY,
      perspectiveX = (sumX * edgeDY - edgeDX * sumY) / det,
      perspectiveY = (edgeBX * sumY - sumX * edgeBY) / det;
    const sx = el.parentElement.clientWidth / projectClientWidthDivisor,
      sy = el.parentElement.clientHeight / projectClientHeightDivisor;
    const matrix = [
      ((cornerBX - cornerAX + perspectiveX * cornerBX) * sx) / width,
      ((cornerBY - cornerAY + perspectiveX * cornerBY) * sy) / width,
      0,
      perspectiveX / width,
      ((cornerDX - cornerAX + perspectiveY * cornerDX) * sx) / height,
      ((cornerDY - cornerAY + perspectiveY * cornerDY) * sy) / height,
      0,
      perspectiveY / height,
      0,
      0,
      1,
      0,
      cornerAX * sx,
      cornerAY * sy,
      0,
      1,
    ];
    el.style.transform = "matrix3d(" + matrix.join(",") + ")";
  }
  function create(agent, index, info) {
    const width = [createValueItem1, createValueItem2, createValueItem3][index],
      height = [createValueItem1Value, createValueItem2Value, createValueItem3Value][index];
    const button = document.createElement(tagButton),
      canvas = document.createElement(tagCanvas);
    button.className = classNameScreen;
    button.dataset.do = doMonitor;
    button.dataset.id = agent.id;
    button.dataset.panel = index;
    button.title = agent.name + " · " + type[index] + " · Desk " + agent.desk;
    button.setAttribute(attributeAriaLabel, button.title);
    button.style.width = width + widthPx;
    button.style.height = height + heightPx;
    canvas.width = width;
    canvas.height = height;
    button.append(canvas);
    queryElement("#shoulder").append(button);
    const layout = () => project(button, index, width, height);
    layout();
    const graphics = canvas.getContext(contextKind2d, { alpha: false }),
      color = "#a6ceff",
      demo = state.demo;
    const ink = (paint, left, top, width, height) => {
      graphics.fillStyle = paint;
      graphics.fillRect(left, top, width, height);
    };
    const txt = (text, left, top, paint = "#ddedff", size = txtSizeDefault) => {
      graphics.font = "600 " + size + "px monospace";
      graphics.fillStyle = paint;
      if (top === txtTop) graphics.fillText(text, left, top, width - left - txtOffset);
      else graphics.fillText(text, left, top);
    };
    const log = info?.log || [];
    let patch, lines, sidebar, last;
    function setPatch(diff) {
      patch = diff;
      last = -1;
      lines = patch
        ? patch.split("\n")
        : demo && Actors.active(agent)
          ? code
          : [
              info?.title || "No assignment",
              ...(info?.details || agent.role).split("\n"),
              ...(info?.result || "").split("\n"),
            ];
      sidebar = patch
        ? [sidebarChanges, ...lines.filter((line) => line.startsWith("+++ b/")).map((line) => line.slice(setPatchSliceStart))]
        : demo
          ? [sidebarSrc, sidebarSession, sidebarRoutes, sidebarServer, sidebarApi, sidebarTests]
          : [sidebarProject, state.repo, info?.id || sidebarIdle, agent.provider];
    }
    setPatch(info?.diff);
    function paint(task, work) {
      const step = Math.floor(task * paintTaskFactor + agent.id * paintIdFactor);
      if (last >= 0 && (!work || last === step || index === paintIndex)) return;
      last = step;
      ink(index === 1 ? "#101b2d" : "#18243b", 0, 0, width, height);
      ink(Branding.chrome, 0, 0, width, paintInkHeight);
      for (let row = 0; row < paintRowLimit; row++) {
        graphics.fillStyle = ["#ff877b", "#ffe384", "#67f2b5"][row];
        graphics.beginPath();
        graphics.arc(paintOffset5 + paintRowFactor * row, paintArcCenterY, paintArcRadius, 0, paintArcEndAngle);
        graphics.fill();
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
        paintTxtLeft,
        paintTxtTop,
        "#eef0ff",
        paintTxtSize,
      );
      if (index === 0) {
        ink("#213047", 0, paintInkTop, paintInkWidth, height);
        for (let row = 0; row < sidebar.length && row < paintRowLimitValue; row++) {
          ink(row % paintRowCycle === 0 ? color : "#9e8cdf", paintInkLeft, paintOffset6 + paintRowFactorValue * row, paintInkWidthValue, paintInkHeightValue);
          txt(sidebar[row].slice(0, paintSliceEnd), paintTxtLeftValue, paintOffset7 + paintRowFactor2 * row, "#b8ccea", paintTxtSizeValue);
        }
        ink(Branding.color, paintInkLeftValue, paintInkTop, paintInkWidth2, paintInkHeight2);
        txt(info?.id || textWorkspace, paintTxtLeft2, paintTxtTop, color, paintTxtSize2);
        const typing = work && demo && !patch,
          cursor = typing ? Math.floor(step / paintStepDivisor) % lines.length : 0;
        for (let row = 0; row < paintRowLimit2; row++) {
          const id = typing ? (cursor + row) % lines.length : row;
          if (id >= lines.length) break;
          const current = row === paintRow && typing,
            rowTop = paintOffset8 + paintRowFactor3 * row;
          const line = lines[id];
          if (current) ink("#3a527b", paintInkLeft2, rowTop - paintRowTopOffset, paintInkWidth3, paintInkHeight3);
          if (patch && /^[+-]/.test(line)) ink(line[0] === "+" ? "#145849" : "#7b334b", paintInkLeft2, rowTop - paintRowTopOffset, paintInkWidth3, paintInkHeight3);
          txt(String(id + 1), paintTxtLeft3, rowTop, "#9fb1ca");
          let cursorX = paintCursorX;
          const visible = current
            ? line.slice(0, 1 + Math.floor((line.length * ((step % paintStepCycle) + 1)) / paintDivisor))
            : line;
          visible
            .slice(0, paintSliceEndValue)
            .split(/(\s+)/)
            .forEach((word, wordIndex) => {
              if (word.trim()) txt(word, cursorX, rowTop, typing ? palette[(wordIndex + id) % paintCycle3] : "#e0e9ff", paintTxtSize2);
              cursorX += word.length * paintLengthFactor;
            });
          if (current && step % paintStepCycleValue < paintLimitValue) ink("#e6ff85", cursorX, rowTop - paintRowTopOffsetValue, paintInkWidth4, paintInkHeight4);
        }
        ink(Branding.color, 0, height - paintHeightOffset, width, paintInkHeight5);
        txt(agent.name + "   ·   " + agent.status, paintTxtLeft4, height - paintHeightOffsetValue, "#ffffff", paintTxtSize2);
      } else if (index === 1) {
        const extra =
          demo && work
            ? [
                "$ git status",
                "  " + (agent.lead ? leadPlanning : textEditing),
                "$ " + agent.provider + " exec",
                "  " + (info?.id || ""),
              ]
            : [];
        const rows = log
          .concat(extra)
          .flatMap((line) => line.match(/.{1,25}/g) || [])
          .slice(-paintSliceStart);
        rows.forEach((line, row) =>
          txt(line, paintTxtLeft5, paintOffset7 + row * paintRowFactor4, row === 0 || line.startsWith("$") ? "#69ffc5" : "#bed5fb"),
        );
        txt("> " + agent.provider, paintTxtLeft5, paintTxtTopValue, "#61f6ca", paintTxtSize);
        if (work && step % paintStepCycle2 < paintLimit2) ink("#ffffff", paintInkLeft3, paintInkTopValue, paintInkWidth5, paintInkHeight4);
      } else {
        [
          providers[agent.provider],
          agent.access === accessEdit ? "Git worktree" : "Read only",
          info?.state === stateReview ? "Review · " + (state.workflow.reviewer || textYou) : agent.status,
        ].forEach((label, row) => {
          ink([color, "#6ff2cd", "#ffb1b8"][row], paintInkLeft4, paintOffset9 + paintRowFactor5 * row, paintInkWidth6, paintInkHeight6);
          txt(label, paintTxtLeft6, paintOffset10 + paintRowFactor5 * row, "#ecf5ff", paintTxtSize3);
        });
      }
      const shine = graphics.createLinearGradient(0, 0, width, height);
      shine.addColorStop(0, "#78dcff20");
      shine.addColorStop(paintAddColorStopPositionValue, "#ffffff00");
      graphics.fillStyle = shine;
      graphics.fillRect(0, 0, width, height);
    }
    return { paint, layout, setPatch };
  }
  async function details(task) {
    if (!task) return null;
    const info = await api(idTasks + task.id);
    if (!state.demo && info.state === stateRunning && info.access === accessEdit) {
      if ((state.environments || []).some((environment) => environment.isolated && environment.id === info.sandbox?.mode))
        return { ...info, isolated: true };
      try {
        const live = await api(idLive + task.id);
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
    const member = agent(id);
    if (!member) {
      if (updating) closeDialog();
      return;
    }
    const assignment = task(member),
      ticket = ++serial;
    selected = { id, index };
    const info = await details(assignment);
    if (ticket !== serial || selected?.id !== id || (updating && !dialog.open)) return;
    clearTimeout(refreshID);
    if (!state.demo && index === 0 && info?.state === stateRunning && info.access === accessEdit && !info.isolated) {
      refreshID = setTimeout(() => {
        if (!document.hidden) refresh()?.catch((error) => toast(error.message));
      }, openSetTimeoutDelay);
    }
    const keep = queryElement("#console-output")?.scrollTop;
    const tab = type
      .map(
        (section, sectionIndex) =>
          '<button class="plain" aria-pressed="' +
          (sectionIndex === index) +
          '" data-do="monitor" data-id="' +
          member.id +
          '" data-panel="' +
          sectionIndex +
          '">' +
          icon([textBoard, textTerminal, textSettings, textBranch][sectionIndex]) +
          section +
          "</button>",
      )
      .join("");
    let body = "";
    const pre = (lines) => '<pre id="console-output">' + esc(lines) + "</pre>";
    if (index === 0) {
      const source =
        state.demo && assignment?.state === stateRunning
          ? code.join("\n")
          : info?.diff || info?.result || info?.details || member.instructions;
      body =
        '<p class="muted">' +
        (state.demo
          ? "Illustrative demo · Read only"
          : info?.isolated
            ? "Sandbox running · See Activity for progress. The patch appears after the run."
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
              (section, sectionIndex) =>
                '<span class="' +
                (section.startsWith("+") ? startsWithPlus : section.startsWith("-") ? startsWithMinus : "") +
                '"><i>' +
                String(sectionIndex + 1).padStart(openPadStartLength) +
                "</i> " +
                esc(section) +
                "</span>",
            )
            .join("\n") +
          "</pre>"
        : empty("No changes available. Completed edits appear here.");
    } else if (index === 1) body = pre(info?.log?.join("\n") || "Waiting for command output.");
    else if (index === openIndex)
      body =
        '<div class="console-grid">' +
        [
          [textProvider, providers[member.provider]],
          [textModel, member.model || textDefault],
          [textAccess, member.access === accessEdit ? "Edit worktree" : "Read only"],
          ["Task limit", member.timeout + " min"],
          [textExecution, Isolation.summary(info?.sandbox || member.sandbox)],
          [textReviewer, state.workflow.reviewer || textYou],
          [textDesk, member.desk],
        ]
          .map(([label, value]) => '<div><span class="muted">' + label + "</span><b>" + esc(value) + "</b></div>")
          .join("") +
        "</div>" +
        pre(
          info?.log
            ?.filter((line) => /^(\$ |Edited |Read|Write|Glob|Grep|Bash|Edit|Starting )/.test(line))
            .join("\n") || "No tool calls recorded for this task.",
        );
    else
      body = pre(
        [info?.branch || state.branch, info?.folder, info?.commit, info?.diff || "No recorded patch."]
          .filter(Boolean)
          .join("\n"),
      );
    show(
      esc(member.name) + " · Desk " + member.desk,
      '<div class="line">' +
        badge(member) +
        '<span class="ellipsis">' +
        esc(assignment?.title || member.role) +
        '</span></div><div class="console-tabs">' +
        tab +
        "</div>" +
        body +
        '<div class="wrap">' +
        action(keyFocus, "View desk", "", member.id) +
        action(keyEdit, txtProfile, "", member.id) +
        Terminals.button(member.id) +
        (assignment
          ? '<button data-task="' + assignment.id + '">Open task</button>'
          : action(keyAssign, "Assign task", "", member.id)) +
        (assignment?.state === stateReview ? action(keyReview, "Code review", cssPrimary, assignment.id) : "") +
        "</div>",
      true,
      updating,
    );
    const box = queryElement("#console-output");
    if (box) box.scrollTop = index === 1 ? box.scrollHeight : updating ? keep || 0 : 0;
  }
  function clear() {
    clearTimeout(refreshID);
    selected = null;
    serial++;
  }
  function refresh() {
    if (selected && dialog.open && queryElement(".console-tabs")) return open(selected.id, selected.index, true);
  }
  return { create, task, open, refresh, clear, details };
})();
