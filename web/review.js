"use strict";
const Review = (() => {
  let current,
    shown,
    stamp,
    request = 0,
    syncTimer,
    issue = "",
    syncing = false;
  const count = (key) => state.tasks.filter((t) => t.state === key).length;
  const tool = () => state.workflow.reviewer || "You";
  const todos = () =>
    state.tasks.filter((t) => t.state === "review" || t.state === "failed" || t.state === "blocked");
  const plans = () => state.messages.filter((m) => m.plan?.length && !m.decision);
  const flags = ["queued", "running", "review", "done"];
  async function sync(manual = false) {
    if (syncing || document.hidden || !state.workflow.github) return;
    syncing = true;
    try {
      await api("action", { action: "sync" });
      issue = "";
      if (manual) toast("Pull requests synced.");
    } catch (e) {
      issue = e.message;
      if (manual) toast(issue);
    } finally {
      syncing = false;
      indicators();
      if (view === "review") page();
    }
  }
  function indicators() {
    const items = todos().length + plans().length + (issue ? 1 : 0);
    $("#npending").textContent = count("review") || "";
    $("#attention span").textContent = items;
    $("#attention").classList.toggle("hot", !!items);
    $("#attention").title = items + " action items";
    if (state.workflow.github && !syncTimer) {
      syncTimer = setInterval(sync, 20000);
      sync();
    }
    if (!state.workflow.github) {
      clearInterval(syncTimer);
      syncTimer = 0;
      issue = "";
    }
    const area = $("#conveyor");
    area.hidden = !state.agents.length;
    const row = flags
      .map((key, i) => {
        const label = ["Queue", "Code", "Review", "Done"][i];
        return (
          '<button class="plain ' +
          key +
          '" data-stage="' +
          key +
          '" title="' +
          (i === 2 ? "Code review · " + esc(tool()) : label) +
          '">' +
          icon(["board", "terminal", "branch", "done"][i]) +
          "<span>" +
          label +
          "</span><b>" +
          count(key) +
          "</b></button>"
        );
      })
      .join('<i class="track"></i>');
    if (area.innerHTML !== row) area.innerHTML = row;
    area.classList.toggle("moving", !!count("running") && !state.paused);
    area.onclick = (e) => {
      const key = e.target.closest("[data-stage]")?.dataset.stage;
      if (!key) return;
      if (key === "review") return go();
      agentFilter = "";
      taskFilter = key;
      navigate("tasks");
    };
  }
  function actions() {
    const list = todos();
    show(
      "Action items",
      (issue ? '<div class="note bad">' + esc(issue) + "</div>" : "") +
        plans()
          .map((m) => action("proposal", "Review plan · " + esc(who(m.agent)), "", m.id))
          .join("") +
        list
          .map(
            (t) =>
              '<div class="line action-row"><div>' +
              esc(t.title) +
              '<small class="minor">' +
              esc(who(t.agent)) +
              " · " +
              (t.state === "blocked"
                ? "Needs input"
                : t.state === "failed"
                  ? "Failed"
                  : t.pr?.conflict
                    ? "Conflict"
                    : t.pr?.decision || "Waiting for review") +
              "</small></div>" +
              (["failed", "blocked"].includes(t.state)
                ? '<button data-task="' + t.id + '">Inspect</button>'
                : action("review", "Review", "", t.id)) +
              "</div>",
          )
          .join("") +
        (list.length || plans().length || issue ? "" : empty("You’re all caught up.")),
    );
  }
  function workflow() {
    const known = ["You", "CodeRabbit", "Greptile", "Copilot"],
      custom = !known.includes(tool());
    form(
      "Review workflow",
      "workflow-form",
      "<label>Code review tool" +
        field(
          "reviewer",
          Object.fromEntries([...known, "Custom"].map((x) => [x, x])),
          custom ? "Custom" : tool(),
        ) +
        "</label>" +
        '<label id="custom-review">Reviewer account<input maxlength="64" name="custom" value="' +
        (custom ? esc(tool()) : "") +
        '"></label>' +
        '<label class="check"><input type="checkbox" name="github" ' +
        (state.workflow.github ? "checked " : "") +
        (state.demo ? "disabled" : "") +
        ">Sync GitHub pull requests</label>" +
        '<p class="muted">' +
        (state.demo
          ? "The demo uses sample reviews. GitHub connections are available in the downloaded CLI."
          : "Uses your signed-in gh CLI. Publish a branch from Code review. Bitcrew checks PRs every 20 seconds while this page is visible. You merge on GitHub.") +
        "</p>" +
        '<p class="muted">Choose CodeRabbit to review the submitted commit with its signed-in CLI or request a review on a GitHub PR with the CodeRabbit app installed. Other reviewers are tracked by account. GitHub PR requests require confirmation.</p>' +
        (state.demo
          ? ""
          : '<div id="auto-review"><label class="check"><input type="checkbox" name="reviewNew" ' +
            (state.workflow.reviewNew ? "checked" : "") +
            '>Review new commits automatically</label><p class="muted">This lets the local CodeRabbit CLI send future changes for review. Usage may incur fees.</p><label class="check"><input type="checkbox" name="correct" ' +
            (state.workflow.correct ? "checked" : "") +
            '>Allow one SBX correction per submission</label><p class="muted">Completed CLI findings can trigger one follow-up edit and another review. Publishing stays manual.</p></div>'),
      "Save workflow",
    );
    const f = $("#workflow-form");
    function showCustom() {
      $("#custom-review").hidden = f.elements.reviewer.value !== "Custom";
      if ($("#auto-review")) {
        $("#auto-review").hidden = f.elements.reviewer.value !== "CodeRabbit";
        f.elements.correct.disabled = !f.elements.reviewNew.checked;
      }
    }
    f.onchange = showCustom;
    showCustom();
    f.onsubmit = (e) => {
      e.preventDefault();
      e.stopPropagation();
      const r = f.elements.reviewer.value;
      mutate({
        action: "workflow",
        workflow: {
          github: f.elements.github.checked,
          reviewNew: r === "CodeRabbit" && !!f.elements.reviewNew?.checked,
          correct: r === "CodeRabbit" && !!f.elements.reviewNew?.checked && !!f.elements.correct?.checked,
          reviewer: r === "Custom" ? f.elements.custom.value.trim() : r,
        },
      });
    };
  }
  function leave() {
    request++;
    stamp = "";
    shown = null;
    current = null;
  }
  function go(id) {
    closeDialog();
    leave();
    if (view !== "review") {
      view = "review";
    }
    current = id;
    navigate("review");
  }
  // Read unified diffs including add/delete-only hunks and paths with spaces.
  function parse(raw, findings) {
    return raw
      ? raw.split(/(?=^diff --git )/m).map((chunk) => {
          const rows = chunk.trimEnd().split("\n");
          const name =
            rows.find((l) => l.startsWith("+++ b/"))?.slice(6) ||
            rows.find((l) => l.startsWith("--- a/"))?.slice(6) ||
            rows[0].split(" b/").slice(-1)[0] ||
            "Changes";
          let left = 0,
            right = 0,
            plus = 0,
            minus = 0,
            inHunk = false;
          const html = rows
            .map((l) => {
              const match = l.match(/^@@ -(\d+)(?:,\d+)? \+(\d+)/);
              if (match) {
                left = Number(match[1]);
                right = Number(match[2]);
                inHunk = true;
              }
              if (!inHunk && /^(diff --git |index |--- |\+\+\+ )/.test(l)) return "";
              const line = inHunk && !match && !l.startsWith("\\");
              const add = line && l[0] === "+",
                del = line && l[0] === "-";
              if (add) plus++;
              if (del) minus++;
              const linked = line
                ? findings.filter(
                    (x) =>
                      x.path === name &&
                      (x.side === "LEFT" ? !add && x.line === left : !del && x.line === right),
                  )
                : [];

              return (
                '<div class="patch-row ' +
                (add ? "added" : del ? "removed" : !line ? "chunk" : "") +
                '"><i>' +
                (line && !add ? left++ : "") +
                "</i><i>" +
                (line && !del ? right++ : "") +
                "</i><code>" +
                esc(l) +
                "</code></div>" +
                linked.map(note).join("")
              );
            })
            .join("");
          return { name, plus, minus, html };
        })
      : [];
  }
  function diff(raw, findings) {
    const files = parse(raw, findings);
    if (!files.length) return empty("No file changes. Review the agent’s findings above.");
    const total = (k) => files.reduce((n, f) => n + f[k], 0);
    return (
      '<div class="line diff-heading"><b>' +
      files.length +
      " file" +
      (files.length === 1 ? "" : "s") +
      ' changed</b><span class="plus">+' +
      total("plus") +
      '</span><span class="minus">−' +
      total("minus") +
      "</span></div>" +
      files
        .map(
          (file) =>
            '<details class="file" open><summary>' +
            esc(file.name) +
            ' <span class="plus">+' +
            file.plus +
            '</span> <span class="minus">−' +
            file.minus +
            '</span></summary><div class="patch">' +
            file.html +
            "</div></details>",
        )
        .join("")
    );
  }
  function note(n) {
    return (
      '<article class="finding"><strong>' +
      esc(n.author) +
      (n.severity ? " · " + esc(n.severity) : "") +
      "</strong><small>" +
      esc(n.path) +
      (n.line ? " L" + Number(n.line) : "") +
      "</small><p>" +
      esc(n.body) +
      "</p></article>"
    );
  }
  function findings(t) {
    return [...(t.report?.items || []), ...(t.pr?.inline || [])];
  }
  function reviewer(t) {
    const r = t.report,
      pr = t.pr,
      all = findings(t);
    const active = t.state === "review" && tool() === "CodeRabbit";
    const cli = active && !state.demo && t.commit && t.commit !== t.base;
    const github = active && state.workflow.github && pr?.state === "OPEN" && !pr.stale;
    return (
      (active || r
        ? '<div class="rabbit-panel"><div class="wrap"><h3>CodeRabbit</h3>' +
          (r
            ? '<span class="minor">' +
              esc(r.status) +
              (r.items?.length
                ? " · " + r.items.length + (r.items.length === 1 ? " finding" : " findings")
                : "") +
              "</span>"
            : "") +
          (cli || r?.status === "Running"
            ? r?.status === "Running"
              ? '<button id="stop-cli">Cancel review</button>'
              : '<button id="review-cli">' + (r ? "Review again" : "Review with CLI") + "</button>"
            : "") +
          (github
            ? t.requested
              ? '<span class="minor">PR review requested</span>'
              : '<button id="rabbit-pr">Request PR review</button>'
            : "") +
          "</div>" +
          (r?.message ? '<p class="minor">' + esc(r.message) + "</p>" : "") +
          (active && state.demo
            ? '<p class="minor">Example feedback only. Live review is available in the local CLI.</p>'
            : "") +
          (cli && !state.providers.coderabbit
            ? '<p class="minor">For local review install the CodeRabbit CLI and run coderabbit auth login.</p>'
            : "") +
          "</div>"
        : "") +
      (pr?.stale
        ? '<div class="note bad">The remote head changed. These notes belong to the earlier submission.</div>'
        : "") +
      (pr?.inlineError
        ? '<div class="note bad">Unable to refresh inline comments. Check gh permissions.</div>'
        : "") +
      (all.length
        ? "<details><summary>Findings · " + all.length + "</summary>" + all.map(note).join("") + "</details>"
        : "")
    );
  }
  function confirmReview(t, remote) {
    form(
      remote ? "Request CodeRabbit on GitHub" : "Review with CodeRabbit CLI",
      "confirm-rabbit",
      "<p>" +
        esc(t.title) +
        '</p><p class="muted">' +
        (remote
          ? "Post @coderabbitai review on " + esc(t.pr.url) + "? The CodeRabbit GitHub app must be installed."
          : "Run the local CodeRabbit CLI on " +
            esc(t.commit.slice(0, 12)) +
            " against " +
            esc(t.base.slice(0, 12)) +
            "? CodeRabbit receives the change and relevant context. This runs on the host outside the coding agent sandbox.") +
        " Provider usage may apply. Findings are for you to review.</p>",
      remote ? "Post review request" : "Run review",
    );
    $("#confirm-rabbit").onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      await mutate({ action: remote ? "rabbit-pr" : "review-cli", id: t.id });
    };
  }
  function pull(t) {
    const pr = t.pr;
    if (!pr) return "";
    const safe = /^https:\/\/github\.com\//.test(pr.url);
    return (
      '<div class="wrap pr">' +
      (safe ? '<a href="' + esc(pr.url) + '" target="_blank" rel="noopener noreferrer">' : "<b>") +
      "PR #" +
      pr.number +
      (safe ? " " + icon("arrow") + "</a>" : "</b>") +
      [
        pr.state,
        pr.decision,
        "CI · " + pr.checks,
        pr.conflict ? "Merge conflict" : "",
        tool() !== "You" ? (pr.matched ? "Feedback · " : "Waiting for · ") + tool() : "",
      ]
        .filter(Boolean)
        .map((k) => "<span>" + esc(k) + "</span>")
        .join("") +
      "</div>" +
      (pr.notes
        ? "<details><summary>Review comments</summary><pre>" + esc(pr.notes) + "</pre></details>"
        : "")
    );
  }
  function details(t) {
    const pending = t.state === "review";
    const publishing = state.workflow.github && !state.demo;
    const open = publishing && t.pr?.state === "OPEN";
    return (
      '<div class="wrap"><span class="minor">' +
      esc(t.id) +
      '</span><span class="status ' +
      t.state +
      '">' +
      (t.next ? "Changes requested" : statuses[t.state]) +
      "</span>" +
      avatar(agent(t.agent), "xs") +
      esc(who(t.agent)) +
      '<button class="plain link" data-task="' +
      t.id +
      '">Task & log ' +
      icon("arrow") +
      "</button></div><h2>" +
      esc(t.title) +
      "</h2>" +
      (t.branch
        ? '<div class="line branch-name">' +
          icon("branch") +
          "<code>" +
          esc(t.branch) +
          "  " +
          esc(t.commit?.slice(0, 10)) +
          "</code></div>"
        : "") +
      pull(t) +
      reviewer(t) +
      (t.result ? "<p>" + esc(t.result) + "</p>" : "") +
      (t.feedback ? '<div class="note">' + esc(t.feedback) + " · " + esc(t.next) + "</div>" : "") +
      (pending
        ? '<div class="wrap decision">' +
          (publishing && !t.pr && t.commit && t.commit !== t.base
            ? '<button id="publish">' + icon("branch") + "Publish PR</button>"
            : "") +
          '<button id="revise">Request changes</button>' +
          (open
            ? '<span class="minor">Merge on GitHub</span>'
            : action("done", icon("done") + "Approve & mark done", "primary", t.id)) +
          '</div><small class="minor">' +
          (state.demo
            ? "Sample review · No remote changes."
            : open
              ? "Checks and merge state sync every 20 seconds."
              : "Approval records your decision. Merge the branch manually.") +
          "</small>"
        : "") +
      diff(t.diff, findings(t))
    );
  }
  async function page() {
    const list = state.tasks
      .filter((t) => t.state === "review")
      .reverse()
      .concat(state.tasks.filter((t) => t.state === "done" || t.next).reverse());
    if (!list.some((t) => t.id === current)) current = list[0]?.id;
    const nextStamp = JSON.stringify([list, current, issue, state.workflow]);
    if (nextStamp === stamp) return;
    stamp = nextStamp;
    const n = ++request;
    const root = $("#alternate");
    root.innerHTML =
      '<div class="toolbar"><div class="line"><h1>Code review</h1><span class="count">' +
      count("review") +
      ' pending</span></div><div class="wrap">' +
      (state.workflow.github ? '<button id="sync">Sync PRs</button>' : "") +
      action("workflow", icon("settings") + "Reviewer · " + esc(tool())) +
      "</div></div>" +
      (issue ? '<div class="note bad">' + esc(issue) + "</div>" : "") +
      '<div class="review-grid"><aside class="panel"><h2>Changes & pull requests</h2>' +
      (list
        .map(
          (t) =>
            '<button class="review-choice" data-review-id="' +
            t.id +
            '" aria-pressed="' +
            (t.id === current) +
            '"><div class="line">' +
            indicator(t) +
            "<b>" +
            t.id +
            "</b> · " +
            esc(who(t.agent)) +
            "</div><span>" +
            esc(t.title) +
            "</span><small>" +
            (t.pr ? "PR #" + t.pr.number + " · " : "") +
            (t.next
              ? "Changes requested"
              : t.reportStatus === "Running"
                ? "Reviewing with CodeRabbit"
                : t.state === "review"
                  ? "Awaiting review"
                  : "Completed") +
            "</small></button>",
        )
        .join("") || empty("No submissions yet.")) +
      '</aside><section class="panel" id="change">' +
      (list.length
        ? empty("Loading patch…")
        : empty("Completed agent work will appear here.") + action("new", "New task", "primary")) +
      "</section></div>";
    root.querySelectorAll("[data-review-id]").forEach((b) => (b.onclick = () => go(b.dataset.reviewId)));
    if ($("#sync")) $("#sync").onclick = () => sync(true);
    if (!current) return;
    try {
      const t = await api("tasks/" + current);
      if (n !== request || view !== "review") return;
      shown = t;
      $("#change").innerHTML = details(t);
      if ($("#review-cli")) $("#review-cli").onclick = () => confirmReview(t, false);
      if ($("#rabbit-pr")) $("#rabbit-pr").onclick = () => confirmReview(t, true);
      if ($("#stop-cli")) $("#stop-cli").onclick = () => mutate({ action: "stop-review", id: t.id });
      if ($("#revise")) $("#revise").onclick = () => revise(t);
      if ($("#publish")) $("#publish").onclick = () => publish(t);
    } catch (e) {
      if (n === request) {
        stamp = "";
        $("#change").textContent = e.message;
      }
    }
  }
  function revise(t) {
    form(
      "Request changes",
      "changes",
      "<p>" +
        esc(t.title) +
        "</p><label>Feedback for " +
        esc(who(t.agent)) +
        '<textarea name="notes" maxlength="3000" required autofocus placeholder="What should change before approval?"></textarea></label><p class="muted">Queues a new run for the same agent starting from the submitted commit when available. ' +
        (state.demo ? "Demo only." : "This can use provider credits.") +
        "</p>",
      "Send for revision",
    );
    $("#changes").onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      const out = await mutate({ action: "revise", id: t.id, body: e.target.elements.notes.value });
      if (out) {
        navigate("office");
        Office.focus(t.agent);
        toast(out.id + " queued for revision.");
      }
    };
  }
  function publish(t) {
    form(
      "Publish pull request",
      "publish-confirm",
      "<p>Push " +
        esc(t.commit.slice(0, 12)) +
        " to GitHub origin and open or update the pull request for " +
        esc(t.title) +
        '?</p><p class="muted">The commit and its history will leave this computer. Check the repository and patch first. You control merging.</p>',
      "Push & publish",
    );
    $("#publish-confirm").onsubmit = (e) => {
      e.preventDefault();
      e.stopPropagation();
      mutate({ action: "publish", id: t.id });
    };
  }
  return { page, goto: go, leave, actions, workflow, indicators };
})();
