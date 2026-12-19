"use strict";
const Team = (() => {
  const scenes = { talk: "Side chat", coffee: "Coffee break", stand: "Stand-up" };
  let seen,
    group,
    queue = [],
    timer,
    lastTry = 0;
  function modal() {
    inspected = dialogAgent = null;
  }
  function submit(id, cb) {
    const f = $("#" + id);
    f.onsubmit = (e) => {
      e.preventDefault();
      e.stopPropagation();
      cb(new FormData(f));
    };
  }
  function settings() {
    modal();
    form(
      "Team automation",
      "automation",
      "<h3>" +
        esc(state.repo) +
        '</h3><label class="check"><input name="assign" type="checkbox" ' +
        (state.autoAssign ? "checked" : "") +
        '>Allow the lead to assign plans automatically</label><p class="muted">New plans from team chat and incoming handoffs can start worker jobs without your review. Publishing and merging stay separate.</p><label class="check"><input name="resume" type="checkbox" ' +
        (state.autoResume ? "checked" : "") +
        '>Resume work when dependencies are done</label><p class="muted">After all linked tasks finish, start a continuation from the saved commit. Up to three automatic continuations per chain. Human requests still wait for you.</p>',
      "Save automation",
    );
    submit("automation", (d) =>
      mutate({ action: "automation", autoAssign: d.has("assign"), autoResume: d.has("resume") }),
    );
  }
  function phase() {
    modal();
    const list = Projects.targets();
    form(
      "Coordinate a phase",
      "phase-form",
      '<label>Objective<textarea required name="goal" maxlength="4000" placeholder="What should these teams deliver together?"></textarea></label><h4>Coordinated by ' +
        esc(lead().name) +
        " · " +
        esc(state.repo) +
        "</h4>" +
        list
          .map(
            (x) =>
              '<label class="check"><input type="checkbox" name="repo" value="' +
              esc(x.id) +
              '" checked>' +
              esc(x.name) +
              " · " +
              esc(x.lead) +
              "</label>",
          )
          .join("") +
        '<p class="muted">Your lead sends a tailored brief to each selected project. Each team plans against its own files and follows its own automation settings. This starts provider calls.</p>',
      "Send to leads",
    );
    submit("phase-form", async (d) => {
      if (await mutate({ action: "phase", body: d.get("goal"), targets: d.getAll("repo") }))
        toast("Coordinator is preparing the briefs.");
    });
  }
  function resume(id) {
    modal();
    form(
      "Unblock " + esc(id),
      "unblock-form",
      '<label>What changed?<textarea required name="reply" maxlength="3000" placeholder="Describe what is ready and how to verify it."></textarea></label><p class="muted">The same engineer will continue from the last commit. Keep secret values out of your reply.</p>',
      "Continue task",
    );
    submit("unblock-form", async (d) => {
      const r = await mutate({ action: "resume-task", id, body: d.get("reply") });
      if (r) inspect(r.id);
    });
  }
  function chat(scene = "talk") {
    modal();
    if (state.demo && !state.dialogueModel) {
      show(
        "Agent conversations",
        '<div class="note">This hosted office runs without model credentials. Dialogue here uses sample voices.</div><p>In local mode, choose two to four engineers and a topic. Each takes a turn with their configured model and hears the previous replies.</p>' +
          action("download", "Download Bitcrew", "primary"),
      );
      return;
    }
    const c = state.conversation;
    const budget =
      '<div class="section"><h4>Automatic conversations</h4><p class="muted">While the office is visible, idle breaks and stand-ups can invite available teammates. At most one exchange every three minutes. Each turn uses one model call. The daily limit resets at midnight UTC and excludes conversations you start manually.</p><div class="wrap"><label>Calls per day<input id="talk-limit" type="number" min="0" max="64" step="1" value="' +
      state.talkBudget +
      '"></label><button type="button" id="save-limit">Save limit</button></div><p class="minor">' +
      (state.talkBudget
        ? state.talkRemaining + " automatic calls remaining today."
        : "Automatic calls are off.") +
      "</p></div>";
    if (c) {
      show(
        "Agent conversation",
        "<h3>" +
          esc(scenes[c.scene]) +
          "</h3><p>" +
          esc(c.speakers.map(who).join(" · ")) +
          "</p><p>" +
          esc(c.topic) +
          "</p>" +
          action("end-talk", "End conversation", "danger", c.id) +
          budget,
      );
    } else if (state.agents.length < 2) {
      show(
        "Agent conversations",
        "<p>Add at least two engineers to start a conversation.</p>" +
          action("add", "Add agent", "primary") +
          budget,
      );
    } else {
      const agents = state.agents.slice().sort((a, b) => a.desk - b.desk);
      form(
        "Agent conversation",
        "talk-form",
        "<label>Setting" +
          field("scene", scenes, scene) +
          '</label><label>Topic <textarea maxlength="1200" name="topic" placeholder="What’s the trickiest part of today’s release? Leave blank for a spontaneous conversation."></textarea></label><h4>Speakers · choose 2 to 4</h4><div id="talk-people">' +
          agents
            .map(
              (a, i) =>
                '<label class="check"><input type="checkbox" name="speakers" value="' +
                a.id +
                '" ' +
                (i < 2 ? "checked" : "") +
                ">" +
                avatar(a, "xs") +
                esc(a.name) +
                ' <small class="minor">' +
                esc(state.dialogueModel || a.model || providers[a.provider] || a.provider) +
                "</small></label>",
            )
            .join("") +
          "</div><label>Model calls" +
          field("turns", { 2: "2 turns", 4: "4 turns", 6: "6 turns", 8: "8 turns" }, "4") +
          '</label><p class="muted">' +
          (state.dialogueModel
            ? "Each speaker takes a turn using " +
              esc(state.dialogueModel) +
              " on the Bitcrew server. No external model calls."
            : "Each speaker uses their configured model in read-only mode. The topic, task titles, blockers and recent conversation go to those models. Usage may incur costs.") +
          " The transcript stays in team chat.</p>",
        "Start conversation",
      );
      $("#talk-form").insertAdjacentHTML("afterend", budget);
      submit("talk-form", async (d) => {
        const ids = d.getAll("speakers").map(Number);
        if (
          await mutate({
            action: "conversation",
            scene: d.get("scene"),
            assignments: ids,
            turns: Number(d.get("turns")),
            body: d.get("topic"),
          })
        ) {
          if (view !== "office") navigate("office");
          if (state.conversation && !timer) Office.switchTo(d.get("scene"));
        }
      });
    }
    $("#save-limit").onclick = async () => {
      const i = $("#talk-limit");
      if (!i.reportValidity()) return;
      if (await mutate({ action: "talk-budget", turns: Number(i.value) }))
        toast("Automatic conversation limit saved.");
    };
  }
  function automatic(scene, people) {
    if (
      (state.demo && !state.dialogueModel) ||
      state.paused ||
      state.conversation ||
      state.talkRemaining < 2 ||
      people.length < 2 ||
      Date.now() - Math.max(lastTry, state.lastTalk) < 180000 ||
      document.hidden ||
      dialog.open ||
      view !== "office"
    )
      return;
    const ids = people.slice(0, Math.min(4, state.talkRemaining)).map((a) => a.id);
    const attempt = Date.now();
    lastTry = attempt;
    api("action", {
      action: "conversation",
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
        timer = setTimeout(play, 500);
        return;
      }
      timer = null;
      Office.finishLine();
      return;
    }
    if (
      document.hidden ||
      dialog.open ||
      view !== "office" ||
      Speech.busy ||
      $("#chat").classList.contains("expanded")
    ) {
      timer = setTimeout(play, 550);
      return;
    }
    const m = queue.shift();
    if (!m.parts) {
      const parts = [];
      let text = m.body;
      while (Array.from(text).length > 175) {
        const segment = Array.from(text).slice(0, 171).join("");
        const i = Math.max(segment.lastIndexOf(". "), segment.lastIndexOf("? "), segment.lastIndexOf("! "));
        const end =
          i > 50 ? i + 1 : segment.lastIndexOf(" ") > 60 ? segment.lastIndexOf(" ") : segment.length;
        parts.push(text.slice(0, end));
        text = text.slice(end).trim();
      }
      parts.push(text);
      m.parts = parts;
      m.index = 0;
    }
    if (m.index + 1 < m.parts.length) queue.unshift({ ...m, index: m.index + 1 });
    if (agent(m.agent)) Office.playLine(m);
    timer = setTimeout(play, Math.min(12000, Math.max(3900, m.parts[m.index].length * 59)));
  }
  function receive() {
    const b = $("#team-talk"),
      c = state.conversation;
    b.textContent = c ? "Talking · " + c.next + "/" + c.turns : "Discuss";
    b.classList.toggle("in-session", !!c);
    $("#stop-talk").hidden = !c;
    $("#stop-talk").dataset.id = c?.id || "";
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
    for (const m of state.messages.slice(seen)) if (m.scene && m.room && m.agent) queue.push({ ...m });
    seen = state.messages.length;
    if (queue.length && !timer) play();
  }
  return { chat, settings, phase, resume, automatic, receive, clear };
})();
