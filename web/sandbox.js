"use strict";
const Isolation = (() => {
  const labels = { native: "Native", docker: "Docker container", sbx: "Docker Sandboxes · SBX" };
  const claudeModes = { full: "Full permissions in SBX", acceptEdits: "Accept edits (acceptEdits)" };
  function summary(s) {
    if (s?.mode?.startsWith("ext-")) return "Trusted runtime · " + s.mode;
    if (!s?.mode || s.mode === "native") return "Native · Host permissions";
    return [
      labels[s.mode],
      ...(s.mode === "sbx" && s.claudePermissions ? [claudeModes[s.claudePermissions]] : []),
      s.network === "policy" ? "SBX policy" : s.network === "offline" ? "Offline" : "Provider only",
      s.cpus ? s.cpus + " CPU" : "Default CPU",
      s.memory ? s.memory + " MiB" : "Default memory",
      s.reuse ? "Dedicated VM · Stop when idle" : s.keep ? "Keep stopped" : "Auto-remove",
    ].join(" · ");
  }
  function fields(a) {
    const s = a.sandbox || {};
    return (
      '<div id="isolation"><label>Execution environment' +
      field("runtime", { ...labels, ...Stack.extras("runtime") }, s.mode || "native") +
      "</label>" +
      '<div id="box-options"><label hidden id="claude-permissions">Claude permissions' +
      field("claudePermissions", claudeModes, s.claudePermissions || "full") +
      '<small class="minor" id="permission-info"></small></label>' +
      '<div class="row"><label>Network<select name="network"></select></label><label>CPUs<input name="cpus" type="number" required min="0" max="64" value="' +
      (s.mode && s.mode !== "native" ? s.cpus : 1) +
      '"></label><label>Memory (MiB)<input name="memory" type="number" required min="0" max="65536" value="' +
      (s.mode && s.mode !== "native" ? s.memory : 1024) +
      '"></label></div>' +
      '<small class="minor">Use 512 MiB or more. Zero uses the runtime default and can be unlimited.</small>' +
      '<label class="check"><input name="reuse" type="checkbox" ' +
      (s.reuse ? "checked" : "") +
      ">Reuse a dedicated microVM for edit tasks</label>" +
      '<label class="check"><input name="destroy" type="checkbox" ' +
      (s.keep ? "" : "checked") +
      '>Remove the edit sandbox after each run</label></div><p class="muted" id="isolation-info"></p></div>'
    );
  }
  function bind(f, a) {
    const d = f.elements;
    function update() {
      const mode = d.runtime.value,
        native = mode === "native" || mode.startsWith("ext-");
      $("#box-options").hidden = native;
      for (const input of $("#box-options").querySelectorAll("input, select")) input.disabled = native;
      const claudeEdit = mode === "sbx" && d.provider.value === "claude" && d.access.value === "edit";
      $("#claude-permissions").hidden = d.claudePermissions.disabled = !claudeEdit;
      $("#permission-info").textContent =
        d.claudePermissions.value === "full"
          ? "Claude can run commands and tests without approval inside the microVM. SBX network policy and configured credentials still apply."
          : "Claude can edit files automatically. Commands that need approval may be blocked in unattended runs.";
      d.reuse.closest("label").hidden = d.reuse.disabled = mode !== "sbx" || d.access.value !== "edit";
      const dedicated = !d.reuse.disabled && d.reuse.checked;
      d.destroy.closest("label").hidden = d.access.value === "read" || dedicated;
      if (d.network.dataset.mode !== mode) {
        d.network.dataset.mode = mode;
        d.network.innerHTML =
          mode === "docker"
            ? '<option value="restricted">Provider only</option><option value="offline">Offline</option>'
            : '<option value="policy">SBX policy</option>';
        if (mode === a.sandbox?.mode && a.sandbox.network) d.network.value = a.sandbox.network;
      }
      d.memory.setCustomValidity(
        !native && Number(d.memory.value) > 0 && Number(d.memory.value) < 512
          ? "Use at least 512 MiB or zero."
          : "",
      );
      const available =
        state.demo ||
        mode.startsWith("ext-") ||
        d.provider.value.startsWith("ext-") ||
        state.providers[native ? d.provider.value : mode];
      const help = dedicated
        ? "The VM keeps tools and home files. New tasks receive fresh project files. The VM stops between tasks. Stack service grants require disposable runs."
        : mode.startsWith("ext-")
          ? "Trusted runtime adapter. The adapter controls process isolation and networking."
          : native
            ? "Runs with your host permissions. Git worktrees separate changes but do not restrict access."
            : mode === "sbx"
              ? "Local microVM for each call. Configure credentials and network policy in sbx. Requires virtualization."
              : d.network.value === "offline"
                ? "No networking. Cloud models cannot respond in this mode."
                : "Build with bitcrew --build-runner. A private gateway uses " +
                  (d.provider.value === "claude" ? "ANTHROPIC_API_KEY" : "CODEX_API_KEY or OPENAI_API_KEY") +
                  " from the Bitcrew process.";
      $("#isolation-info").textContent =
        (a.sandbox?.reuse
          ? "Changing provider, CPU, memory, Claude permissions or disabling reuse detaches the old machine for manual removal. "
          : "") +
        (available ? "" : "Missing " + (native ? d.provider.value : mode) + " CLI. ") +
        help +
        (native
          ? ""
          : " Only committed files are mounted. Read-only calls always use a disposable copy. No native fallback.") +
        (!native && !dedicated && d.access.value === "edit" && !d.destroy.checked
          ? " You keep the stopped runtime and its files. Remove them manually."
          : "");
    }
    f.addEventListener("input", update);
    f.addEventListener("change", update);
    update();
  }
  function read(d) {
    if (d.runtime === "native" || d.runtime.startsWith("ext-")) return { mode: d.runtime };
    return {
      mode: d.runtime,
      ...(d.claudePermissions ? { claudePermissions: d.claudePermissions } : {}),
      network: d.network,
      cpus: Number(d.cpus),
      memory: Number(d.memory),
      reuse: !!d.reuse,
      keep: !d.reuse && d.access === "edit" && !d.destroy,
    };
  }
  return { summary, fields, bind, read };
})();
