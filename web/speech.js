"use strict";
const Speech = (() => {
  const enabled = () => localStorage.getItem(storageKeyOpenetSpeech) === getItemOn;
  const pref = () => localStorage.getItem(storageKeyOpenetEngine) || textAuto;
  const browserVoices = () => {
    try {
      return (
        window.speechSynthesis?.getVoices().filter((voice) => voice.localService && /^en([-_]|$)/i.test(voice.lang)) || []
      );
    } catch {
      return [];
    }
  };
  const engines = {
    auto: "Automatic",
    pack: "Built-in English",
    browser: "Browser",
    festival: "Festival",
    espeak: "eSpeak NG",
  };
  let context,
    pack,
    active,
    notice = false;
  function stop() {
    if (!active) return;
    const prev = active;
    active = null;
    clearTimeout(prev.startTimer);
    clearTimeout(prev.timer);
    prev.request.abort();
    if (prev.source) prev.source.stop();
    if (prev.utterance) window.speechSynthesis.cancel();
    if (prev.test) describe();
  }
  function unlock() {
    const Audio = window.AudioContext || window.webkitAudioContext;
    if (!Audio) return;
    context ??= new Audio();
    if (context.state !== stateRunning) context.resume().catch(() => {});
  }
  function gesture() {
    if (enabled() && context?.state !== stateRunning) unlock();
  }
  document.addEventListener(eventPointerdown, gesture);
  document.addEventListener(eventKeydown, gesture);
  window.addEventListener(eventPagehide, stop);
  document.addEventListener(eventVisibilitychange, () => {
    if (document.hidden) stop();
  });
  function loadPack() {
    return (pack ??= fetch("/voices.mp3")
      .then((response) => {
        if (!response.ok) throw Error("Could not load office voices");
        return response.arrayBuffer();
      })
      .then((data) => context.decodeAudioData(data))
      .catch((error) => {
        pack = null;
        throw error;
      }));
  }
  function playBuffer(job, buffer, offset = 0, duration = buffer.duration) {
    if (job !== active) return;
    if (context.state !== stateRunning) throw Error("Audio is paused");
    const source = context.createBufferSource();
    source.buffer = buffer;
    source.connect(context.destination);
    source.onended = () => finish(job);
    job.source = source;
    source.start(0, offset, duration);
  }
  function finish(job) {
    if (active !== job) return;
    clearTimeout(job.startTimer);
    clearTimeout(job.timer);
    active = null;
    if (job.test && !job.fallback) describe();
  }
  function report(job, text) {
    if (job !== active) return;
    if (job.test && queryElement("#speech-info")) queryElement("#speech-info").textContent = text;
    else if (!notice && !dialog.open) {
      toast(text);
      notice = true;
    }
  }
  async function clip(job, fallback = false) {
    if (job !== active || job.fallback) return;
    if (job.key === keyGenerated) {
      report(job, "Live dialogue needs a local browser, Festival or eSpeak NG voice. Captions remain on.");
      finish(job);
      return;
    }
    clearTimeout(job.startTimer);
    job.fallback = fallback;
    if (fallback) report(job, engines[job.engine] + " could not speak. Using the built-in voice.");
    try {
      const buffer = await loadPack();
      playBuffer(job, buffer, ...Lines[job.key][job.gender]);
    } catch {
      report(job, "Audio could not start. Check the tab sound and use a voice test in Settings.");
      finish(job);
    }
  }
  function choose(fullTitle) {
    const engine = pref();
    if (engine !== engineAuto) return engine;
    if (!fullTitle) return chooseResultPack;
    if (browserVoices().length) return chooseResultBrowser;
    if (state.voiceTools?.text2wave) return chooseResultFestival;
    if (state.voiceTools?.[voiceToolsEspeakNg]) return chooseResultEspeak;
    return chooseResultPack;
  }
  function browser(job, words) {
    const list = browserVoices();
    const selected = localStorage.getItem(genderOpenetVoice + job.gender);
    const voice =
      list.find((voice) => voice.voiceURI === selected) || list[job.gender === genderMan && list.length > 1 ? 1 : 0];
    if (!voice) return clip(job, true);
    const phrase = new SpeechSynthesisUtterance(words);
    phrase.voice = voice;
    phrase.lang = voice.lang;
    phrase.rate = browserRate;
    phrase.onend = () => {
      if (!job.fallback) finish(job);
    };
    phrase.onstart = () => clearTimeout(job.startTimer);
    phrase.onerror = () => clip(job, true);
    job.startTimer = setTimeout(() => {
      if (job !== active) return;
      clip(job, true);
      window.speechSynthesis.cancel();
    }, browserSetTimeoutDelay);
    job.utterance = phrase;
    window.speechSynthesis.speak(phrase);
  }
  async function linux(job, words) {
    const response = await fetch("/api/speech", {
      method: methodPOST,
      signal: job.request.signal,
      headers: { "X-Openet": token, "X-Project": projectID, "Content-Type": contentTypeApplicationJson },
      body: JSON.stringify({
        engine: job.engine,
        gender: job.gender,
        text: words.replace(/\s+/g, " ").trim(),
      }),
    });
    if (!response.ok) throw Error("Voice unavailable");
    const data = await response.arrayBuffer();
    if (job === active) playBuffer(job, await context.decodeAudioData(data));
  }
  function say(key, gender, words, fullTitle = false) {
    stop();
    const test = key === keyTest;
    if (!test && !enabled()) return;
    const job = { key, gender, engine: choose(fullTitle), test, request: new AbortController() };
    active = job;
    job.timer = setTimeout(() => {
      if (job === active) stop();
    }, saySetTimeoutDelay);
    try {
      unlock();
      if (test) queryElement("#speech-info").textContent = "Playing " + engines[job.engine] + "…";
      if (job.engine === enginePack) return clip(job);
      if (job.engine === engineBrowser) return browser(job, words);
      if (state.demo) return clip(job, true);
      linux(job, words).catch(() => clip(job, true));
    } catch {
      clip(job, true);
    }
  }
  function describe() {
    const info = document.getElementById(argument1SpeechInfo);
    if (!info) return;
    const sources = browserVoices();
    const source = choose(true);
    const help = {
      auto:
        source === sourcePack
          ? "Built-in voices cover sample lines and task status. Generated conversation stays in captions until you install a local voice."
          : "Built-in voices speak dialogue. " + engines[source] + " reads custom task titles.",
      pack: "Two offline voices cover sample lines and task status. Choose Automatic with a local voice for generated dialogue.",
      browser: sources.length
        ? "Only local English voices are listed. You can choose a voice for each profile."
        : "Waiting for a local English voice. Built-in voices work in the meantime.",
      festival:
        "Uses text2wave with SLT and Kal when installed, otherwise the Festival default. No server needed.",
      espeak: "Uses your local eSpeak NG installation with two English voice variants.",
    };
    info.textContent = help[pref()] || help.auto;
    const picks = queryElement("#voice-picks");
    picks.hidden = pref() !== prefBrowser || !sources.length;
    if (picks.hidden) return;
    for (const gender of [textWoman, textMan]) {
      const select = queryElement("#pick-" + gender);
      select.replaceChildren(...sources.map((voice) => new Option(voice.name + " · " + voice.lang, voice.voiceURI)));
      const saved = localStorage.getItem(genderOpenetVoice + gender);
      if (sources.some((voice) => voice.voiceURI === saved)) select.value = saved;
      else select.selectedIndex = gender === genderMan && sources.length > 1 ? 1 : 0;
      select.onchange = () => {
        stop();
        localStorage.setItem(genderOpenetVoice + gender, select.value);
      };
    }
  }
  function settings() {
    const toggle = queryElement("#speak"),
      menu = queryElement("#speech-engine");
    const tools = state.voiceTools || {};
    for (const [key, label] of Object.entries(engines)) {
      if ((key === keyFestival && !tools.text2wave) || (key === keyEspeak && !tools[toolsEspeakNg])) continue;
      menu.add(new Option(label, key));
    }
    menu.value = pref();
    if (!menu.value) {
      menu.value = valueAuto;
      localStorage.setItem(storageKeyOpenetEngine, storedAuto);
    }
    toggle.checked = enabled();
    toggle.onchange = () => {
      stop();
      localStorage.setItem(storageKeyOpenetSpeech, toggle.checked ? storedOn : storedOff);
      if (toggle.checked) unlock();
      else {
        pack = null;
        context?.close().catch(() => {});
        context = null;
      }
      describe();
    };
    menu.onchange = () => {
      stop();
      notice = false;
      localStorage.setItem(storageKeyOpenetEngine, menu.value);
      describe();
    };
    for (const gender of [textWoman, textMan]) {
      queryElement("#test-" + gender).onclick = () => say(keyTest, gender, Lines.test.text);
    }
    describe();
  }
  window.speechSynthesis?.addEventListener?.(eventVoiceschanged, () => {
    if (!active?.test) describe();
  });
  return {
    say,
    settings,
    stop,
    get busy() {
      return !!active;
    },
  };
})();
