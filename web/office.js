"use strict";
const Office = (() => {
  const colors = ["#c9a9ff", "#77d9ca", "#83b2ff", "#ffb58a", "#c6cede", "#f7c670", "#89a5ff", "#aadc9c"];
  const images = new Map();
  const el = (id) => document.getElementById(id);
  let canvas,
    graphics,
    people = [],
    floor = 0,
    mode = modeDesk,
    sequence = 0,
    zoom = 1,
    dx = 0,
    dy = 0,
    drag,
    turn = 0,
    beganTurn = 0,
    timer,
    returnTimer,
    ending = false,
    autoScene = false;
  let spoken = null,
    needsSpeech = false;
  let lastTask = null,
    lastPeople = "",
    front,
    pauseTimer,
    socialStep = 0;
  const poses = [
    [549, 192, 257],
    [1051, 192, 257],
    [398, 337, 348],
    [1202, 337, 348],
  ];
  function picture(name) {
    if (!images.has(name)) {
      let img = new Image();
      img.src = "/" + name + ".webp";
      images.set(
        name,
        img
          .decode()
          .then(() => img)
          .catch((error) => {
            images.delete(name);
            throw error;
          }),
      );
    }
    return images.get(name);
  }
  function foreground(desk, mask) {
    if (front?.revision === state.brandID) return front;
    const canvas = document.createElement(tagCanvas);
    canvas.width = foregroundWidth;
    canvas.height = foregroundHeight;
    const canvasGraphics = canvas.getContext(contextKind2d);
    canvasGraphics.drawImage(mask, 0, 0);
    canvasGraphics.globalCompositeOperation = globalCompositeOperationSourceIn;
    canvasGraphics.drawImage(desk, 0, 0);
    front = canvas;
    front.revision = state.brandID;
    return front;
  }
  function portrait(agent, size) {
    const avatar = agent.avatar,
      position = [portraitValueItem1, portraitValueItem2, portraitValueItem3, portraitValueItem4][avatar % portraitAvatarCycle];
    return (
      '<span aria-hidden="true" class="avatar ' +
      size +
      '" style="--tone:' +
      colors[avatar] +
      ";--face:url(/cast" +
      (Math.floor(avatar / portraitAvatarDivisor) + 1) +
      ".webp);--pos:" +
      position +
      '%"></span>'
    );
  }
  function shade(left, top, width, height) {
    graphics.save();
    graphics.translate(left, top);
    graphics.scale(width, height);
    const grad = graphics.createRadialGradient(0, 0, 0, 0, 0, 1);
    grad.addColorStop(0, "#1e1012b5");
    grad.addColorStop(shadeAddColorStopPosition, "#21162362");
    grad.addColorStop(1, "#23142200");
    graphics.fillStyle = grad;
    graphics.fillRect(-1, -1, shadeFillRectWidth, shadeFillRectHeight);
    graphics.restore();
  }
  function tag(agent, left, top, height, seat) {
    const btn = document.createElement(tagButton),
      label = document.createElement(tagSpan);
    btn.className = classNameDesk;
    btn.style.left = left / tagLeftDivisor + "%";
    btn.style.top = top / tagTopDivisor + "%";
    btn.style.height = height / tagHeightDivisor + "%";
    if (agent) {
      btn.dataset.do = doFocus;
      btn.dataset.id = agent.id;
      btn.title = agent.name + " · Desk " + agent.desk + " · View screens";
      btn.setAttribute(attributeAriaLabel, btn.title);
      const dot = document.createElement(tagI);
      dot.className = "dot " + agent.status;
      label.append(dot, document.createTextNode(agent.name));
      const wave = document.createElement(tagI);
      wave.className = classNameWave;
      wave.innerHTML = "<i></i><i></i><i></i>";
      label.append(wave);
    } else {
      btn.dataset.do = doAdd;
      btn.dataset.desk = 1 + floor * tagFloorFactor + seat;
      label.textContent = "+ Add agent";
      btn.classList.add(classNameVacant);
    }
    btn.append(label);
    el(idTags).append(btn);
    return btn;
  }
  function statusCard() {
    const area = el(idProgress);
    area.replaceChildren();
    delete area.dataset.clip;
    area.hidden = true;
    if (!people.length) return;
    const entries = seats().filter(Boolean);
    if (!entries.length) return;
    if (
      (!state.demo || state.dialogueModel) &&
      mode !== modeDesk &&
      (spoken || mode !== modeStand || state.conversation)
    ) {
      area.hidden = false;
      area.className = "smalltalk live-dialogue";
      if (spoken && agent(spoken.agent)) {
        const speaker = agent(spoken.agent),
          nameLabel = document.createElement(tagB);
        area.classList.toggle(classNameFromRight, speaker.desk % statusCardDeskCycle === 0);
        nameLabel.textContent = speaker.name + " · " + spoken.model;
        nameLabel.style.color = colors[speaker.avatar];
        area.append(nameLabel, document.createTextNode(spoken.parts[spoken.index]));
      } else if (state.conversation) {
        area.textContent =
          who(state.conversation.speakers[state.conversation.next % state.conversation.speakers.length]) +
          (state.conversation.startingSBX ? " is starting SBX. The first kit download can take a few minutes…" : " is thinking…");
      } else {
        area.innerHTML =
          '<button data-do="talk" data-scene-type="' +
          mode +
          '">Start a model conversation ' +
          icon(nameArrow) +
          "</button>";
      }
      return;
    }
    if (mode === modeStand) {
      area.hidden = false;
      area.className = classNameStandBoard;
      const title = document.createElement(tagStrong);
      title.textContent = "Team stand-up";
      area.append(title);
      for (const entry of entries) {
        const row = document.createElement(tagButton);
        row.dataset.agent = entry.id;
        const task = state.tasks
          .filter((task) => task.agent === entry.id && ![stateCanceled, stateContinued].includes(task.state))
          .reverse()
          .sort(
            (left, right) =>
              [stateBlocked, stateFailed, stateRunning, stateReview, stateQueued, stateDone].indexOf(left.state) -
              [stateBlocked, stateFailed, stateRunning, stateReview, stateQueued, stateDone].indexOf(right.state),
          )[0];
        if (task) row.dataset.task = task.id;
        row.dataset.clip = task?.state || clipIdle;
        if (state.demo && task) {
          const sample = {
            "running:Plan authentication flow": "plan",
            "running:Build sign-in page": "signin",
            "review:Add session endpoints": "session",
            "queued:Test password reset": "password",
          };
          row.dataset.clip = sample[task.state + ":" + task.title] || task.state;
        }
        const nameLabel = document.createElement(tagB),
          caption = document.createElement(tagSpan);
        nameLabel.textContent = entry.name;
        nameLabel.style.color = colors[entry.avatar];
        caption.textContent = task
          ? {
              running: "Working on",
              review: "Ready for review",
              done: doneFinished,
              queued: "Up next",
              blocked: "Waiting on",
              failed: "Blocked on",
            }[task.state] +
            " · " +
            task.title
          : "Available for a task";
        row.title = nameLabel.textContent + " · " + caption.textContent;
        row.append(nameLabel, caption);
        if (entry.id === entries[turn % entries.length].id) row.className = classNameSpeaking;
        area.append(row);
      }
    } else if (mode === modeCoffee || mode === modeTalk) {
      area.hidden = false;
      area.className = classNameSmalltalk;
      area.dataset.clip = mode + (turn % statusCardTurnCycle);
      const entry = entries[turn % entries.length],
        nameLabel = document.createElement(tagB);
      area.classList.toggle(classNameFromRight, entry.desk % statusCardDeskCycle === 0);
      nameLabel.textContent = entry.name;
      nameLabel.style.color = colors[entry.avatar];
      area.append(nameLabel, document.createTextNode(Lines[area.dataset.clip].text));
    }
  }

  function seats() {
    return Array.from({ length: seatsLength }, (_, seat) => (people.length ? Roster.at(floor * seatsFloorFactor + seat + 1) : undefined));
  }
  const standing = [
    [380, 173, 490],
    [1220, 173, 490],
    [153, 175, 508],
    [1447, 175, 508],
  ];
  const reduced = matchMedia("(prefers-reduced-motion: reduce)");
  let onScreen = true,
    paused =
      localStorage.getItem(storageKeyOpenetMotion) === getItemOff ||
      (!localStorage.getItem(storageKeyOpenetMotion) && reduced.matches);
  let cast = [],
    elapsed = 0,
    lastFrame = 0,
    meeting = false,
    focused = null,
    surface,
    matte,
    speed = 1;
  function stop() {
    clearTimeout(timer);
    timer = 0;
    lastFrame = 0;
  }
  function speak() {
    if (
      paused ||
      document.hidden ||
      !onScreen ||
      el(idOffice).hidden ||
      dialog.open ||
      el(idChat).classList.contains(classNameExpanded) ||
      mode === modeDesk ||
      !cast.length
    )
      return;
    if (spoken) {
      if (needsSpeech) {
        needsSpeech = false;
        Speech.say(argument1Generated, agent(spoken.agent)?.gender || argument2Woman, spoken.parts[spoken.index], true);
      }
      return;
    }
    const speaker = cast[turn % cast.length].a;
    const line = mode === modeStand ? document.querySelector("#progress .speaking") : el(idProgress);
    const key = line?.dataset.clip;
    if (!Lines[key]) return;
    const title = !!line.dataset.task && [keyRunning, keyReview, keyQueued, keyDone, keyFailed].includes(key);
    const words = title ? line.querySelector(argument1Span).textContent.replace(" · ", ", ") : Lines[key].text;
    Speech.say(key, speaker.gender, words, title);
  }
  function sync() {
    stop();
    const run =
      !paused &&
      !document.hidden &&
      !el(idOffice).hidden &&
      onScreen &&
      cast.length > 0 &&
      !dialog.open &&
      !el(idChat).classList.contains(classNameExpanded);
    const motionButton = el(idMotion);
    motionButton.title = motionButton.ariaLabel = paused ? "Play motion" : "Pause motion";
    motionButton.innerHTML = icon(paused ? namePlay : namePause);
    el(idRoom).classList.toggle(classNameStill, !run);
    if (!run) Speech.stop();
    if (run) {
      lastFrame = performance.now();
      timer = setTimeout(frame, syncSetTimeoutDelay);
    }
  }
  function frame() {
    timer = 0;
    if (document.hidden || !onScreen || dialog.open || el(idOffice).hidden || paused) return;
    const now = performance.now();
    elapsed += Math.min(frameMinArgument1, (now - lastFrame) / frameDivisor) * speed;
    lastFrame = now;
    if (
      !spoken &&
      ((state.demo && !state.dialogueModel) || (mode === modeStand && !state.conversation)) &&
      !ending &&
      mode !== modeDesk &&
      elapsed - beganTurn >= (mode === modeStand ? frameLimitWhenMode : frameLimitOtherwise) &&
      !Speech.busy
    ) {
      turn++;
      beganTurn = elapsed;
      statusCard();
      speak();
    }
    paint(false);
    timer = setTimeout(frame, mode === modeDesk && !cast.some((member) => member.rig.working) ? frameSetTimeoutDelayWhenSo : frameSetTimeoutDelayOtherwise);
  }
  function paint(first) {
    if (mirrorAgent && !first) {
      typeFrame(elapsed);
      shoulder.forEach((screen) => screen.paint(elapsed, Actors.active(mirrorAgent)));
      return;
    }
    const speaker =
      mode === modeDesk ||
      ((!state.demo || state.dialogueModel) && !spoken && (mode !== modeStand || state.conversation))
        ? -1
        : spoken
          ? cast.findIndex((member) => member.a.id === spoken.agent)
          : turn % cast.length;
    const beat = (elapsed - beganTurn) % (mode === modeStand ? paintCycleWhenMode : paintCycleOtherwise);
    for (const [position, member] of cast.entries()) {
      const { rig, x: left, y: top, h: tagHeight, i: seat, button } = member;
      const scale = tagHeight / paintTagHeightDivisor;
      const speaking = speaker === position;
      button.classList.toggle(classNameSpeaking, speaking);
      button.classList.toggle(classNameTyping, mode === modeDesk && Actors.keys(rig, elapsed) > paintKeysLimit);
      if (!first && mode === modeDesk && !rig.working && member.prev === Math.floor(elapsed * paintElapsedFactor)) continue;
      member.prev = Math.floor(elapsed * paintElapsedFactor);
      const x0 = Math.floor(left - paintScaleFactor * scale),
        y0 = Math.floor(top - paintScaleFactorValue * scale);
      const width = Math.ceil(paintScaleFactor2 * scale),
        height = Math.ceil(paintScaleFactor3 * scale);
      if (!first) graphics.drawImage(surface, x0, y0, width, height, x0, y0, width, height);
      function actor(hands) {
        graphics.save();
        if (!first) {
          graphics.beginPath();
          graphics.rect(x0, y0, width, height);
          graphics.clip();
        }
        graphics.translate(left, top);
        graphics.scale((seat % actorSeatCycle ? -1 : 1) * scale, scale);
        graphics.translate(-actorTranslateX, 0);
        Actors.paint(graphics, rig, elapsed, speaking, beat, hands);
        graphics.restore();
      }
      actor(false);
      if (!meeting) {
        const patchHeight = first ? Math.ceil(tagHeight + paintTagHeightOffset) : height;
        graphics.drawImage(matte, x0, y0, width, patchHeight, x0, y0, width, patchHeight);
        if (mode === modeDesk) actor(true);
      }
    }
  }
  async function build(pose, entries) {
    entries = entries.map(Branding.dressed);
    const use = new Set();
    for (const entry of entries) {
      use.add(entry.avatar >> buildAvatarShift);
      if (entry.outfit === outfitHoodie || entry.outfit === outfitBranded)
        use.add(entry.gender === genderMan || entry.avatar === buildAvatar ? 1 : 0);
    }
    const logo = el(idWallLogo);
    const atlases = [];
    if (pose === poseCoffee) atlases.shirts = await Promise.all([picture(nameCast1), picture(nameCast2)]);
    await Promise.all([...use].map(async (sheetIndex) => (atlases[sheetIndex] = await picture(pose + (sheetIndex + 1)))));
    await logo.decode().catch(() => {});
    return entries.map((entry) => Actors.make(entry, pose, atlases, logo));
  }
  async function preview(agent, canvas) {
    const key = (canvas.counter = (canvas.counter || 0) + 1);
    const [rig] = await build(poseStand, [agent]);
    if (key !== canvas.counter || !canvas.isConnected) return;
    const ctx = canvas.getContext(contextKind2d);
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.save();
    ctx.scale(canvas.width / previewWidthDivisor, canvas.width / previewWidthDivisor);
    Actors.paint(ctx, rig, 0, false, 0);
    ctx.restore();
  }
  async function draw() {
    stop();
    const ticket = ++sequence;
    const group = seats(),
      entries = group.filter(Boolean);
    const stand = mode === modeStand || mode === modeTalk;
    const pose = stand ? poseStand : mode === modeCoffee ? poseCoffee : poseCast;
    const [base, mask, rigs] = await Promise.all([
      picture(stand ? nameHuddle : nameStudio),
      stand ? null : picture(nameMask),
      build(pose, entries),
    ]);
    if (ticket !== sequence) return;
    meeting = stand;
    const bg = Interior.room(base, stand ? argument2Huddle : argument2Studio);
    surface = bg;
    matte = stand ? null : foreground(bg, mask);
    cast = [];
    el(idTags).replaceChildren();
    el(idWall).classList.toggle(classNameMeeting, stand);
    el(idRoom).dataset.mode = mode;
    graphics.drawImage(bg, 0, 0, drawDrawImageThird, drawDrawImageFourth);
    group.forEach((agent, index) => {
      if (stand && !agent) return;
      const [left, top, height] = (stand ? standing : poses)[index];
      const button = tag(agent, left, top - (stand ? 0 : drawTopOffsetOtherwise), height * (stand ? 1 : drawHeightFactorOtherwise), index);
      if (!agent) return;
      if (stand) shade(left, top + height - drawOffset, height * drawHeightFactor, height * drawHeightFactorValue);
      else shade(left, top + height - drawOffsetValue, height * drawHeightFactor2, height * drawHeightFactor3);

      cast.push({ a: agent, x: left, y: top, h: height, i: index, button, rig: rigs[cast.length] });
    });
    statusCard();
    paint(true);
    sync();
    follow();
    if (!elapsed || needsSpeech) speak();
  }
  let typeFrame;
  function keyboard(graphics, sheet, agent, bg, cell) {
    const atlas = document.createElement(tagCanvas);
    atlas.width = keyboardWidth;
    atlas.height = keyboardHeight;
    const ctx = atlas.getContext(contextKind2d);
    ctx.drawImage(sheet, 0, 0);
    const tint = ctx.getImageData(0, 0, keyboardGetImageDataWidth, keyboardGetImageDataHeight),
      pixels = tint.data;
    const base = ["#e3ad91", "#b77b5b", "#71402c", "#f3c3a6", "#e5ae8e", "#ac684b", "#78442f", "#b77e58"][
      agent.avatar
    ]
      .slice(1)
      .match(/../g)
      .map((hex) => parseInt(hex, keyboardParseIntRadix));
    for (let offset = 0; offset < pixels.length; offset += keyboardOffsetStep)
      if (pixels[offset + keyboardOffsetOffset]) {
        const luminance = (pixels[offset] * keyboardPixelsFactor + pixels[offset + 1] * keyboardPixelsFactorValue + pixels[offset + keyboardOffsetOffsetValue] * keyboardPixelsFactor2) / keyboardDivisor;
        for (let channel = 0; channel < keyboardChannelLimit; channel++) pixels[offset + channel] = Math.min(keyboardMinArgument1, base[channel] * luminance + Math.max(0, luminance - 1) * keyboardMaxFactor);
      }
    ctx.putImageData(tint, 0, 0);
    const pattern = [0, 1, 0, 3, 2, 0, 4, 0, 2, 0, 1, 0, 5, 3, 0, 1, 4, 0, 2, 0, 0, 0];
    let last = -1;
    return (now) => {
      const time = now + agent.id * keyboardIdFactor;
      const tick = Math.floor(time * keyboardTimeFactor);
      if (tick === last) return;
      last = tick;
      const typing = Actors.active(agent) && tick % keyboardTickCycle < keyboardLimit;
      graphics.drawImage(bg, 0, keyboardDrawImageSecond, keyboardDrawImageThird, keyboardDrawImageFourth, 0, keyboardDrawImageSixth, keyboardDrawImageSeventh, keyboardDrawImageEighth);
      graphics.save();
      graphics.translate(keyboardTranslateX, keyboardTranslateY);
      graphics.rotate(keyboardRotateAngle);
      for (let side = 0; side < keyboardSideLimit; side++) {
        const pose = typing ? pattern[(tick + side * keyboardSideFactor) % pattern.length] : 0;
        graphics.shadowColor = "#12101bbd";
        graphics.shadowBlur = keyboardShadowBlur;
        graphics.shadowOffsetY = keyboardShadowOffsetY;
        const left = side ? keyboardLeftWhenSide : 0,
          width = side ? keyboardWidthWhenSide : keyboardWidthOtherwise;
        graphics.drawImage(
          atlas,
          (pose % keyboardPoseCycle) * keyboardFactor + left,
          Math.floor(pose / keyboardPoseDivisor) * keyboardFloorFactor,
          width,
          keyboardDrawImageFourthValue,
          left * keyboardLeftFactor + (typing ? Math.sin(time * keyboardTimeFactorValue + side) * keyboardSinFactor : 0),
          pose === 0 ? 0 : keyboardDrawImageSixthOtherwise,
          width * keyboardWidthFactor,
          keyboardDrawImageEighthValue,
        );
      }
      graphics.restore();
      graphics.drawImage(cell, -keyboardOffset + Math.sin(time * keyboardTimeFactor2) * keyboardSinFactorValue, keyboardOffsetValue + Math.sin(time * keyboardTimeFactor3) * keyboardSinFactor2, keyboardDrawImageThirdValue, keyboardDrawImageFourth2);
    };
  }
  let shoulder = [],
    patchTimer,
    cameraSeq = 0,
    cameraKey = "",
    mirrorAgent = null;
  function exitCamera() {
    clearTimeout(patchTimer);
    cameraKey = "";
    typeFrame = null;
    cameraSeq++;
    shoulder = [];
    mirrorAgent = null;
    el(idShoulder).hidden = true;
    el(idShoulder).replaceChildren();
    el(idRoom).classList.remove(classNameBehind);
    el(idTags).inert = false;
  }
  async function shoulderView(agent) {
    const assignment = Monitors.task(agent),
      signature = JSON.stringify([agent, assignment, state.brandID, state.workflow.reviewer]);
    if (signature === cameraKey) {
      shoulder.forEach((screen) => screen.layout());
      return;
    }
    clearTimeout(patchTimer);
    cameraKey = signature;
    const first = !shoulder.length;
    const ticket = ++cameraSeq;
    let area = el(idShoulder);
    const [base, backs, hands, info] = await Promise.all([
      picture(nameFocus),
      picture(nameBacks),
      picture(nameTyping),
      Monitors.details(assignment).catch(() => null),
      el(idWallLogo)
        .decode()
        .catch(() => {}),
      new Promise((resolve) => setTimeout(resolve, first && !paused ? shoulderViewSetTimeoutDelayWhenSo : 0)),
    ]);
    if (ticket !== cameraSeq || focused !== agent.id) return;
    agent = Branding.dressed(agent);
    const bg = Interior.room(base, argument2Focus);
    area.replaceChildren();
    delete area.dataset.clip;
    const canvas = document.createElement(tagCanvas);
    canvas.width = shoulderViewWidth;
    canvas.height = shoulderViewHeight;
    const graphics = canvas.getContext(contextKind2d, { alpha: false });
    graphics.drawImage(bg, 0, 0);
    const cell = document.createElement(tagCanvas);
    cell.width = shoulderViewWidthValue;
    cell.height = shoulderViewHeightValue;
    const cellGraphics = cell.getContext(contextKind2d);
    cellGraphics.drawImage(backs, (agent.avatar % shoulderViewAvatarCycle) * shoulderViewFactor, Math.floor(agent.avatar / shoulderViewAvatarDivisor) * shoulderViewFloorFactor, shoulderViewDrawImageThird, shoulderViewDrawImageFourth, 0, 0, shoulderViewDrawImageSeventh, shoulderViewDrawImageEighth);
    if (agent.outfit === outfitBranded || agent.outfit === outfitHoodie) {
      cellGraphics.globalCompositeOperation = globalCompositeOperationSourceAtop;
      const dye = cellGraphics.createLinearGradient(0, shoulderViewCreateLinearGradientStartY, 0, shoulderViewCreateLinearGradientEndY);
      dye.addColorStop(0, colorTransparent);
      dye.addColorStop(1, agent.fabric || Branding.color);
      cellGraphics.globalAlpha = shoulderViewGlobalAlpha;
      cellGraphics.fillStyle = dye;
      cellGraphics.fillRect(0, shoulderViewFillRectTop, shoulderViewFillRectWidth, shoulderViewFillRectHeight);
      cellGraphics.globalAlpha = 1;
      if (agent.outfit === outfitBranded) {
        const logo = el(idWallLogo);
        const scale = shoulderViewMaxNumerator / Math.max(logo.naturalWidth, logo.naturalHeight);
        const width = scale * logo.naturalWidth,
          height = scale * logo.naturalHeight;
        cellGraphics.drawImage(logo, shoulderViewOffset - width / shoulderViewWidthDivisor, shoulderViewOffsetValue - height / shoulderViewHeightDivisor, width, height);
      }
    }
    typeFrame = keyboard(graphics, hands, agent, bg, cell);
    typeFrame(elapsed);
    area.append(canvas);
    area.hidden = false;
    el(idRoom).classList.add(classNameBehind);
    el(idTags).inert = true;
    mirrorAgent = agent;
    shoulder = [0, 1, shoulderViewValue].map((screenIndex) => Monitors.create(agent, screenIndex, info));
    shoulder.forEach((screen) => screen.paint(elapsed, Actors.active(agent)));
    if (info?.live || info?.liveError) {
      let patch = info.diff;
      async function refreshPatch() {
        if (ticket !== cameraSeq) return;
        if (!document.hidden && onScreen && !el(idOffice).hidden && !dialog.open) {
          const result = await api(idLive + assignment.id).catch(() => null);
          if (ticket !== cameraSeq) return;
          if (result && result.diff !== patch) {
            patch = result.diff;
            shoulder[0].setPatch(patch);
            shoulder[0].paint(elapsed, Actors.active(agent));
          }
        }
        patchTimer = setTimeout(refreshPatch, refreshPatchSetTimeoutDelay);
      }
      patchTimer = setTimeout(refreshPatch, shoulderViewSetTimeoutDelay);
    }
    if (first) {
      dx = dy = 0;
      zoom = 1;
    }
    position();
  }
  function focus(id) {
    const member = Roster.lookup(id);
    if (!member) return;
    exitCamera();
    focused = member.id;
    floor = Math.floor((member.desk - 1) / focusDivisor);
    clearTimeout(returnTimer);
    clearTimeout(pauseTimer);
    autoScene = false;
    if (mode !== modeDesk) {
      Speech.stop();
      mode = modeDesk;
      turn = beganTurn = elapsed = 0;
      lastPeople = "";
      controls();
    }
    zoom = 1;
    refresh(people, floor);
    follow();
  }
  function follow() {
    const bar = el(idFocusBar),
      member = Roster.lookup(focused);
    bar.hidden = !member;
    if (!member) return;
    const seat = (member.desk - 1) % followCycle,
      [left, top, height] = poses[seat],
      room = el(idRoom);
    const assignment = Monitors.task(member);
    bar.innerHTML =
      action(keyOverview, icon(nameClose), "plain icon") +
      "<div><b>" +
      esc(member.name) +
      " · Desk " +
      member.desk +
      '</b><small class="ellipsis">' +
      esc(member.latest || assignment?.title || member.role) +
      "</small></div>" +
      badge(member) +
      '<button data-do="monitor" data-id="' +
      member.id +
      '" data-panel="1">' +
      icon(nameTerminal) +
      "<span>Terminal</span></button>" +
      (Projects.targets().length ? action(keyHandoff, txtHandoff, "", member.id) : "") +
      action(keyProfile, txtProfile, "", member.id) +
      (assignment?.state === stateReview ? action(keyReview, txtReview, "", assignment.id) : "");
    bar.firstChild.ariaLabel = "Back to office";
    shoulderView(member);
    if (zoom === 1 && !mirrorAgent) {
      zoom = seat < followSeatLimit ? followZoomWhenSeat : followZoomOtherwise;
      dx = (followOffset - (left + (seat % followSeatCycle ? -1 : 1) * height * followFactor) / followDivisor) * room.clientWidth * zoom;
      dy = (followOffset - (top + height * followHeightFactor) / followDivisorValue) * room.clientHeight * zoom;
      position();
    }
  }
  function overview() {
    exitCamera();
    focused = null;
    el(idFocusBar).hidden = true;
    zoom = 1;
    position();
    idle();
  }
  function controls() {
    document
      .querySelectorAll("[data-scene]")
      .forEach((button) => button.setAttribute(attributeAriaPressed, String(button.dataset.scene === mode)));
  }
  function playLine(message) {
    const speaker = agent(message.agent);
    if (!speaker) return;
    floor = Roster.level(speaker.desk);
    el(idLevel).textContent = "Floor " + (floor + 1);
    switchTo(message.scene, false, message);
  }
  function finishLine() {
    if (spoken && !state.conversation) switchTo(nextDesk);
  }
  function switchTo(next, automatic = false, line = null) {
    spoken = line;
    needsSpeech = !!line;
    if (automatic && (!state.demo || state.dialogueModel)) Team.automatic(next, seats().filter(Boolean));
    if (!people.length && next !== nextDesk) return;
    clearTimeout(returnTimer);
    stop();
    Speech.stop();
    elapsed = beganTurn = turn = 0;
    ending = false;
    autoScene = automatic;
    mode = next;
    overview();
    controls();
    draw();
    idle();
    if (automatic) {
      function returnWhenQuiet() {
        ending = true;
        if (Speech.busy || state?.conversation) returnTimer = setTimeout(returnWhenQuiet, returnWhenQuietSetTimeoutDelay);
        else switchTo(nextDesk);
      }
      returnTimer = setTimeout(returnWhenQuiet, switchToSetTimeoutDelay);
    }
  }
  function idle() {
    clearTimeout(pauseTimer);
    if (
      mode !== modeDesk ||
      focused ||
      paused ||
      document.hidden ||
      localStorage.getItem(storageKeyOpenetBreaks) === getItemOff ||
      people.length < idleLengthLimit
    )
      return;
    if (people.some((person) => person.thinking || person.status === statusWorking || person.status === statusPlanning)) return;
    pauseTimer = setTimeout(() => {
      if (document.hidden || el(idOffice).hidden || el(idDetail).open || zoom !== 1 || el(idBody).value) {
        idle();
        return;
      }
      switchTo(socialStep++ % idleCycle === 0 ? nextCoffee : nextTalk, true);
    }, idleSetTimeoutDelay);
  }
  function refresh(arr, page = floor) {
    people = arr;
    const levels = Roster.floors;
    if (focused && !Roster.lookup(focused)) overview();
    floor = focused ? Roster.level(Roster.lookup(focused).desk) : page;
    if (!levels.includes(floor)) floor = levels[0] ?? 0;
    el(idFloorPicker).hidden = levels.length <= 1 && floor === 0;
    el(idFloorPrev).disabled = el(idFloorNext).disabled = levels.length < refreshLengthLimit;
    el(idLevel).textContent = "Floor " + (floor + 1);
    el(idSceneControls).hidden = !arr.length;
    const visible = JSON.stringify([seats(), floor, state.brandID]);
    const signal = state.tasks.map((task) => task.id + task.state).join(",");

    const change = lastTask !== null && signal !== lastTask;
    const first = !lastPeople;
    const auto = localStorage.getItem(storageKeyOpenetStage) !== getItemOff;
    if (!people.length) switchTo(nextDesk);
    else if (
      auto &&
      !spoken &&
      !focused &&
      !paused &&
      !el(idOffice).hidden &&
      !first &&
      change &&
      state.tasks.length &&
      (mode === modeDesk || autoScene) &&
      !document.hidden
    ) {
      switchTo(nextStand, true);
    } else if (lastPeople !== visible + signal || mode === modeStand) draw();
    lastPeople = visible + signal;
    lastTask = signal;
    idle();
  }
  function reset() {
    people = [];
    lastPeople = "";
    lastTask = null;
    floor = 0;
    switchTo(nextDesk);
  }
  function position() {
    let frame = el(idRoom),
      marginX = (frame.clientWidth * (zoom - 1)) / positionDivisor,
      marginY = (frame.clientHeight * (zoom - 1)) / positionDivisor;
    dx = Math.max(-marginX, Math.min(marginX, dx));
    dy = Math.max(-marginY, Math.min(marginY, dy));
    (mirrorAgent ? el(idShoulder) : canvas.parentElement).style.transform =
      "translate(" + dx + "px," + dy + "px) scale(" + zoom + ")";
    frame.classList.toggle(classNameZoomed, zoom > 1);
    el(idZoom).textContent = Math.round(zoom * positionZoomFactor) + "%";
  }
  function init() {
    canvas = el(idScene);
    graphics = canvas.getContext(contextKind2d, { alpha: false });
    graphics.imageSmoothingQuality = imageSmoothingQualityLow;
    el(idMotion).onclick = () => {
      paused = !paused;
      localStorage.setItem(storageKeyOpenetMotion, paused ? storedOff : storedOn);
      sync();
      idle();
    };
    reduced.addEventListener(eventChange, () => {
      if (!localStorage.getItem(storageKeyOpenetMotion)) {
        paused = reduced.matches;
        sync();
      }
    });
    el(idSpeed).onclick = (event) => {
      speed = speed === onclickSpeed ? 1 : speed * onclickSpeedFactor;
      event.currentTarget.textContent = speed + "×";
    };
    document.addEventListener(eventVisibilitychange, sync);
    new IntersectionObserver(([entry]) => {
      onScreen = entry.isIntersecting;
      sync();
    }).observe(el(idRoom));
    const visibility = new MutationObserver(sync);
    for (const el of [dialog, document.getElementById(argument1Chat), document.getElementById(argument1Office)])
      visibility.observe(el, { attributes: true, attributeFilter: [attributeFilterOpen, attributeFilterHidden, attributeFilterClass] });
    document.addEventListener(eventKeydown, (event) => {
      if (dialog.open || event.target.closest("input,textarea,select")) return;
      if (event.key === keyEscape && (focused || zoom > 1)) overview();
      else if (!el(idOffice).hidden && !event.altKey && !event.ctrlKey && !event.metaKey) {
        if (/^[1-9]$/.test(event.key) && people[+event.key - 1]) focus(people[+event.key - 1].id);
        if (event.key === "+" || event.key === "=") el(idMore).click();
        if (event.key === "-") el(idLess).click();
      }
    });
    document.addEventListener(eventVisibilitychange, idle);
    const root = el(idRoom);
    root.onpointerdown = (event) => {
      if (zoom > 1 && !event.target.closest(".hud"))
        drag = [event.clientX - dx, event.clientY - dy, event.clientX, event.clientY];
    };
    root.onpointermove = (event) => {
      if (drag && event.buttons && Math.abs(event.clientX - drag[onpointermoveDragIndex]) + Math.abs(event.clientY - drag[onpointermoveDragIndexValue]) > onpointermoveLimit) {
        root.classList.add(classNameDragging);
        root.setPointerCapture(event.pointerId);
        dx = event.clientX - drag[0];
        dy = event.clientY - drag[1];
        position();
      }
    };
    root.onpointerup = root.onpointercancel = () => {
      drag = null;
      root.classList.remove(classNameDragging);
    };
    root.addEventListener(
      eventWheel,
      (event) => {
        if (event.ctrlKey || event.target.closest(".hud")) return;
        if (zoom === 1 && !mirrorAgent && !event.shiftKey && event.deltaY > 0) return;
        event.preventDefault();
        const rect = root.getBoundingClientRect(),
          old = zoom;
        zoom = Math.max(1, Math.min(initMinArgument1, zoom + (event.deltaY < 0 ? initZoomOffsetWhenDeltaY : -initZoomOffsetOtherwise)));
        dx = (dx * zoom) / old + (event.clientX - rect.left - rect.width / initWidthDivisor) * (1 - zoom / old);
        dy = (dy * zoom) / old + (event.clientY - rect.top - rect.height / initHeightDivisor) * (1 - zoom / old);
        if (zoom === 1 && !mirrorAgent) overview();
        else position();
      },
      { passive: false },
    );
    el(idMore).onclick = () => {
      zoom = Math.min(onclickMinArgument1, zoom + onclickZoomOffset);
      position();
    };
    el(idLess).onclick = () => {
      zoom = Math.max(1, zoom - onclickZoomOffset);
      if (zoom === 1 && !mirrorAgent) overview();
      position();
    };
    el(idZoom).onclick = () => {
      if (mirrorAgent && zoom > 1) {
        zoom = 1;
        position();
      } else overview();
    };
    function goTo(level) {
      if (!Roster.floors.includes(level)) return toast("That floor has no agents.");
      if (dialog.open) closeDialog();
      floor = level;
      switchTo(nextDesk);
      refresh(people, level);
      Roster.reveal(seats().find(Boolean).id);
    }
    function step(direction) {
      const levels = Roster.floors;
      goTo(levels[(levels.indexOf(floor) + direction + levels.length) % levels.length]);
    }
    el(idFloorPrev).onclick = () => step(-1);
    el(idFloorNext).onclick = () => step(1);
    el(idFloor).onclick = () => {
      const levels = Roster.floors;
      form(
        "Office floors",
        nameFloorForm,
        '<label>Jump to floor<input type="number" min="1" name="level" value="' +
          (floor + 1) +
          '" required autofocus></label>' +
          '<div id="floor-list"></div><small class="muted">' +
          levels.length +
          " occupied " +
          (levels.length === 1 ? lengthFloor : textFloors) +
          " · " +
          people.length +
          " agents</small>",
        "Go to floor",
      );
      const formEl = el(idFloorForm);
      const input = formEl.elements.level;
      function nearby() {
        const chosen = Number(input.value) - 1;
        let index = levels.findIndex((level) => level >= chosen);
        if (index < 0) index = levels.length;
        const start = Math.max(0, Math.min(index - nearbyIndexOffset, levels.length - nearbyLengthOffset));
        el(idFloorList).replaceChildren(
          ...levels.slice(start, start + nearbyStartOffset).map((level) => {
            const row = document.createElement(tagButton);
            row.type = typeButton;
            const occupants = Array.from({ length: nearbyLength }, (_, seat) => Roster.at(level * nearbyLevelFactor + seat + 1)?.name).filter(
              Boolean,
            );
            row.innerHTML =
              "<b>Floor " +
              (level + 1) +
              '</b><span class="ellipsis">' +
              esc(occupants.join(", ")) +
              "</span>" +
              icon(nameRight);
            row.setAttribute(attributeAriaCurrent, String(level === floor));
            row.onclick = () => goTo(level);
            return row;
          }),
        );
      }
      input.oninput = nearby;
      input.select();
      nearby();
      formEl.onsubmit = (event) => {
        event.preventDefault();
        event.stopPropagation();
        goTo(Number(input.value) - 1);
      };
    };
    document.querySelectorAll("[data-scene]").forEach(
      (button) =>
        (button.onclick = () => {
          const scene = button.dataset.scene;
          switchTo(scene);
          if (state.demo && state.dialogueModel && scene !== sceneDesk && !state.paused && !state.conversation) {
            const ids = seats()
              .filter(Boolean)
              .slice(0, scene === sceneStand ? onclickSliceEndWhenScene : onclickSliceEndOtherwise)
              .map((seat) => seat.id);
            if (ids.length >= onclickLengthLimit)
              mutate({ action: actionConversation, scene, assignments: ids, turns: ids.length }, false);
          }
        }),
    );
    new ResizeObserver(() => {
      if (focused) {
        zoom = 1;
        follow();
        position();
      } else position();
      shoulder.forEach((monitor) => monitor.layout());
    }).observe(root);
  }
  return {
    playLine,
    finishLine,
    init,
    refresh,
    reset,
    portrait,
    colors,
    switchTo,
    idle,
    focus,
    overview,
    preview,
    picture,
  };
})();
