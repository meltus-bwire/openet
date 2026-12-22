"use strict";
const Stack = (() => {
  let items = [],
    found = [],
    revision = "",
    officeItems = [],
    officeRevision = "",
    tab = tabLibrary,
    project = "",
    imported = [],
    scanInfo = "",
    stamp = 0;
  const listFields = ["skills", "domains", "mcp", "credentials"];
  const officeLabel = "Whole office";
  const officeServices = " · services allowed";
  const officeAudience = "every SBX edit agent in every project";
  const scopeLabels = { project: "This project", office: officeLabel };
  const library = () => [...items, ...officeItems.map((entry) => ({ ...entry, office: true }))];
  const value = (field, content = "") => '<input name="' + field + '" value="' + esc(content) + '"';
  const portable = ({ id, agents, grants, source, ...technology }) => technology;
  const active = (technology) =>
    items.find(
      (entry) =>
        entry.name.toLowerCase() === technology.name.toLowerCase() &&
        entry.category.toLowerCase() === technology.category.toLowerCase() &&
        (entry.version || "") === (technology.version || ""),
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
        api(pathStack),
        api(pathDiscover).catch((error) => ({ warnings: [error.message] })),
      ]);
      if (!dialog.open || id !== stamp || project !== state.selected || !queryElement("#tech-loading")) return;
      items = saved.entries || [];
      revision = saved.revision;
      officeItems = saved.office?.entries || [];
      officeRevision = saved.office?.revision || "";
      found = scan.found || [];
      imported = [];
      scanInfo =
        (state.demo
          ? "Illustrative scan"
          : scan.head
            ? "Git · " + scan.head.slice(0, openSliceEnd)
            : "Scan unavailable") +
        (scan.warnings?.length ? " · " + scan.warnings.slice(0, openSliceEndValue).join(" · ") : "");
      tab = library().length || !found.length ? tabLibrary : tabScan;
      render();
    } catch (error) {
      toast(error.message);
    }
  }
  function render() {
    const rows = tab === tabScan ? found : tab === tabImport ? imported : library();
    mount(
      "Project stack",
      '<section id="registry"><div class="tech-head"><div><h3>' +
        esc(state.repo) +
        '</h3><small class="minor">' +
        esc(scanInfo) +
        "</small></div>" +
        button(icon(namePlus) + "Add technology", keyAdd, cssPrimary) +
        "</div>" +
        '<div class="tech-tabs">' +
        [
          [textLibrary, textConfigured, library().length],
          [textScan, textDetected, found.length],
          ...(imported.length ? [[textImport, textImported, imported.length]] : []),
        ]
          .map(([key, label, count]) =>
            button(label + " <span>" + count + "</span>", key, key === tab ? cssSelected : ""),
          )
          .join("") +
        "</div>" +
        '<div class="tech-filters"><input id="tech-query" type="search" aria-label="Find a technology" placeholder="Search technologies"><select aria-label="Category" id="tech-filter"><option value="">All categories</option>' +
        Array.from(new Set(rows.map((row) => row.category)))
          .sort()
          .map((category) => "<option>" + esc(category) + "</option>")
          .join("") +
        "</select></div>" +
        '<div id="tech-list"></div><p class="minor">' +
        (tab === tabLibrary
          ? "Assign technologies to agents for their next run. Scope SBX services separately."
          : "Review suggestions individually. Scanning and importing grant no access.") +
        "</p>" +
        '<div class="wrap">' +
        button(textRescan, keyRefresh) +
        button("Import JSON", keyLoad) +
        '<input id="tech-upload" type="file" accept=".json" hidden>' +
        (items.length ? button(icon(nameDownload) + "Export stack", keyExport) : "") +
        '</div><p class="minor">Share definitions in <code>.openet/stack.json</code>. Assignments and approvals stay local.</p></section>',
    );
    function draw() {
      const term = queryElement("#tech-query").value.toLowerCase(),
        cat = queryElement("#tech-filter").value;
      const html = rows
        .map((technology, index) => {
          if (
            (cat && technology.category !== cat) ||
            ![technology.name, technology.category, technology.version, technology.source].join(" ").toLowerCase().includes(term)
          )
            return "";
          const saved = tab === tabLibrary ? technology : active(technology),
            people = (saved?.agents || []).map(who);
          const desc = technology.office
            ? officeLabel + (technology.grant ? officeServices : "")
            : tab === tabLibrary
              ? (people.length
                  ? people.slice(0, drawSliceEnd).join(", ") + (people.length > drawLengthLimit ? " +" + (people.length - drawLengthOffset) : "")
                  : textUnassigned) +
                (technology.grants?.length
                  ? " · " + technology.grants.length + (technology.grants.length === 1 ? " SBX grant" : " SBX grants")
                  : "")
              : technology.source;
          return (
            '<article class="tech-item"><span class="tech-monogram">' +
            esc(Array.from(technology.name)[0]?.toUpperCase()) +
            "</span><div><strong>" +
            esc(technology.name) +
            "</strong> <small>" +
            esc(technology.version) +
            '</small><div class="minor">' +
            esc(technology.category) +
            " · " +
            esc(desc) +
            "</div></div>" +
            button(saved ? (tab === tabLibrary ? textManage : textConfigured) : textReview2, indexItem + index, cssTiny) +
            "</article>"
          );
        })
        .join("");
      queryElement("#tech-list").innerHTML =
        html ||
        empty(
          rows.length
            ? "No matching technologies."
            : "Add your own technology or review detected dependencies.",
        );
    }
    queryElement("#tech-query").oninput = queryElement("#tech-filter").onchange = draw;
    draw();
    queryElement("#tech-upload").onchange = async (event) => {
      try {
        const file = event.target.files[0];
        if (!file) return;
        if (file.size > onchangeSizeLimit) throw Error();
        const data = JSON.parse(await file.text());
        if (data.format !== 1 || !Array.isArray(data.stack) || !data.stack.length || data.stack.length > onchangeLengthLimit)
          throw Error();
        const parsed = data.stack.map((entry) => {
          if (
            typeof entry?.name !== nameString ||
            typeof entry?.category !== categoryString ||
            !listFields.every(
              (field) => !entry[field] || (Array.isArray(entry[field]) && entry[field].every((member) => typeof member === memberString)),
            )
          )
            throw Error();
          const portableEntry = { source: file.name };
          for (const field of [
            textName,
            textCategory,
            textVersion,
            textDocumentation,
            textInstall,
            textTest,
            textRuntime,
            ...listFields,
          ]) {
            if (entry[field] && !(listFields.includes(field) || typeof entry[field] === entryString)) throw Error();
            portableEntry[field] = entry[field];
          }
          return portableEntry;
        });
        imported = parsed;
        tab = tabImport;
        render();
      } catch {
        toast("Use a format 1 stack.json file with up to 500 entries and 256 KiB.");
      }
    };
    queryElement("#registry").onclick = (event) => {
      const key = event.target.closest("[data-stack]")?.dataset.stack;
      if (!key) return;
      if (key.startsWith(argument1Item)) {
        const technology = rows[Number(key.slice(onclickSliceStart))];
        edit(technology.office ? technology : active(technology) || technology);
        return;
      }
      if (key === keyAdd) return edit({});
      if (key === keyRefresh) return open();
      if (key === keyLoad) return queryElement("#tech-upload").click();
      if (key === keyExport) {
        const link = document.createElement(tagA);
        link.href = URL.createObjectURL(
          new Blob([JSON.stringify({ format: 1, stack: items.map(portable) }, null, onclickStringifyArgument3) + "\n"], {
            type: typeApplicationJson,
          }),
        );
        link.download = downloadStackJson;
        link.click();
        setTimeout(() => URL.revokeObjectURL(link.href), onclickSetTimeoutDelay);
        return;
      }
      tab = key;
      render();
    };
  }
  function edit(technology) {
    const input = (label, field, hint, attrs = "") =>
      "<label>" + label + value(field, technology[field]) + ' placeholder="' + esc(hint) + '" ' + attrs + "></label>";
    const lines = (label, field, hint) =>
      "<label>" +
      label +
      '<textarea name="' +
      field +
      '" rows="2" placeholder="' +
      esc(hint) +
      '">' +
      esc((technology[field] || []).join("\n")) +
      "</textarea></label>";
    const has = technology.domains?.length || technology.mcp?.length || technology.credentials?.length;
    const environments = {
      "": "Any environment",
      native: nativeNative,
      docker: "Docker container",
      sbx: "Docker SBX",
      ...extras(kindRuntime),
    };
    mount(
      technology.id ? "Manage technology" : "Add technology",
      '<form id="tech-form">' +
        "<label>Applies to" +
        field(nameScope, scopeLabels, technology.office ? scopeOffice : scopeProject) +
        "</label>" +
        '<div class="tech-fields">' +
        input(labelTechnology, fieldName, "Internal SDK", 'required maxlength="80" autofocus') +
        input(labelCategory, fieldCategory, "Any category", 'list="categories" required maxlength="52"') +
        input("Version or constraint", fieldVersion, hintOptional, 'maxlength="100"') +
        "<label>Required environment" +
        field(nameRuntime, environments, technology.runtime || "") +
        "</label></div>" +
        '<datalist id="categories">' +
        [...new Set([...items, ...found].map((entry) => entry.category))]
          .map((category) => '<option value="' + esc(category) + '"></option>')
          .join("") +
        "</datalist>" +
        "<details " +
        (technology.documentation || technology.skills?.length || technology.install || technology.test ? soOpen : "") +
        '><summary>Documentation, skills and commands</summary><div class="tech-section">' +
        input(labelDocumentation, fieldDocumentation, "docs/sdk.md or https://…") +
        lines("Skill files · one per line", fieldSkills, ".agents/skills/example/SKILL.md") +
        '<div class="tech-fields">' +
        input("Installation hint", fieldInstall, "npm ci") +
        input("Test command", fieldTest, "npm test") +
        '</div><small class="minor">Agents receive the selected Markdown and command hints. Openet never executes these strings itself. Use trusted content only.</small></div></details>' +
        "<details " +
        (has ? hasOpen : "") +
        '><summary>Sandbox services</summary><div class="tech-section">' +
        lines("Allowed domains", fieldDomains, hintApiExampleCom) +
        lines("Registered SBX MCP servers", fieldMcp, hintDevTools) +
        lines("Credential references", fieldCredentials, hintGithubOPENETSECRETGITHUBDEV) +
        '<small class="minor">One per line. Enter names only. Keep secret values in the environment that starts Openet. SBX applies these additional services to approved edit runs only. Machine-wide rules still apply.</small></div></details>' +
        '<div id="tech-office" hidden><label class="check"><input type="checkbox" name="officeGrant" ' +
        (technology.grant ? includesChecked : "") +
        '>Allow these services for every SBX edit agent</label><small class="minor">An office entry reaches every agent in every project as context. Use an HTTPS documentation link and no skill files, because project files differ between projects. A project entry with the same name, category and version takes its place in that project.</small></div>' +
        '<div id="tech-agents"><div class="tech-head"><h4>Agent access</h4>' +
        (state.agents.length ? button("Assign all", keyAll, cssTiny) : "") +
        "</div>" +
        (state.agents.length
          ? '<div id="assignments">' +
            state.agents
              .map((agent) => {
                const capable =
                  (state.environments || []).some((environment) => environment.grants && environment.id === agent.sandbox?.mode) &&
                  agent.access === accessEdit &&
                  !agent.sandbox.keep &&
                  !agent.sandbox.reuse;
                return (
                  '<div class="tech-member"><label class="check"><input type="checkbox" name="members" value="' +
                  agent.id +
                  '" ' +
                  (technology.agents?.includes(agent.id) ? includesChecked : "") +
                  ">" +
                  esc(agent.name) +
                  ' <small class="minor">' +
                  esc(agent.role) +
                  "</small></label>" +
                  (capable
                    ? '<label class="check"><input type="checkbox" name="grants" value="' +
                      agent.id +
                      '" ' +
                      (technology.grants?.includes(agent.id) ? includesChecked : "") +
                      ">Allow services</label>"
                    : '<small class="minor">Context only</small>') +
                  "</div>"
                );
              })
              .join("") +
            "</div>"
          : '<p class="minor">Create an agent to assign this entry later.</p>') +
        '<small class="minor">Service access requires an SBX edit agent with automatic cleanup. Changes apply to new runs.</small></div>' +
        '<div class="foot">' +
        (technology.id ? button(textRemove, keyRemove, cssDanger) : "") +
        button(textBack, keyBack) +
        '<button type="submit" class="primary">Save technology</button></div></form>',
    );
    const form = queryElement("#tech-form");
    const wide = () => form.elements.scope.value === scopeOffice;
    form.elements.scope.disabled = !!technology.id;
    function refresh() {
      const ext = [textDomains, textMcp, textCredentials].some((field) => form.elements[field].value.trim());
      queryElement("#tech-office").hidden = !wide();
      queryElement("#tech-agents").hidden = wide();
      form.elements.officeGrant.disabled = !ext;
      if (!ext) form.elements.officeGrant.checked = false;
      for (const box of form.querySelectorAll("[name=grants]")) {
        box.disabled = !ext || !box.closest(".tech-member").querySelector("[name=members]").checked;
        if (box.disabled) box.checked = false;
      }
    }
    form.oninput = (event) => {
      if ([nameDomains, nameMcp, nameCredentials].includes(event.target.name))
        for (const checkbox of form.querySelectorAll("[name=grants]")) checkbox.checked = false;
      refresh();
    };
    refresh();
    async function save(body) {
      if (project !== state.selected) return;
      if (await mutate({ ...body, revision: body.scope === scopeOffice ? officeRevision : revision })) {
        await open();
      }
    }
    form.onclick = (event) => {
      const el = event.target.closest("[data-stack]"),
        key = el?.dataset.stack;
      if (key === keyBack) render();
      if (key === keyAll) {
        for (const checkbox of form.querySelectorAll("[name=members]")) checkbox.checked = true;
        refresh();
      }
      if (key === keyRemove) {
        el.dataset.stack = stackConfirm;
        el.textContent = "Confirm removal";
      }
      if (key === keyConfirm)
        save({ action: actionStackRemove, scope: technology.office ? scopeOffice : scopeProject, binding: { id: technology.id } });
    };
    form.onsubmit = (event) => {
      event.preventDefault();
      event.stopPropagation();
      const data = new FormData(form),
        binding = {
          id: technology.id || "",
          agents: data.getAll(argument1Members).map(Number),
          grants: data.getAll(argument1Grants).map(Number),
        };
      for (const field of [textName, textCategory, textVersion, textRuntime, textDocumentation, textInstall, textTest])
        binding[field] = data.get(field).trim();
      for (const field of listFields)
        binding[field] = [
          ...new Set(
            data
              .get(field)
              .split("\n")
              .map((line) => line.trim())
              .filter(Boolean),
          ),
        ];
      const scope = wide() ? scopeOffice : scopeProject;
      const grant = wide() && form.elements.officeGrant.checked;
      if (wide()) binding.agents = binding.grants = [];
      if (binding.grants.length || grant) {
        for (const control of form.elements) control.disabled = true;
        const box = document.createElement(tagDiv);
        box.className = classNameNote;
        box.textContent =
          "Allow " +
          [...binding.domains, ...binding.mcp, ...binding.credentials].join(", ") +
          " for " +
          (grant ? officeAudience : binding.grants.map(who).join(", ")) +
          " on future SBX edits?";
        box.insertAdjacentHTML(
          argument1Beforeend,
          '<div class="foot">' +
            button("Go back", keyCancelGrant) +
            button("Authorize and save", keyAllow, cssPrimary) +
            "</div>",
        );
        box.onclick = (event) => {
          const stackKey = event.target.dataset.stack;
          if (stackKey === stackKeyCancelGrant) {
            box.remove();
            for (const control of form.elements) control.disabled = false;
            refresh();
          }
          if (stackKey === stackKeyAllow) save({ action: actionStackSave, scope, grant, binding: binding });
        };
        form.append(box);
        box.scrollIntoView({ block: blockNearest });
        return;
      }
      save({ action: actionStackSave, scope, grant, binding: binding });
    };
  }
  function extras(kind) {
    return Object.fromEntries(
      Object.entries(state.extensions || {})
        .filter(([id, adapterKind]) => adapterKind === kind)
        .map(([id]) => [id, id]),
    );
  }
  function tools(task) {
    if (!task.commit || ![stateReview, stateDone].includes(task.state)) return "";
    return Object.entries(state.extensions)
      .filter(([id, adapterKind]) => [adapterKindReview, adapterKindForge].includes(adapterKind) || (adapterKind === adapterKindDeploy && task.state === stateDone))
      .map(([id, adapterKind]) => action(keyExtension, esc(adapterKind + " · " + id), "", id))
      .join("");
  }
  async function invoke(id) {
    const task = inspected;
    if (!task) return;
    const details = await api(taskTasks + task);
    if (inspected !== task) return;
    mount(
      "Run " + esc(id),
      "<p>This trusted " +
        esc(state.extensions[id]) +
        " adapter runs locally in the task worktree. It can send data or change external systems with your account.</p><code>" +
        esc(details.commit) +
        '</code><button id="run-ext" class="primary">Run adapter</button>',
      false,
    );
    queryElement("#run-ext").onclick = async (event) => {
      event.target.disabled = true;
      event.target.textContent = "Running…";
      try {
        const data = await api(pathExtension, { id, task, commit: details.commit, confirm: true });
        if (queryElement("#run-ext") === event.target && dialog.open) mount(esc(id), "<pre>" + esc(data.result) + "</pre>");
      } catch (err) {
        toast(err.message);
        event.target.disabled = false;
        event.target.textContent = textContentRetry;
      }
    };
  }
  return { open, extras, tools, invoke };
})();
