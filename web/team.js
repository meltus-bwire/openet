"use strict";
const Team = (() => {
  const scenes = { talk: "Side chat", coffee: "Coffee break", stand: "Stand-up" };
  const officeForm = "office-form";
  const officeAction = "office-rules";
  const officeField = "rules";
  const ctoForm = "cto-form";
  const ctoAction = "office-cto";
  const ctoRemoveAction = "office-cto-remove";
  const ctoRole = "CTO";
  const ctoTimeout = 15;
  const ctoPlace = "native";
  const ctoFieldName = "name";
  const ctoFieldRole = "role";
  const ctoFieldModel = "model";
  const ctoFieldTimeout = "timeout";
  const ctoFieldInstructions = "instructions";
  const briefForm = "brief-form";
  const briefAction = "brief";
  const firstProvider = () =>
    ((state.catalog || []).find((definition) => state.demo || state.providers[definition.id]) || (state.catalog || [])[0] || {}).id;
  let seen,
    group,
    queue = [],
    timer,
    lastTry = 0;
  function modal() {
    inspected = dialogAgent = null;
  }
  function submit(id, cb) {
    const form = queryElement("#" + id);
    form.onsubmit = (event) => {
      event.preventDefault();
      event.stopPropagation();
      cb(new FormData(form));
    };
  }
  function settings() {
    modal();
    form(
      "Team automation",
      nameAutomation,
      "<h3>" +
        esc(state.repo) +
        '</h3><label class="check"><input name="assign" type="checkbox" ' +
        (state.autoAssign ? autoAssignChecked : "") +
        '>Allow the lead to assign plans automatically</label><p class="muted">New plans from team chat and incoming handoffs can start worker jobs without your review. Publishing and merging stay separate.</p><label class="check"><input name="resume" type="checkbox" ' +
        (state.autoResume ? autoResumeChecked : "") +
        '>Resume work when dependencies are done</label><p class="muted">After all linked tasks finish, start a continuation from the saved commit. Up to three automatic continuations per chain. Human requests still wait for you.</p>',
      "Save automation",
    );
    submit(idAutomation, (fields) =>
      mutate({ action: actionAutomation, autoAssign: fields.has(fieldAssign), autoResume: fields.has(fieldResume) }),
    );
  }
  function office() {
    modal();
    const rules = state.officeRules || {};
    form(
      "Office instructions",
      officeForm,
      '<p class="muted">Every agent in every project of this office receives these instructions before its own, on its next run. Use them for rules that hold everywhere, such as how to write commit messages or which practices are off limits.</p><label>Instructions for every agent<textarea name="rules" maxlength="4000" rows="8" placeholder="Always run the tests before you finish. Never commit generated files.">' +
        esc(rules.instructions || "") +
        "</textarea></label>",
      "Save for the whole office",
    );
    submit(officeForm, async (fields) => {
      if (await mutate({ action: officeAction, revision: rules.revision || "", body: fields.get(officeField) })) toast("Office instructions saved.");
    });
  }
  function cto() {
    modal();
    const rules = state.officeRules || {};
    const draft = rules.cto || { name: "", role: ctoRole, provider: firstProvider(), model: "", effort: "", timeout: ctoTimeout, instructions: "" };
    const places = Object.fromEntries((state.environments || []).map((environment) => [environment.id, esc(environment.label)]));
    form(
      "Office CTO",
      ctoForm,
      '<p class="muted">One agent for the whole office, outside every team. You brief it from Projects; it reads the status of the projects you pick and writes an objective for each lead, who then plans for their own team. The CTO is read-only and never edits a repository.</p><div class="row"><label>Name<input name="name" maxlength="22" required placeholder="Ada" value="' +
        esc(draft.name) +
        '"></label><label>Role<input required name="role" maxlength="48" value="' +
        esc(draft.role) +
        '"></label></div><div class="row"><label>Provider' +
        field(nameProvider, providers, draft.provider) +
        '</label><label>Model ID<input name="model" maxlength="100" placeholder="Provider default" value="' +
        esc(draft.model) +
        '"></label></div><div class="row"><label>Reasoning effort' +
        field(nameEffort, { "": "Provider default", low: lowLow, medium: mediumMedium, high: highHigh }, draft.effort) +
        '</label><label>Timeout in minutes<input name="timeout" type="number" min="1" max="180" step="1" required value="' +
        Number(draft.timeout) +
        '"></label></div><label>Runs in' +
        field(nameRuntime, places, draft.sandbox?.mode || ctoPlace) +
        '</label><label>Instructions<textarea name="instructions" maxlength="4000" rows="5" placeholder="Keep interfaces between teams stable. Prefer small, verifiable steps.">' +
        esc(draft.instructions) +
        "</textarea></label>",
      rules.cto ? "Save the CTO" : "Appoint the CTO",
      rules.cto ? action(keyOfficeCtoRemove, "Remove the CTO", cssDanger) : "",
    );
    submit(ctoForm, async (fields) => {
      const profile = {
        name: fields.get(ctoFieldName),
        role: fields.get(ctoFieldRole),
        provider: fields.get(nameProvider),
        model: fields.get(ctoFieldModel).trim(),
        effort: fields.get(nameEffort),
        timeout: Number(fields.get(ctoFieldTimeout)),
        instructions: fields.get(ctoFieldInstructions),
        avatar: draft.avatar || 0,
        sandbox: { mode: fields.get(nameRuntime) },
      };
      if (await mutate({ action: ctoAction, revision: rules.revision || "", profile })) toast("Office CTO saved.");
    });
  }
  async function dismiss() {
    if (await mutate({ action: ctoRemoveAction, revision: state.officeRules?.revision || "" })) toast("Office CTO removed.");
  }
  function brief() {
    modal();
    const chief = state.officeRules?.cto;
    const list = state.workspace.filter((project) => project.lead);
    form(
      "Brief the CTO",
      briefForm,
      '<label>Objective<textarea required name="goal" maxlength="4000" placeholder="What should the office deliver?"></textarea></label><h4>Briefed by ' +
        esc(chief.name) +
        " · " +
        esc(chief.role) +
        "</h4>" +
        list
          .map(
            (entry) =>
              '<label class="check"><input type="checkbox" name="repo" value="' +
              esc(entry.id) +
              '" checked>' +
              esc(entry.name) +
              " · " +
              esc(entry.lead) +
              "</label>",
          )
          .join("") +
        '<p class="muted">The CTO sees each selected project’s team and recent tasks and writes one brief per project. Each lead then plans in its own team chat, and the plan waits for your approval unless that project assigns automatically. This starts one provider call for the CTO and one per lead.</p>',
      "Send to the CTO",
    );
    submit(briefForm, async (fields) => {
      if (await mutate({ action: briefAction, body: fields.get(fieldGoal), targets: fields.getAll(argument1Repo) }))
        toast("The CTO is writing the briefs.");
    });
  }
  function phase() {
    modal();
    const list = Projects.targets();
    form(
      "Coordinate a phase",
      namePhaseForm,
      '<label>Objective<textarea required name="goal" maxlength="4000" placeholder="What should these teams deliver together?"></textarea></label><h4>Coordinated by ' +
        esc(lead().name) +
        " · " +
        esc(state.repo) +
        "</h4>" +
        list
          .map(
            (entry) =>
              '<label class="check"><input type="checkbox" name="repo" value="' +
              esc(entry.id) +
              '" checked>' +
              esc(entry.name) +
              " · " +
              esc(entry.lead) +
              "</label>",
          )
          .join("") +
        '<p class="muted">Your lead sends a tailored brief to each selected project. Each team plans against its own files and follows its own automation settings. This starts provider calls.</p>',
      "Send to leads",
    );
    submit(idPhaseForm, async (fields) => {
      if (await mutate({ action: actionPhase, body: fields.get(fieldGoal), targets: fields.getAll(argument1Repo) }))
        toast("Coordinator is preparing the briefs.");
    });
  }
  function resume(id) {
    modal();
    form(
      "Unblock " + esc(id),
      nameUnblockForm,
      '<label>What changed?<textarea required name="reply" maxlength="3000" placeholder="Describe what is ready and how to verify it."></textarea></label><p class="muted">The same engineer will continue from the last commit. Keep secret values out of your reply.</p>',
      "Continue task",
    );
    submit(idUnblockForm, async (fields) => {
      const result = await mutate({ action: actionResumeTask, id, body: fields.get(fieldReply) });
      if (result) inspect(result.id);
    });
  }
  function chat(scene = sceneTalk) {
    modal();
    if (state.demo && !state.dialogueModel) {
      show(
        "Agent conversations",
        '<div class="note">This hosted office runs without model credentials. Dialogue here uses sample voices.</div><p>In local mode, choose two to four engineers and a topic. Each takes a turn with their configured model and hears the previous replies.</p>' +
          action(keyDownload, "Download Openet", cssPrimary),
      );
      return;
    }
    const conversation = state.conversation;
    const budget =
      '<div class="section"><h4>Automatic conversations</h4><p class="muted">While the office is visible, idle breaks and stand-ups can invite available teammates. At most one exchange every three minutes. Each turn uses one model call. The daily limit resets at midnight UTC and excludes conversations you start manually.</p><div class="wrap"><label>Calls per day<input id="talk-limit" type="number" min="0" max="64" step="1" value="' +
      state.talkBudget +
      '"></label><button type="button" id="save-limit">Save limit</button></div><p class="minor">' +
      (state.talkBudget
        ? state.talkRemaining + " automatic calls remaining today."
        : "Automatic calls are off.") +
      "</p></div>";
    if (conversation) {
      show(
        "Agent conversation",
        "<h3>" +
          esc(scenes[conversation.scene]) +
          "</h3><p>" +
          esc(conversation.speakers.map(who).join(" · ")) +
          "</p><p>" +
          esc(conversation.topic) +
          "</p>" +
          action(keyEndTalk, "End conversation", cssDanger, conversation.id) +
          budget,
      );
    } else if (state.agents.length < chatLengthLimit) {
      show(
        "Agent conversations",
        "<p>Add at least two engineers to start a conversation.</p>" +
          action(keyAdd, "Add agent", cssPrimary) +
          budget,
      );
    } else {
      const agents = state.agents.slice().sort((left, right) => left.desk - right.desk);
      form(
        "Agent conversation",
        nameTalkForm,
        "<label>Setting" +
          field(nameScene, scenes, scene) +
          '</label><label>Topic <textarea maxlength="1200" name="topic" placeholder="What’s the trickiest part of today’s release? Leave blank for a spontaneous conversation."></textarea></label><h4>Speakers · choose 2 to 4</h4><div id="talk-people">' +
          agents
            .map(
              (agent, index) =>
                '<label class="check"><input type="checkbox" name="speakers" value="' +
                agent.id +
                '" ' +
                (index < chatIndexLimit ? indexChecked : "") +
                ">" +
                avatar(agent, sizeXs) +
                esc(agent.name) +
                ' <small class="minor">' +
                esc(state.dialogueModel || agent.model || providers[agent.provider] || agent.provider) +
                "</small></label>",
            )
            .join("") +
          "</div><label>Model calls" +
          field(nameTurns, { 2: "2 turns", 4: "4 turns", 6: "6 turns", 8: "8 turns" }, current4) +
          '</label><p class="muted">' +
          (state.dialogueModel
            ? "Each speaker takes a turn using " +
              esc(state.dialogueModel) +
              " on the Openet server. No external model calls."
            : "Each speaker uses their configured model in read-only mode. The topic, task titles, blockers and recent conversation go to those models. Usage may incur costs.") +
          " The transcript stays in team chat.</p>",
        "Start conversation",
      );
      queryElement("#talk-form").insertAdjacentHTML(argument1Afterend, budget);
      submit(idTalkForm, async (fields) => {
        const ids = fields.getAll(argument1Speakers).map(Number);
        if (
          await mutate({
            action: actionConversation,
            scene: fields.get(fieldScene),
            assignments: ids,
            turns: Number(fields.get(fieldTurns)),
            body: fields.get(fieldTopic),
          })
        ) {
          if (view !== viewOffice) navigate(whichOffice);
          if (state.conversation && !timer) Office.switchTo(fields.get(fieldScene));
        }
      });
    }
    queryElement("#save-limit").onclick = async () => {
      const limitInput = queryElement("#talk-limit");
      if (!limitInput.reportValidity()) return;
      if (await mutate({ action: actionTalkBudget, turns: Number(limitInput.value) }))
        toast("Automatic conversation limit saved.");
    };
  }
  function automatic(scene, people) {
    if (
      (state.demo && !state.dialogueModel) ||
      state.paused ||
      state.conversation ||
      state.talkRemaining < automaticTalkRemainingLimit ||
      people.length < automaticLengthLimit ||
      Date.now() - Math.max(lastTry, state.lastTalk) < automaticLimit ||
      document.hidden ||
      dialog.open ||
      view !== viewOffice
    )
      return;
    const ids = people.slice(0, Math.min(automaticMinArgument1, state.talkRemaining)).map((person) => person.id);
    const attempt = Date.now();
    lastTry = attempt;
    api(pathAction, {
      action: actionConversation,
      automatic: true,
      scene,
      turns: ids.length,
      assignments: ids,
    }).catch(() => {
      if (lastTry === attempt) lastTry = 0;
    });
  }
  function clear() {
    queue = [];
    clearTimeout(timer);
    timer = null;
    Speech.stop();
    Office.finishLine();
  }
  function play() {
    clearTimeout(timer);
    if (!queue.length) {
      if (Speech.busy) {
        timer = setTimeout(play, playSetTimeoutDelay);
        return;
      }
      timer = null;
      Office.finishLine();
      return;
    }
    if (
      document.hidden ||
      dialog.open ||
      view !== viewOffice ||
      Speech.busy ||
      queryElement("#chat").classList.contains(classNameExpanded)
    ) {
      timer = setTimeout(play, playSetTimeoutDelayValue);
      return;
    }
    const message = queue.shift();
    if (!message.parts) {
      const parts = [];
      let text = message.body;
      while (Array.from(text).length > playLengthLimit) {
        const segment = Array.from(text).slice(0, playSliceEnd).join("");
        const breakAt = Math.max(segment.lastIndexOf(". "), segment.lastIndexOf("? "), segment.lastIndexOf("! "));
        const end =
          breakAt > playBreakAtLimit ? breakAt + 1 : segment.lastIndexOf(" ") > playLastIndexOfLimit ? segment.lastIndexOf(" ") : segment.length;
        parts.push(text.slice(0, end));
        text = text.slice(end).trim();
      }
      parts.push(text);
      message.parts = parts;
      message.index = 0;
    }
    if (message.index + 1 < message.parts.length) queue.unshift({ ...message, index: message.index + 1 });
    if (agent(message.agent)) Office.playLine(message);
    timer = setTimeout(play, Math.min(playMinArgument1, Math.max(playMaxArgument1, message.parts[message.index].length * playLengthFactor)));
  }
  function receive() {
    const button = queryElement("#team-talk"),
      conversation = state.conversation;
    button.textContent = conversation ? "Talking · " + conversation.next + "/" + conversation.turns : textContentDiscuss;
    button.classList.toggle(classNameInSession, !!conversation);
    queryElement("#stop-talk").hidden = !conversation;
    queryElement("#stop-talk").dataset.id = conversation?.id || "";
    if (state.demo && !state.dialogueModel) return;
    const key = state.selected + "/" + manual;
    if (group !== key) {
      group = key;
      clearTimeout(timer);
      timer = null;
      queue = [];
      seen = state.messages.length;
      return;
    }
    for (const message of state.messages.slice(seen)) if (message.scene && message.room && message.agent) queue.push({ ...message });
    seen = state.messages.length;
    if (queue.length && !timer) play();
  }
  return { chat, settings, office, cto, dismiss, brief, phase, resume, automatic, receive, clear };
})();
