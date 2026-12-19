// Fixed clips cover example dialogue. Generated replies use local synthesis.
// A local English voice can also read a project's actual task title.
"use strict";
const Speech = (() => {
  const enabled = () => localStorage.getItem("bitcrew-speech") === "on";
  const pref = () => localStorage.getItem("bitcrew-engine") || "auto";
  const browserVoices = () => {
    try {
      return (
        window.speechSynthesis?.getVoices().filter((v) => v.localService && /^en([-_]|$)/i.test(v.lang)) || []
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
    if (context.state !== "running") context.resume().catch(() => {});
  }
  function gesture() {
    if (enabled() && context?.state !== "running") unlock();
  }
  // Browsers can require a fresh gesture when a saved office is reopened.
  document.addEventListener("pointerdown", gesture);
  document.addEventListener("keydown", gesture);
  window.addEventListener("pagehide", stop);
  document.addEventListener("visibilitychange", () => {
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
    if (context.state !== "running") throw Error("Audio is paused");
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
    if (job.test && $("#speech-info")) $("#speech-info").textContent = text;
    else if (!notice && !dialog.open) {
      toast(text);
      notice = true;
    }
  }
  async function clip(job, fallback = false) {
    if (job !== active || job.fallback) return;
    if (job.key === "generated") {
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
    if (engine !== "auto") return engine;
    if (!fullTitle) return "pack";
    if (browserVoices().length) return "browser";
    if (state.voiceTools?.text2wave) return "festival";
    if (state.voiceTools?.["espeak-ng"]) return "espeak";
    return "pack";
  }
  function browser(job, words) {
    const list = browserVoices();
    const selected = localStorage.getItem("bitcrew-voice-" + job.gender);
    const voice =
      list.find((v) => v.voiceURI === selected) || list[job.gender === "man" && list.length > 1 ? 1 : 0];
    if (!voice) return clip(job, true);
    const phrase = new SpeechSynthesisUtterance(words);
    phrase.voice = voice;
    phrase.lang = voice.lang;
    phrase.rate = 1.04;
    phrase.onend = () => {
      if (!job.fallback) finish(job);
    };
    phrase.onstart = () => clearTimeout(job.startTimer);
    phrase.onerror = () => clip(job, true);
    job.startTimer = setTimeout(() => {
      if (job !== active) return;
      clip(job, true);
      window.speechSynthesis.cancel();
    }, 2400);
    job.utterance = phrase;
    window.speechSynthesis.speak(phrase);
  }
  async function linux(job, words) {
    const response = await fetch("/api/speech", {
      method: "POST",
      signal: job.request.signal,
      headers: { "X-Bitcrew": token, "X-Project": projectID, "Content-Type": "application/json" },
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
    const test = key === "test";
    if (!test && !enabled()) return;
    const job = { key, gender, engine: choose(fullTitle), test, request: new AbortController() };
    active = job;
    job.timer = setTimeout(() => {
      if (job === active) stop();
    }, 14000);
    try {
      unlock();
      if (test) $("#speech-info").textContent = "Playing " + engines[job.engine] + "…";
      if (job.engine === "pack") return clip(job);
      if (job.engine === "browser") return browser(job, words);
      if (state.demo) return clip(job, true);
      linux(job, words).catch(() => clip(job, true));
    } catch {
      clip(job, true);
    }
  }
  function describe() {
    // voiceschanged can fire before the deferred app script has initialized.
    const info = document.getElementById("speech-info");
    if (!info) return;
    const sources = browserVoices();
    const source = choose(true);
    const help = {
      auto:
        source === "pack"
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
    const picks = $("#voice-picks");
    picks.hidden = pref() !== "browser" || !sources.length;
    if (picks.hidden) return;
    for (const gender of ["woman", "man"]) {
      const select = $("#pick-" + gender);
      select.replaceChildren(...sources.map((v) => new Option(v.name + " · " + v.lang, v.voiceURI)));
      const saved = localStorage.getItem("bitcrew-voice-" + gender);
      if (sources.some((v) => v.voiceURI === saved)) select.value = saved;
      else select.selectedIndex = gender === "man" && sources.length > 1 ? 1 : 0;
      select.onchange = () => {
        stop();
        localStorage.setItem("bitcrew-voice-" + gender, select.value);
      };
    }
  }
  function settings() {
    const toggle = $("#speak"),
      menu = $("#speech-engine");
    const tools = state.voiceTools || {};
    for (const [key, label] of Object.entries(engines)) {
      if ((key === "festival" && !tools.text2wave) || (key === "espeak" && !tools["espeak-ng"])) continue;
      menu.add(new Option(label, key));
    }
    menu.value = pref();
    if (!menu.value) {
      menu.value = "auto";
      localStorage.setItem("bitcrew-engine", "auto");
    }
    toggle.checked = enabled();
    toggle.onchange = () => {
      stop();
      localStorage.setItem("bitcrew-speech", toggle.checked ? "on" : "off");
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
      localStorage.setItem("bitcrew-engine", menu.value);
      describe();
    };
    for (const gender of ["woman", "man"]) {
      $("#test-" + gender).onclick = () => say("test", gender, Lines.test.text);
    }
    describe();
  }
  window.speechSynthesis?.addEventListener?.("voiceschanged", () => {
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
