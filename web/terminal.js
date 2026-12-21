"use strict";
const Terminals = (() => {
  const openPath = "terminal/open";
  const inputPath = "terminal/input";
  const resizePath = "terminal/resize";
  const closePath = "terminal/close";
  const streamPath = "/api/terminal/stream/";
  const shellKey = "shell";
  const hostKey = "terminal";
  const freshKey = "terminal-fresh";
  const endKey = "terminal-end";
  const sizeKey = "terminal-size";
  const hideKey = "terminal-hide";
  const liveKey = "live-terminal";
  const finishKey = "terminal-finish";
  const finishPath = "terminal/finish";
  const liveSuffix = " · live run";
  const liveLabel = "Live terminal";
  const finishedNotice = "[task finished. Openet is collecting the changes for review.]";
  const checkedAttribute = "checked";
  const tallClass = "tall";
  const hostTitle = "Terminal";
  const shellSuffix = " · shell";
  const shellLabel = "Shell";
  const iconName = "terminal";
  const copyKey = "c";
  const pasteKey = "v";
  const keyDownEvent = "keydown";
  const submitEvent = "submit";
  const fitDelay = 120;
  const fontSize = 13;
  const scrollbackLines = 5000;
  const fontFamily = 'ui-monospace, "Cascadia Mono", Consolas, Menlo, monospace';
  const theme = { background: "#0b0b10", foreground: "#f3f2fa", cursor: "#b199ff", selectionBackground: "#9872fb66" };
  const dimStyle = "\x1b[2m";
  const errorStyle = "\x1b[31m";
  const resetStyle = "\x1b[0m";
  const lineBreak = "\r\n";
  const closedNotice = "[shell closed. Press New shell to open another.]";
  const streamFailure = "The shell output stream stopped. Press New shell to open another.";
  let display = null;
  let fitting = null;
  let session = null;
  let watcher = null;
  let sending = Promise.resolve();
  let agentID = 0;
  let live = false;
  let fitTimer = 0;
  const panel = () => queryElement("#terminal-panel");
  const folderForm = () => queryElement("#terminal-folder");
  const notice = (style, text) => display.write(lineBreak + style + text + resetStyle + lineBreak);
  function send(data) {
    if (!session) return;
    const id = session;
    sending = sending.then(() => api(inputPath, { id, data })).catch(() => {});
  }
  function keys(event) {
    if (event.type !== keyDownEvent || !event.ctrlKey || event.altKey || event.metaKey) return true;
    const key = event.key.toLowerCase();
    if (key === copyKey && (event.shiftKey || display.hasSelection())) {
      navigator.clipboard.writeText(display.getSelection()).catch(() => {});
      display.clearSelection();
      return false;
    }
    return !(key === pasteKey && !event.shiftKey);
  }
  function prepare() {
    if (display) return;
    display = new Terminal({ cursorBlink: true, fontSize, fontFamily, scrollback: scrollbackLines, theme });
    fitting = new FitAddon.FitAddon();
    display.loadAddon(fitting);
    display.open(queryElement("#terminal-screen"));
    display.onData(send);
    display.attachCustomKeyEventHandler(keys);
    display.onResize(({ cols: columns, rows }) => {
      if (session) api(resizePath, { id: session, columns, rows }).catch(() => {});
    });
    new ResizeObserver(() => {
      clearTimeout(fitTimer);
      fitTimer = setTimeout(() => !panel().hidden && fitting.fit(), fitDelay);
    }).observe(queryElement("#terminal-screen"));
    folderForm().addEventListener(submitEvent, (event) => {
      event.preventDefault();
      event.stopPropagation();
      open(0, true);
    });
  }
  function stopWatching() {
    watcher?.abort();
    watcher = null;
  }
  async function watch(id) {
    const control = new AbortController();
    watcher = control;
    try {
      const response = await fetch(streamPath + id, { headers: requestHeaders(), signal: control.signal });
      if (!response.ok) throw new Error(streamFailure);
      const reader = response.body.getReader();
      for (;;) {
        const { value, done } = await reader.read();
        if (done) break;
        display.write(value);
      }
      if (session === id) {
        session = null;
        notice(dimStyle, closedNotice);
      }
    } catch (error) {
      if (!control.signal.aborted) notice(errorStyle, error.message);
    }
  }
  async function open(agent = 0, fresh = false, run = false) {
    agentID = Number(agent) || 0;
    live = run;
    panel().hidden = false;
    folderForm().hidden = agentID !== 0;
    queryElement('[data-do="' + finishKey + '"]').hidden = !live;
    queryElement('[data-do="' + freshKey + '"]').hidden = live;
    queryElement("#terminal-title").textContent = hostTitle;
    prepare();
    stopWatching();
    session = null;
    display.reset();
    fitting.fit();
    try {
      const opened = await api(openPath, {
        agent: agentID,
        folder: agentID ? "" : folderForm().elements.folder.value,
        columns: display.cols,
        rows: display.rows,
        fresh,
        live,
      });
      session = opened.id;
      queryElement("#terminal-title").textContent = agentID ? opened.title + (live ? liveSuffix : shellSuffix) : hostTitle;
      watch(opened.id);
      display.focus();
    } catch (error) {
      notice(errorStyle, error.message);
    }
  }
  function hide() {
    stopWatching();
    panel().hidden = true;
  }
  async function end() {
    const id = session;
    session = null;
    hide();
    if (id) await api(closePath, { id }).catch(() => {});
  }
  async function finish() {
    if (!session) return;
    try {
      await api(finishPath, { id: session });
      notice(dimStyle, finishedNotice);
    } catch (error) {
      notice(errorStyle, error.message);
    }
  }
  const actions = {
    [liveKey]: (id) => {
      closeDialog();
      return open(id, false, true);
    },
    [finishKey]: finish,
    [shellKey]: (id) => {
      closeDialog();
      return open(id);
    },
    [hostKey]: () => open(0),
    [freshKey]: () => open(agentID, true, live),
    [endKey]: end,
    [sizeKey]: () => {
      panel().classList.toggle(tallClass);
      display.focus();
    },
    [hideKey]: hide,
  };
  const handles = (key) => key in actions;
  const act = (key, id) => actions[key](id);
  const button = (id) => (state.demo ? "" : action(shellKey, icon(iconName) + shellLabel, "", id));
  const liveButton = (member) => (member.interactive && !state.demo ? action(liveKey, icon(iconName) + liveLabel, "", member.id) : "");
  function option(draft) {
    const supported = (state.catalog || []).filter((definition) => definition.interactive).map((definition) => definition.label);
    if (!supported.length || state.demo) return "";
    return (
      '<label class="check"><input type="checkbox" name="interactive" ' +
      (draft.interactive ? checkedAttribute : "") +
      ">Interactive runs · coding tasks run in a live terminal you can type into (" +
      esc(supported.join(", ")) +
      ", edit access)</label>"
    );
  }
  return { handles, act, button, liveButton, option };
})();
