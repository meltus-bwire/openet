"use strict";
// Loaded on demand so activity updates never carry manifests or skill text.
const Stack = (() => {
  let items = [],
    found = [],
    revision = "",
    tab = "library",
    project = "",
    imported = [],
    scanInfo = "",
    stamp = 0;
  const listFields = ["skills", "domains", "mcp", "credentials"];
  const value = (k, v = "") => '<input name="' + k + '" value="' + esc(v) + '"';
  const portable = ({ id, agents, grants, source, ...t }) => t;
  const active = (t) =>
    items.find(
      (x) =>
        x.name.toLowerCase() === t.name.toLowerCase() &&
        x.category.toLowerCase() === t.category.toLowerCase() &&
        (x.version || "") === (t.version || ""),
    );
  function mount(title, html, wide = true) {
    inspected = dialogAgent = null;
    show(title, html, wide);
  }
  function button(text, key, css = "") {
    return '<button type="button" class="' + css + '" data-stack="' + key + '">' + text + "</button>";
  }
  async function open(focus = false) {
    project = state.selected;
    const id = ++stamp;
    mount("Project stack", '<p id="tech-loading">Reading ' + esc(state.repo) + "…</p>");
    try {
      const [saved, scan] = await Promise.all([
        api("stack"),
        api("discover").catch((e) => ({ warnings: [e.message] })),
      ]);
      if (!dialog.open || id !== stamp || project !== state.selected || !$("#tech-loading")) return;
      items = saved.entries || [];
      revision = saved.revision;
      found = scan.found || [];
      imported = [];
      scanInfo =
        (state.demo
          ? "Illustrative scan"
          : scan.head
            ? "Git · " + scan.head.slice(0, 8)
            : "Scan unavailable") +
        (scan.warnings?.length ? " · " + scan.warnings.slice(0, 3).join(" · ") : "");
      tab = items.length || !found.length ? "library" : "scan";
      render();
    } catch (e) {
      toast(e.message);
    }
  }
  function render() {
    const rows = tab === "scan" ? found : tab === "import" ? imported : items;
    mount(
      "Project stack",
      '<section id="registry"><div class="tech-head"><div><h3>' +
        esc(state.repo) +
        '</h3><small class="minor">' +
        esc(scanInfo) +
        "</small></div>" +
        button(icon("plus") + "Add technology", "add", "primary") +
        "</div>" +
        '<div class="tech-tabs">' +
        [
          ["library", "Configured", items.length],
          ["scan", "Detected", found.length],
          ...(imported.length ? [["import", "Imported", imported.length]] : []),
        ]
          .map(([key, label, count]) =>
            button(label + " <span>" + count + "</span>", key, key === tab ? "selected" : ""),
          )
          .join("") +
        "</div>" +
        '<div class="tech-filters"><input id="tech-query" type="search" aria-label="Find a technology" placeholder="Search technologies"><select aria-label="Category" id="tech-filter"><option value="">All categories</option>' +
        Array.from(new Set(rows.map((x) => x.category)))
          .sort()
          .map((x) => "<option>" + esc(x) + "</option>")
          .join("") +
        "</select></div>" +
        '<div id="tech-list"></div><p class="minor">' +
        (tab === "library"
          ? "Assign technologies to agents for their next run. Scope SBX services separately."
          : "Review suggestions individually. Scanning and importing grant no access.") +
        "</p>" +
        '<div class="wrap">' +
        button("Rescan", "refresh") +
        button("Import JSON", "load") +
        '<input id="tech-upload" type="file" accept=".json" hidden>' +
        (items.length ? button(icon("download") + "Export stack", "export") : "") +
        '</div><p class="minor">Share definitions in <code>.bitcrew/stack.json</code>. Assignments and approvals stay local.</p></section>',
    );
    function draw() {
      const q = $("#tech-query").value.toLowerCase(),
        cat = $("#tech-filter").value;
      const html = rows
        .map((t, i) => {
          if (
            (cat && t.category !== cat) ||
            ![t.name, t.category, t.version, t.source].join(" ").toLowerCase().includes(q)
          )
            return "";
          const saved = tab === "library" ? t : active(t),
            people = (saved?.agents || []).map(who);
          const desc =
            tab === "library"
              ? (people.length
                  ? people.slice(0, 3).join(", ") + (people.length > 3 ? " +" + (people.length - 3) : "")
                  : "Unassigned") +
                (t.grants?.length
                  ? " · " + t.grants.length + (t.grants.length === 1 ? " SBX grant" : " SBX grants")
                  : "")
              : t.source;
          return (
            '<article class="tech-item"><span class="tech-monogram">' +
            esc(Array.from(t.name)[0]?.toUpperCase()) +
            "</span><div><strong>" +
            esc(t.name) +
            "</strong> <small>" +
            esc(t.version) +
            '</small><div class="minor">' +
            esc(t.category) +
            " · " +
            esc(desc) +
            "</div></div>" +
            button(saved ? (tab === "library" ? "Manage" : "Configured") : "Review", "item-" + i, "tiny") +
            "</article>"
          );
        })
        .join("");
      $("#tech-list").innerHTML =
        html ||
        empty(
          rows.length
            ? "No matching technologies."
            : "Add your own technology or review detected dependencies.",
        );
    }
    $("#tech-query").oninput = $("#tech-filter").onchange = draw;
    draw();
    $("#tech-upload").onchange = async (e) => {
      try {
        const f = e.target.files[0];
        if (!f) return;
        if (f.size > 262144) throw Error();
        const data = JSON.parse(await f.text());
        if (data.format !== 1 || !Array.isArray(data.stack) || !data.stack.length || data.stack.length > 500)
          throw Error();
        const parsed = data.stack.map((x) => {
          if (
            typeof x?.name !== "string" ||
            typeof x?.category !== "string" ||
            !listFields.every(
              (k) => !x[k] || (Array.isArray(x[k]) && x[k].every((y) => typeof y === "string")),
            )
          )
            throw Error();
          const y = { source: f.name };
          for (const k of [
            "name",
            "category",
            "version",
            "documentation",
            "install",
            "test",
            "runtime",
            ...listFields,
          ]) {
            if (x[k] && !(listFields.includes(k) || typeof x[k] === "string")) throw Error();
            y[k] = x[k];
          }
          return y;
        });
        imported = parsed;
        tab = "import";
        render();
      } catch {
        toast("Use a format 1 stack.json file with up to 500 entries and 256 KiB.");
      }
    };
    $("#registry").onclick = (e) => {
      const key = e.target.closest("[data-stack]")?.dataset.stack;
      if (!key) return;
      if (key.startsWith("item-")) {
        const t = rows[Number(key.slice(5))];
        edit(active(t) || t);
        return;
      }
      if (key === "add") return edit({});
      if (key === "refresh") return open();
      if (key === "load") return $("#tech-upload").click();
      if (key === "export") {
        const a = document.createElement("a");
        a.href = URL.createObjectURL(
          new Blob([JSON.stringify({ format: 1, stack: items.map(portable) }, null, 2) + "\n"], {
            type: "application/json",
          }),
        );
        a.download = "stack.json";
        a.click();
        setTimeout(() => URL.revokeObjectURL(a.href), 1000);
        return;
      }
      tab = key;
      render();
    };
  }
  function edit(t) {
    const input = (label, k, hint, attrs = "") =>
      "<label>" + label + value(k, t[k]) + ' placeholder="' + esc(hint) + '" ' + attrs + "></label>";
    const lines = (label, k, hint) =>
      "<label>" +
      label +
      '<textarea name="' +
      k +
      '" rows="2" placeholder="' +
      esc(hint) +
      '">' +
      esc((t[k] || []).join("\n")) +
      "</textarea></label>";
    const has = t.domains?.length || t.mcp?.length || t.credentials?.length;
    const environments = {
      "": "Any environment",
      native: "Native",
      docker: "Docker container",
      sbx: "Docker SBX",
      ...extras("runtime"),
    };
    mount(
      t.id ? "Manage technology" : "Add technology",
      '<form id="tech-form">' +
        '<div class="tech-fields">' +
        input("Technology", "name", "Internal SDK", 'required maxlength="80" autofocus') +
        input("Category", "category", "Any category", 'list="categories" required maxlength="52"') +
        input("Version or constraint", "version", "Optional", 'maxlength="100"') +
        "<label>Required environment" +
        field("runtime", environments, t.runtime || "") +
        "</label></div>" +
        '<datalist id="categories">' +
        [...new Set([...items, ...found].map((x) => x.category))]
          .map((x) => '<option value="' + esc(x) + '"></option>')
          .join("") +
        "</datalist>" +
        "<details " +
        (t.documentation || t.skills?.length || t.install || t.test ? "open" : "") +
        '><summary>Documentation, skills and commands</summary><div class="tech-section">' +
        input("Documentation", "documentation", "docs/sdk.md or https://…") +
        lines("Skill files · one per line", "skills", ".agents/skills/example/SKILL.md") +
        '<div class="tech-fields">' +
        input("Installation hint", "install", "npm ci") +
        input("Test command", "test", "npm test") +
        '</div><small class="minor">Agents receive the selected Markdown and command hints. Bitcrew never executes these strings itself. Use trusted content only.</small></div></details>' +
        "<details " +
        (has ? "open" : "") +
        '><summary>Sandbox services</summary><div class="tech-section">' +
        lines("Allowed domains", "domains", "api.example.com") +
        lines("Registered SBX MCP servers", "mcp", "dev-tools") +
        lines("Credential references", "credentials", "github=BITCREW_SECRET_GITHUB_DEV") +
        '<small class="minor">One per line. Enter names only. Keep secret values in the environment that starts Bitcrew. SBX applies these additional services to approved edit runs only. Machine-wide rules still apply.</small></div></details>' +
        '<div class="tech-head"><h4>Agent access</h4>' +
        (state.agents.length ? button("Assign all", "all", "tiny") : "") +
        "</div>" +
        (state.agents.length
          ? '<div id="assignments">' +
            state.agents
              .map((a) => {
                const capable =
                  a.sandbox?.mode === "sbx" && a.access === "edit" && !a.sandbox.keep && !a.sandbox.reuse;
                return (
                  '<div class="tech-member"><label class="check"><input type="checkbox" name="members" value="' +
                  a.id +
                  '" ' +
                  (t.agents?.includes(a.id) ? "checked" : "") +
                  ">" +
                  esc(a.name) +
                  ' <small class="minor">' +
                  esc(a.role) +
                  "</small></label>" +
                  (capable
                    ? '<label class="check"><input type="checkbox" name="grants" value="' +
                      a.id +
                      '" ' +
                      (t.grants?.includes(a.id) ? "checked" : "") +
                      ">Allow services</label>"
                    : '<small class="minor">Context only</small>') +
                  "</div>"
                );
              })
              .join("") +
            "</div>"
          : '<p class="minor">Create an agent to assign this entry later.</p>') +
        '<small class="minor">Service access requires an SBX edit agent with automatic cleanup. Changes apply to new runs.</small>' +
        '<div class="foot">' +
        (t.id ? button("Remove", "remove", "danger") : "") +
        button("Back", "back") +
        '<button type="submit" class="primary">Save technology</button></div></form>',
    );
    const f = $("#tech-form");
    function refresh() {
      const ext = ["domains", "mcp", "credentials"].some((k) => f.elements[k].value.trim());
      for (const box of f.querySelectorAll("[name=grants]")) {
        box.disabled = !ext || !box.closest(".tech-member").querySelector("[name=members]").checked;
        if (box.disabled) box.checked = false;
      }
    }
    f.oninput = (e) => {
      if (["domains", "mcp", "credentials"].includes(e.target.name))
        for (const x of f.querySelectorAll("[name=grants]")) x.checked = false;
      refresh();
    };
    refresh();
    async function save(body) {
      if (project !== state.selected) return;
      if (await mutate({ ...body, revision })) {
        await open();
      }
    }
    f.onclick = (e) => {
      const el = e.target.closest("[data-stack]"),
        key = el?.dataset.stack;
      if (key === "back") render();
      if (key === "all") {
        for (const x of f.querySelectorAll("[name=members]")) x.checked = true;
        refresh();
      }
      if (key === "remove") {
        el.dataset.stack = "confirm";
        el.textContent = "Confirm removal";
      }
      if (key === "confirm") save({ action: "stack-remove", binding: { id: t.id } });
    };
    f.onsubmit = (e) => {
      e.preventDefault();
      e.stopPropagation();
      const data = new FormData(f),
        b = {
          id: t.id || "",
          agents: data.getAll("members").map(Number),
          grants: data.getAll("grants").map(Number),
        };
      for (const k of ["name", "category", "version", "runtime", "documentation", "install", "test"])
        b[k] = data.get(k).trim();
      for (const k of listFields)
        b[k] = [
          ...new Set(
            data
              .get(k)
              .split("\n")
              .map((x) => x.trim())
              .filter(Boolean),
          ),
        ];
      if (b.grants.length) {
        for (const x of f.elements) x.disabled = true;
        const box = document.createElement("div");
        box.className = "note";
        box.textContent =
          "Allow " +
          [...b.domains, ...b.mcp, ...b.credentials].join(", ") +
          " for " +
          b.grants.map(who).join(", ") +
          " on future SBX edits?";
        box.insertAdjacentHTML(
          "beforeend",
          '<div class="foot">' +
            button("Go back", "cancel-grant") +
            button("Authorize and save", "allow", "primary") +
            "</div>",
        );
        box.onclick = (e) => {
          const k = e.target.dataset.stack;
          if (k === "cancel-grant") {
            box.remove();
            for (const x of f.elements) x.disabled = false;
            refresh();
          }
          if (k === "allow") save({ action: "stack-save", binding: b });
        };
        f.append(box);
        box.scrollIntoView({ block: "nearest" });
        return;
      }
      save({ action: "stack-save", binding: b });
    };
  }
  function extras(kind) {
    return Object.fromEntries(
      Object.entries(state.extensions || {})
        .filter(([id, k]) => k === kind)
        .map(([id]) => [id, id]),
    );
  }
  function tools(t) {
    if (!t.commit || !["review", "done"].includes(t.state)) return "";
    return Object.entries(state.extensions)
      .filter(([id, k]) => ["review", "forge"].includes(k) || (k === "deploy" && t.state === "done"))
      .map(([id, k]) => action("extension", esc(k + " · " + id), "", id))
      .join("");
  }
  async function invoke(id) {
    const task = inspected;
    if (!task) return;
    const t = await api("tasks/" + task);
    if (inspected !== task) return;
    mount(
      "Run " + esc(id),
      "<p>This trusted " +
        esc(state.extensions[id]) +
        " adapter runs locally in the task worktree. It can send data or change external systems with your account.</p><code>" +
        esc(t.commit) +
        '</code><button id="run-ext" class="primary">Run adapter</button>',
      false,
    );
    $("#run-ext").onclick = async (e) => {
      e.target.disabled = true;
      e.target.textContent = "Running…";
      try {
        const data = await api("extension", { id, task, commit: t.commit, confirm: true });
        if ($("#run-ext") === e.target && dialog.open) mount(esc(id), "<pre>" + esc(data.result) + "</pre>");
      } catch (err) {
        toast(err.message);
        e.target.disabled = false;
        e.target.textContent = "Retry";
      }
    };
  }
  return { open, extras, tools, invoke };
})();
