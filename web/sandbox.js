"use strict";
const Isolation = (() => {
  const minimumMemory = 512;
  const maximumMemory = 65536;
  const maximumProcessors = 64;
  const suggestedMemory = 1024;
  const suggestedProcessors = 1;
  const editAccess = "edit";
  const readAccess = "read";
  const environments = () => state.environments || [];
  const environmentOf = (mode) => environments().find((environment) => environment.id === (mode || environments()[0]?.id));
  const definitionOf = (provider) => (state.catalog || []).find((definition) => definition.id === provider);
  const isAdapter = (identifier) => !!state.extensions?.[identifier];
  const permissionLabel = (mode) => {
    const owner = (state.catalog || []).find((definition) => definition.permissionLabels?.[mode]);
    return owner ? owner.permissionLabels[mode] : mode;
  };
  function summary(sandbox) {
    const environment = environmentOf(sandbox?.mode);
    if (!environment) return "Trusted runtime · " + sandbox.mode;
    if (!environment.isolated) return environment.summary || environment.label;
    const network = environment.networks.find((offered) => offered.id === sandbox.network);
    return [
      environment.label,
      ...(sandbox.permissions ? [permissionLabel(sandbox.permissions)] : []),
      network ? network.label : sandbox.network,
      sandbox.cpus ? sandbox.cpus + " CPU" : "Default CPU",
      sandbox.memory ? sandbox.memory + " MiB" : "Default memory",
      sandbox.reuse ? "Dedicated VM · Stop when idle" : sandbox.keep ? "Keep stopped" : textAutoRemove,
    ].join(" · ");
  }
  function fields(agent) {
    const sandbox = agent.sandbox || {};
    const configured = !!environmentOf(sandbox.mode)?.isolated;
    const labels = Object.fromEntries(environments().map((environment) => [environment.id, environment.label]));
    return (
      '<div id="isolation"><label>Execution environment' +
      field(nameRuntime, { ...labels, ...Stack.extras(argument1Runtime) }, sandbox.mode || environments()[0]?.id) +
      "</label>" +
      '<div id="box-options"><label hidden id="permission-mode">Provider permissions' +
      '<select name="permissions"></select>' +
      '<small class="minor" id="permission-info"></small></label>' +
      '<div class="row"><label>Network<select name="network"></select></label><label>CPUs<input name="cpus" type="number" required min="0" max="' +
      maximumProcessors +
      '" value="' +
      (configured ? sandbox.cpus : suggestedProcessors) +
      '"></label><label>Memory (MiB)<input name="memory" type="number" required min="0" max="' +
      maximumMemory +
      '" value="' +
      (configured ? sandbox.memory : suggestedMemory) +
      '"></label></div>' +
      '<small class="minor">Use ' +
      minimumMemory +
      " MiB or more. Zero uses the runtime default and can be unlimited.</small>" +
      '<label class="check"><input name="reuse" type="checkbox" ' +
      (sandbox.reuse ? reuseChecked : "") +
      ">Reuse a dedicated microVM for edit tasks</label>" +
      '<label class="check"><input name="destroy" type="checkbox" ' +
      (sandbox.keep ? "" : textChecked) +
      '>Remove the edit sandbox after each run</label></div><p class="muted" id="isolation-info"></p></div>'
    );
  }
  function bind(form, agent) {
    const fields = form.elements;
    function update() {
      const mode = fields.runtime.value,
        environment = environmentOf(mode),
        unconfined = !environment?.isolated;
      queryElement("#box-options").hidden = unconfined;
      for (const input of queryElement("#box-options").querySelectorAll("input, select")) input.disabled = unconfined;
      const definition = definitionOf(fields.provider.value);
      const modes =
        definition && mode === definition.permissionRuntime && fields.access.value === editAccess
          ? definition.permissionModes || []
          : [];
      const offered = fields.provider.value + ":" + modes.join(",");
      if (fields.permissions.dataset.offered !== offered) {
        fields.permissions.dataset.offered = offered;
        fields.permissions.innerHTML = modes
          .map((entry) => '<option value="' + esc(entry) + '">' + esc(definition.permissionLabels?.[entry] || entry) + "</option>")
          .join("");
        const saved = agent.sandbox?.permissions;
        fields.permissions.value = modes.includes(saved) ? saved : definition?.defaultPermission || "";
      }
      queryElement("#permission-mode").hidden = fields.permissions.disabled = !modes.length;
      queryElement("#permission-info").textContent = definition?.permissionNotes?.[fields.permissions.value] || "";
      fields.reuse.closest(selectorLabel).hidden = fields.reuse.disabled = !environment?.reuse || fields.access.value !== editAccess;
      const dedicated = !fields.reuse.disabled && fields.reuse.checked;
      fields.destroy.closest(selectorLabel).hidden = fields.access.value === readAccess || dedicated;
      if (fields.network.dataset.mode !== mode) {
        fields.network.dataset.mode = mode;
        fields.network.innerHTML = (environment?.networks || [])
          .map((network) => '<option value="' + esc(network.id) + '">' + esc(network.label) + "</option>")
          .join("");
        if (mode === agent.sandbox?.mode && agent.sandbox.network) fields.network.value = agent.sandbox.network;
      }
      fields.memory.setCustomValidity(
        !unconfined && Number(fields.memory.value) > 0 && Number(fields.memory.value) < minimumMemory
          ? "Use at least " + minimumMemory + " MiB or zero."
          : "",
      );
      const required = unconfined ? definition?.executable || fields.provider.value : environment.executable;
      const available = state.demo || isAdapter(mode) || isAdapter(fields.provider.value) || state.providers[required];
      const network = (environment?.networks || []).find((candidate) => candidate.id === fields.network.value);
      const help = dedicated
        ? "The VM keeps tools and home files. New tasks receive fresh project files. The VM stops between tasks. Stack service grants require disposable runs."
        : !environment
          ? "Trusted runtime adapter. The adapter controls process isolation and networking."
          : network?.help || environment.help;
      queryElement("#isolation-info").textContent =
        (agent.sandbox?.reuse
          ? "Changing provider, CPU, memory, provider permissions or disabling reuse detaches the old machine for manual removal. "
          : "") +
        (available ? "" : "Missing " + required + " CLI. ") +
        help +
        (unconfined
          ? ""
          : " Only committed files are mounted. Read-only calls always use a disposable copy. No native fallback.") +
        (!unconfined && !dedicated && fields.access.value === editAccess && !fields.destroy.checked
          ? " You keep the stopped runtime and its files. Remove them manually."
          : "");
    }
    form.addEventListener(eventInput, update);
    form.addEventListener(eventChange, update);
    update();
  }
  function read(fields) {
    if (!environmentOf(fields.runtime)?.isolated) return { mode: fields.runtime };
    return {
      mode: fields.runtime,
      ...(fields.permissions ? { permissions: fields.permissions } : {}),
      network: fields.network,
      cpus: Number(fields.cpus),
      memory: Number(fields.memory),
      reuse: !!fields.reuse,
      keep: !fields.reuse && fields.access === editAccess && !fields.destroy,
    };
  }
  return { summary, fields, bind, read };
})();
