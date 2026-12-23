"use strict";
const Review = (() => {
  let current,
    shown,
    stamp,
    request = 0,
    syncTimer,
    issue = "",
    syncing = false;
  const count = (key) => state.tasks.filter((task) => task.state === key).length;
  const tool = () => state.workflow.reviewer || textYou;
  const todos = () =>
    state.tasks.filter((task) => task.state === stateReview || task.state === stateFailed || task.state === stateBlocked);
  const plans = () => state.messages.filter((message) => message.plan?.length && !message.decision);
  const flags = ["queued", "running", "review", "done"];
  async function sync(manual = false) {
    if (syncing || document.hidden || !state.workflow.github) return;
    syncing = true;
    try {
      await api(pathAction, { action: actionSync });
      issue = "";
      if (manual) toast("Pull requests synced.");
    } catch (error) {
      issue = error.message;
      if (manual) toast(issue);
    } finally {
      syncing = false;
      indicators();
      if (view === viewReview) page();
    }
  }
  function indicators() {
    const items = todos().length + plans().length + (issue ? 1 : 0);
    queryElement("#npending").textContent = count(keyReview) || "";
    queryElement("#attention span").textContent = items;
    queryElement("#attention").classList.toggle(classNameHot, !!items);
    queryElement("#attention").title = items + " action items";
    if (state.workflow.github && !syncTimer) {
      syncTimer = setInterval(sync, indicatorsSetIntervalInterval);
      sync();
    }
    if (!state.workflow.github) {
      clearInterval(syncTimer);
      syncTimer = 0;
      issue = "";
    }
    const area = queryElement("#conveyor");
    area.hidden = !state.agents.length;
    const row = flags
      .map((key, index) => {
        const label = [textQueue, textCode, textReview2, textDoneValue][index];
        return (
          '<button class="plain ' +
          key +
          '" data-stage="' +
          key +
          '" title="' +
          (index === indicatorsIndex ? "Code review · " + esc(tool()) : label) +
          '">' +
          icon([textBoard, textTerminal, textBranch, textDone][index]) +
          "<span>" +
          label +
          "</span><b>" +
          count(key) +
          "</b></button>"
        );
      })
      .join('<i class="track"></i>');
    if (area.innerHTML !== row) area.innerHTML = row;
    area.classList.toggle(classNameMoving, !!count(keyRunning) && !state.paused);
    area.onclick = (event) => {
      const key = event.target.closest("[data-stage]")?.dataset.stage;
      if (!key) return;
      if (key === keyReview) return go();
      agentFilter = "";
      taskFilter = key;
      navigate(whichTasks);
    };
  }
  function actions() {
    const list = todos();
    show(
      "Action items",
      (issue ? '<div class="note bad">' + esc(issue) + "</div>" : "") +
        plans()
          .map((plan) => action(keyProposal, "Review plan · " + esc(who(plan.agent)), "", plan.id))
          .join("") +
        list
          .map(
            (task) =>
              '<div class="line action-row"><div>' +
              esc(task.title) +
              '<small class="minor">' +
              esc(who(task.agent)) +
              " · " +
              (task.state === stateBlocked
                ? "Needs input"
                : task.state === stateFailed
                  ? stateFailedValue
                  : task.pr?.conflict
                    ? conflictConflict
                    : task.pr?.decision || "Waiting for review") +
              "</small></div>" +
              ([stateFailed, stateBlocked].includes(task.state)
                ? '<button data-task="' + task.id + '">Inspect</button>'
                : action(keyReview, txtReview, "", task.id)) +
              "</div>",
          )
          .join("") +
        (list.length || plans().length || issue ? "" : empty("You’re all caught up.")),
    );
  }
  const reviewerNamed = (name) => (state.reviewers || []).find((reviewer) => reviewer.name === name);
  function workflow() {
    const known = (state.reviewers || []).map((reviewer) => reviewer.name),
      custom = !known.includes(tool());
    form(
      "Review workflow",
      nameWorkflowForm,
      (state.demo ? "" : "<label>Applies to" + field(nameScope, { project: "This project", office: "Whole office" }, scopeProject) + "</label>") +
      "<label>Code review tool" +
        field(
          nameReviewer,
          Object.fromEntries([...known, textCustom].map((name) => [name, name])),
          custom ? currentCustom : tool(),
        ) +
        "</label>" +
        '<label id="custom-review">Reviewer account<input maxlength="64" name="custom" value="' +
        (custom ? esc(tool()) : "") +
        '"></label>' +
        '<label class="check"><input type="checkbox" name="github" ' +
        (state.workflow.github ? "checked " : "") +
        (state.demo ? demoDisabled : "") +
        ">Sync GitHub pull requests</label>" +
        '<p class="muted">' +
        (state.demo
          ? "The demo uses sample reviews. GitHub connections are available in the downloaded CLI."
          : "Uses your signed-in gh CLI. Publish a branch from Code review. Openet checks PRs every 20 seconds while this page is visible. You merge on GitHub.") +
        "</p>" +
        (state.demo
          ? ""
          : '<label class="check"><input type="checkbox" name="autoPublish" ' +
            (state.workflow.autoPublish ? autoPublishChecked : "") +
            '>Publish finished tasks automatically</label><p class="muted">When an agent finishes a task with changes, Openet pushes its branch and opens a draft pull request, before you have reviewed it. Merging stays manual. Needs GitHub sync.</p><label class="check"><input type="checkbox" name="autoRevise" ' +
            (state.workflow.autoRevise ? autoReviseChecked : "") +
            '>Let agents address requested changes</label><p class="muted">When you submit a review with comments on the pull request, or the chosen reviewer leaves findings on it, the agent gets that feedback and updates the same pull request. Only your GitHub account and the chosen reviewer count; other people’s comments are ignored. Up to three rounds per task. Needs automatic publishing.</p><label class="check"><input type="checkbox" name="planIssues" ' +
            (state.workflow.planIssues ? planIssuesChecked : "") +
            '>Create a GitHub issue for each planned task</label><p class="muted">When a plan from the team lead is accepted, Openet opens one issue per task under your GitHub account, with the assignment written by the lead as its text. The pull request of the task then closes its issue. Needs GitHub sync.</p><label class="check"><input type="checkbox" name="planSpecs" ' +
            (state.workflow.planSpecs ? planSpecsChecked : "") +
            '>Have the lead write a technical spec</label><p class="muted">The team lead adds a technical spec to each plan. When you accept the plan, Openet commits the spec as a Markdown file on its own branch and opens a draft pull request for it under your GitHub account. Needs GitHub sync.</p><label id="spec-folder">Spec folder<input maxlength="120" name="specFolder" placeholder="' +
            specFolderDefault +
            '" value="' +
            esc(state.workflow.specFolder || "") +
            '"></label>') +
        '<p class="muted">A reviewer with a local CLI can review the submitted commit with that signed-in CLI, and one with a GitHub app can be asked for a review on a GitHub PR. Other reviewers are tracked by account. GitHub PR requests require confirmation.</p>' +
        (state.demo
          ? ""
          : '<div id="auto-review"><label class="check"><input type="checkbox" name="reviewNew" ' +
            (state.workflow.reviewNew ? reviewNewChecked : "") +
            '>Review new commits automatically</label><p class="muted">This lets the local CLI of the reviewer send future changes for review. Usage may incur fees.</p><label class="check"><input type="checkbox" name="correct" ' +
            (state.workflow.correct ? correctChecked : "") +
            '>Allow one SBX correction per submission</label><p class="muted">Completed CLI findings can trigger one follow-up edit and another review.</p></div>'),
      "Save workflow",
    );
    const formElement = queryElement("#workflow-form");
    function showCustom() {
      queryElement("#custom-review").hidden = formElement.elements.reviewer.value !== valueCustomValue;
      if (queryElement("#auto-review")) {
        queryElement("#auto-review").hidden = !reviewerNamed(formElement.elements.reviewer.value)?.local;
        formElement.elements.correct.disabled = !formElement.elements.reviewNew.checked;
      }
      if (formElement.elements.autoPublish) {
        formElement.elements.autoPublish.disabled = !formElement.elements.github.checked;
        formElement.elements.autoRevise.disabled = formElement.elements.autoPublish.disabled || !formElement.elements.autoPublish.checked;
        formElement.elements.planIssues.disabled = !formElement.elements.github.checked;
        formElement.elements.planSpecs.disabled = !formElement.elements.github.checked;
        queryElement("#spec-folder").hidden = formElement.elements.planSpecs.disabled || !formElement.elements.planSpecs.checked;
      }
    }
    formElement.onchange = showCustom;
    showCustom();
    formElement.onsubmit = (event) => {
      event.preventDefault();
      event.stopPropagation();
      const reviewer = formElement.elements.reviewer.value;
      mutate({
        action: actionWorkflow,
        scope: formElement.elements.scope?.value || scopeProject,
        workflow: {
          github: formElement.elements.github.checked,
          autoPublish: formElement.elements.github.checked && !!formElement.elements.autoPublish?.checked,
          autoRevise: formElement.elements.github.checked && !!formElement.elements.autoPublish?.checked && !!formElement.elements.autoRevise?.checked,
          planIssues: formElement.elements.github.checked && !!formElement.elements.planIssues?.checked,
          planSpecs: formElement.elements.github.checked && !!formElement.elements.planSpecs?.checked,
          specFolder: formElement.elements.specFolder?.value.trim() || "",
          reviewNew: !!reviewerNamed(reviewer)?.local && !!formElement.elements.reviewNew?.checked,
          correct: !!reviewerNamed(reviewer)?.local && !!formElement.elements.reviewNew?.checked && !!formElement.elements.correct?.checked,
          reviewer: reviewer === reviewerCustom ? formElement.elements.custom.value.trim() : reviewer,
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
    if (view !== viewReview) {
      view = viewReview;
    }
    current = id;
    navigate(whichReview);
  }
  function parse(raw, findings) {
    return raw
      ? raw.split(/(?=^diff --git )/m).map((chunk) => {
          const rows = chunk.trimEnd().split("\n");
          const name =
            rows.find((row) => row.startsWith("+++ b/"))?.slice(parseSliceStart) ||
            rows.find((row) => row.startsWith("--- a/"))?.slice(parseSliceStart) ||
            rows[0].split(" b/").slice(-1)[0] ||
            nameChanges;
          let left = 0,
            right = 0,
            plus = 0,
            minus = 0,
            inHunk = false;
          const html = rows
            .map((row) => {
              const match = row.match(/^@@ -(\d+)(?:,\d+)? \+(\d+)/);
              if (match) {
                left = Number(match[1]);
                right = Number(match[parseMatchIndex]);
                inHunk = true;
              }
              if (!inHunk && /^(diff --git |index |--- |\+\+\+ )/.test(row)) return "";
              const line = inHunk && !match && !row.startsWith("\\");
              const add = line && row[0] === "+",
                del = line && row[0] === "-";
              if (add) plus++;
              if (del) minus++;
              const linked = line
                ? findings.filter(
                    (finding) =>
                      finding.path === name &&
                      (finding.side === sideLEFT ? !add && finding.line === left : !del && finding.line === right),
                  )
                : [];

              return (
                '<div class="patch-row ' +
                (add ? addAdded : del ? delRemoved : !line ? lineChunk : "") +
                '"><i>' +
                (line && !add ? left++ : "") +
                "</i><i>" +
                (line && !del ? right++ : "") +
                "</i><code>" +
                esc(row) +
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
    const total = (field) => files.reduce((total, file) => total + file[field], 0);
    return (
      '<div class="line diff-heading"><b>' +
      files.length +
      " file" +
      (files.length === 1 ? "" : textS) +
      ' changed</b><span class="plus">+' +
      total(fieldPlus) +
      '</span><span class="minus">−' +
      total(fieldMinus) +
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
  function note(finding) {
    return (
      '<article class="finding"><strong>' +
      esc(finding.author) +
      (finding.severity ? " · " + esc(finding.severity) : "") +
      "</strong><small>" +
      esc(finding.path) +
      (finding.line ? " L" + Number(finding.line) : "") +
      "</small>" +
      Markdown.render(finding.body) +
      "</article>"
    );
  }
  function findings(task) {
    return [...(task.report?.items || []), ...(task.pr?.inline || [])];
  }
  function reviewer(task) {
    const report = task.report,
      pr = task.pr,
      all = findings(task);
    const chosen = reviewerNamed(tool());
    const active = task.state === stateReview && !!(chosen?.local || chosen?.requestComment);
    const cli = active && chosen.local && !state.demo && task.commit && task.commit !== task.base;
    const github = active && chosen.requestComment && state.workflow.github && pr?.state === stateOPEN && !pr.stale;
    return (
      (active || report
        ? '<div class="rabbit-panel"><div class="wrap"><h3>' + esc(tool()) + "</h3>" +
          (report
            ? '<span class="minor">' +
              esc(report.status) +
              (report.items?.length
                ? " · " + report.items.length + (report.items.length === 1 ? " finding" : " findings")
                : "") +
              "</span>"
            : "") +
          (cli || report?.status === statusRunning
            ? report?.status === statusRunning
              ? '<button id="stop-cli">Cancel review</button>'
              : '<button id="review-cli">' + (report ? "Review again" : "Review with CLI") + "</button>"
            : "") +
          (github
            ? task.requested
              ? '<span class="minor">PR review requested</span>'
              : '<button id="rabbit-pr">Request PR review</button>'
            : "") +
          "</div>" +
          (report?.message ? '<p class="minor">' + esc(report.message) + "</p>" : "") +
          (active && state.demo
            ? '<p class="minor">Example feedback only. Live review is available in the local CLI.</p>'
            : "") +
          (cli && !state.providers[chosen.executable]
            ? '<p class="minor">For local review, ' + esc(chosen.setupHint) + ".</p>"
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
  function confirmReview(task, remote) {
    form(
      remote ? "Request " + esc(tool()) + " on GitHub" : "Review with " + esc(tool()) + " CLI",
      nameConfirmRabbit,
      "<p>" +
        esc(task.title) +
        '</p><p class="muted">' +
        (remote
          ? "Post " + esc(reviewerNamed(tool())?.requestComment) + " on " + esc(task.pr.url) + "? The " + esc(tool()) + " GitHub app must be installed."
          : "Run the local " + esc(tool()) + " CLI on " +
            esc(task.commit.slice(0, confirmReviewSliceEnd)) +
            " against " +
            esc(task.base.slice(0, confirmReviewSliceEnd)) +
            "? " + esc(tool()) + " receives the change and relevant context. This runs on the host outside the coding agent sandbox.") +
        " Provider usage may apply. Findings are for you to review.</p>",
      remote ? "Post review request" : "Run review",
    );
    queryElement("#confirm-rabbit").onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      await mutate({ action: remote ? actionRabbitPr : actionReviewCli, id: task.id });
    };
  }
  function tracked(task) {
    if (!task.issue) return task.issueNote ? '<div class="note bad">Issue creation failed · ' + esc(task.issueNote) + "</div>" : "";
    const safe = /^https:\/\/github\.com\//.test(task.issueUrl);
    return (
      '<div class="wrap pr">' +
      (safe ? '<a href="' + esc(task.issueUrl) + '" target="_blank" rel="noopener noreferrer">' : "<b>") +
      "Issue #" +
      task.issue +
      (safe ? " " + icon(nameArrow) + "</a>" : "</b>") +
      "</div>"
    );
  }
  function pull(task) {
    const pr = task.pr;
    if (!pr) return "";
    const safe = /^https:\/\/github\.com\//.test(pr.url);
    return (
      '<div class="wrap pr">' +
      (safe ? '<a href="' + esc(pr.url) + '" target="_blank" rel="noopener noreferrer">' : "<b>") +
      "PR #" +
      pr.number +
      (safe ? " " + icon(nameArrow) + "</a>" : "</b>") +
      [
        pr.state,
        pr.decision,
        "CI · " + pr.checks,
        pr.conflict ? "Merge conflict" : "",
        tool() !== toolYou ? (pr.matched ? "Feedback · " : "Waiting for · ") + tool() : "",
      ]
        .filter(Boolean)
        .map((label) => "<span>" + esc(label) + "</span>")
        .join("") +
      "</div>" +
      (pr.notes
        ? "<details><summary>Review comments</summary><pre>" + esc(pr.notes) + "</pre></details>"
        : "")
    );
  }
  function details(task) {
    const pending = task.state === stateReview;
    const publishing = state.workflow.github && !state.demo;
    const open = publishing && task.pr?.state === stateOPEN;
    return (
      '<div class="wrap"><span class="minor">' +
      esc(task.id) +
      '</span><span class="status ' +
      task.state +
      '">' +
      (task.next ? "Changes requested" : statuses[task.state]) +
      "</span>" +
      avatar(agent(task.agent), sizeXs) +
      esc(who(task.agent)) +
      '<button class="plain link" data-task="' +
      task.id +
      '">Task & log ' +
      icon(nameArrow) +
      "</button></div><h2>" +
      esc(task.title) +
      "</h2>" +
      (task.branch
        ? '<div class="line branch-name">' +
          icon(nameBranch) +
          "<code>" +
          esc(task.branch) +
          "  " +
          esc(task.commit?.slice(0, detailsSliceEnd)) +
          "</code></div>"
        : "") +
      tracked(task) +
      pull(task) +
      reviewer(task) +
      (task.result ? Markdown.render(task.result) : "") +
      (task.feedback ? '<div class="note">' + esc(task.feedback) + " · " + esc(task.next) + "</div>" : "") +
      (task.publishNote && !task.pr ? '<div class="note bad">Automatic publishing failed · ' + esc(task.publishNote) + "</div>" : "") +
      (pending
        ? '<div class="wrap decision">' +
          (publishing && !task.pr && task.commit && task.commit !== task.base
            ? '<button id="publish">' + icon(nameBranch) + "Publish PR</button>"
            : "") +
          '<button id="revise">Request changes</button>' +
          (open
            ? '<span class="minor">Merge on GitHub</span>'
            : action(keyDone, icon(nameDone) + "Approve & mark done", cssPrimary, task.id)) +
          '</div><small class="minor">' +
          (state.demo
            ? "Sample review · No remote changes."
            : open
              ? "Checks and merge state sync every 20 seconds."
              : "Approval records your decision. Merge the branch manually.") +
          "</small>"
        : "") +
      diff(task.diff, findings(task))
    );
  }
  async function page() {
    const list = state.tasks
      .filter((task) => task.state === stateReview)
      .reverse()
      .concat(state.tasks.filter((task) => task.state === stateDone || task.next).reverse());
    if (!list.some((task) => task.id === current)) current = list[0]?.id;
    const nextStamp = JSON.stringify([list, current, issue, state.workflow]);
    if (nextStamp === stamp) return;
    stamp = nextStamp;
    const ticket = ++request;
    const root = queryElement("#alternate");
    root.innerHTML =
      '<div class="toolbar"><div class="line"><h1>Code review</h1><span class="count">' +
      count(keyReview) +
      ' pending</span></div><div class="wrap">' +
      (state.workflow.github ? '<button id="sync">Sync PRs</button>' : "") +
      action(keyWorkflow, icon(nameSettings) + "Reviewer · " + esc(tool())) +
      "</div></div>" +
      (issue ? '<div class="note bad">' + esc(issue) + "</div>" : "") +
      '<div class="review-grid"><aside class="panel"><h2>Changes & pull requests</h2>' +
      (list
        .map(
          (task) =>
            '<button class="review-choice" data-review-id="' +
            task.id +
            '" aria-pressed="' +
            (task.id === current) +
            '"><div class="line">' +
            indicator(task) +
            "<b>" +
            task.id +
            "</b> · " +
            esc(who(task.agent)) +
            "</div><span>" +
            esc(task.title) +
            "</span><small>" +
            (task.pr ? "PR #" + task.pr.number + " · " : "") +
            (task.next
              ? "Changes requested"
              : task.reportStatus === reportStatusRunning
                ? "Reviewing with " + esc(tool())
                : task.state === stateReview
                  ? "Awaiting review"
                  : textCompleted) +
            "</small></button>",
        )
        .join("") || empty("No submissions yet.")) +
      '</aside><section class="panel" id="change">' +
      (list.length
        ? empty("Loading patch…")
        : empty("Completed agent work will appear here.") + action(keyNew, "New task", cssPrimary)) +
      "</section></div>";
    root.querySelectorAll("[data-review-id]").forEach((button) => (button.onclick = () => go(button.dataset.reviewId)));
    if (queryElement("#sync")) queryElement("#sync").onclick = () => sync(true);
    if (!current) return;
    try {
      const task = await api(currentTasks + current);
      if (ticket !== request || view !== viewReview) return;
      shown = task;
      queryElement("#change").innerHTML = details(task);
      if (queryElement("#review-cli")) queryElement("#review-cli").onclick = () => confirmReview(task, false);
      if (queryElement("#rabbit-pr")) queryElement("#rabbit-pr").onclick = () => confirmReview(task, true);
      if (queryElement("#stop-cli")) queryElement("#stop-cli").onclick = () => mutate({ action: actionStopReview, id: task.id });
      if (queryElement("#revise")) queryElement("#revise").onclick = () => revise(task);
      if (queryElement("#publish")) queryElement("#publish").onclick = () => publish(task);
    } catch (error) {
      if (ticket === request) {
        stamp = "";
        queryElement("#change").textContent = error.message;
      }
    }
  }
  function revise(task) {
    form(
      "Request changes",
      nameChangesValue,
      "<p>" +
        esc(task.title) +
        "</p><label>Feedback for " +
        esc(who(task.agent)) +
        '<textarea name="notes" maxlength="3000" required autofocus placeholder="What should change before approval?"></textarea></label><p class="muted">Queues a new run for the same agent starting from the submitted commit when available. ' +
        (state.demo ? "Demo only." : "This can use provider credits.") +
        "</p>",
      "Send for revision",
    );
    queryElement("#changes").onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      const out = await mutate({ action: actionRevise, id: task.id, body: event.target.elements.notes.value });
      if (out) {
        navigate(whichOffice);
        Office.focus(task.agent);
        toast(out.id + " queued for revision.");
      }
    };
  }
  function publish(task) {
    form(
      "Publish pull request",
      namePublishConfirm,
      "<p>Push " +
        esc(task.commit.slice(0, publishSliceEnd)) +
        " to GitHub origin and open or update the pull request for " +
        esc(task.title) +
        '?</p><p class="muted">The commit and its history will leave this computer. Check the repository and patch first. You control merging.</p>',
      "Push & publish",
    );
    queryElement("#publish-confirm").onsubmit = (event) => {
      event.preventDefault();
      event.stopPropagation();
      mutate({ action: actionPublish, id: task.id });
    };
  }
  return { page, goto: go, leave, actions, workflow, indicators };
})();
