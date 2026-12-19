// Office branding is shared across projects unless a project has its own override.
"use strict";
const Branding = (() => {
  const defaults = { name: "Bitcrew", color: "#9264f6", finish: "oak", uniform: false };
  const swatches = {
    Violet: defaults.color,
    Ocean: "#3285ff",
    Jade: "#00b591",
    Coral: "#fe645e",
    Amber: "#ffaf42",
    Rose: "#eb5dab",
  };
  let current = defaults,
    version;
  const rgb = (hex) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
  const mix = (color, fraction, to = 255) =>
    "#" +
    rgb(color)
      .map((n) =>
        Math.round(n * (1 - fraction) + fraction * to)
          .toString(16)
          .padStart(2, "0"),
      )
      .join("");
  function light(color) {
    const [r, g, b] = rgb(color).map((x) => (x / 255) ** 2.2);
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  }
  function mark(brand) {
    if (brand.logo) return "data:image/png;base64," + brand.logo;
    if (brand.name === defaults.name && brand.color === defaults.color) return "/icon.svg";
    // Use the first letter as a fallback logo in the header and favicon.
    const c = document.createElement("canvas"),
      g = c.getContext("2d");
    c.width = c.height = 96;
    const gradient = g.createLinearGradient(0, 0, 70, 95);
    gradient.addColorStop(0, mix(brand.color, 0.34));
    gradient.addColorStop(1, mix(brand.color, 0.05, 0));
    g.beginPath();
    g.roundRect(0, 0, 96, 96, 24);
    g.fillStyle = gradient;
    g.fill();
    g.fillStyle = light(brand.color) > 0.29 ? "#13131a" : "white";
    g.font = "bold 62px system-ui";
    g.textAlign = "center";
    g.textBaseline = "middle";
    g.fillText(Array.from(brand.name)[0]?.toUpperCase() || "B", 48, 51, 84);
    return c.toDataURL();
  }
  function title() {
    document.title = current.name + " · " + view[0].toUpperCase() + view.slice(1);
  }
  function apply() {
    if (version === state.brandID) return;
    version = state.brandID;
    current = state.brand || defaults;
    $("meta[name=theme-color]").content = current.color;
    const { name, color } = current,
      style = document.documentElement.style;
    const luminance = light(color);
    const primary = luminance < 0.09 ? mix(color, 0.23) : color;
    style.setProperty("--brand", color);
    style.setProperty("--primary", primary);
    style.setProperty("--on-primary", light(primary) > 0.19 ? "#0d1017" : "#fff");
    style.setProperty("--accent", mix(color, luminance < 0.09 ? 0.64 : 0.37));
    $("#brand-name").textContent = $("#wall-name").textContent = name;
    $(".brand").title = name;
    $(".brand").setAttribute("aria-label", name + " home");
    const url = mark(current);
    $("#wall-logo").src = $(".brand img").src = $("link[rel=icon]").href = url;
    $("#wall-logo").hidden = !current.logo && name === defaults.name;
    // Both cameras use the same sign, measured in em to accommodate wide glyphs.
    function fit() {
      const g = document.createElement("canvas").getContext("2d");
      g.font = "790 100px Geist, sans-serif";
      const em = g.measureText(name).width / 100 + ($("#wall-logo").hidden ? 0 : 1.3);
      $("#wall").style.setProperty("--fit", String(Math.min(1, 5.15 / em)));
    }
    fit();
    document.fonts.ready.then(fit);
    title();
  }
  async function logo(file) {
    if (!["image/png", "image/jpeg", "image/webp"].includes(file.type) || file.size > 5242880)
      throw Error("Choose a PNG, JPEG or WebP up to 5 MB.");
    const bitmap = await createImageBitmap(file);
    try {
      const c = document.createElement("canvas");
      const scale = Math.min(1, 96 / Math.max(bitmap.width, bitmap.height));
      c.width = Math.max(1, Math.round(bitmap.width * scale));
      c.height = Math.max(1, Math.round(bitmap.height * scale));
      c.getContext("2d").drawImage(bitmap, 0, 0, c.width, c.height);
      return c.toDataURL("image/png").split(",")[1];
    } finally {
      bitmap.close();
    }
  }
  function edit() {
    const draft = { ...current, finish: state.brand?.finish || "brand" };
    form(
      "Company branding",
      "brand-form",
      '<div id="brand-preview"><canvas width="800" height="400" aria-hidden="true"></canvas><div><img alt=""><b></b></div></div>' +
        '<label>Company name<input name="company" required maxlength="42" autocomplete="organization" value="' +
        esc(current.name) +
        '"></label>' +
        '<div><h4>Company logo</h4><div class="wrap logo-row"><label class="upload">Choose image<input type="file" id="logo-file" accept="image/png,image/jpeg,image/webp"></label>' +
        action("use-letter", "Use default logo", "plain link") +
        '</div><p class="muted">PNG, JPEG or WebP up to 5 MB. Stored at up to 96 pixels.</p></div>' +
        '<fieldset><legend>Theme color</legend><div class="wrap palette">' +
        Object.entries(swatches)
          .map(
            ([name, hex]) =>
              '<button type="button" title="' +
              name +
              '" aria-label="' +
              name +
              '" data-color="' +
              hex +
              '" style="background:' +
              hex +
              '"></button>',
          )
          .join("") +
        '<input type="color" id="brand-color" aria-label="Custom color"><input id="brand-hex" aria-label="Hex color" pattern="#[A-Fa-f0-9]{6}" maxlength="7" required></div></fieldset>' +
        '<div class="row"><label>Wall finish' +
        field("finish", { brand: "Company color", graphite: "Graphite", oak: "Natural oak" }, draft.finish) +
        "</label><label>Apply to" +
        field("scope", { office: "Entire office", project: "This project only" }, "office") +
        "</label></div>" +
        '<label class="check"><input name="uniform" type="checkbox" ' +
        (draft.uniform ? "checked" : "") +
        ">Dress everyone in branded hoodies</label>" +
        '<div class="scope-note"><p class="muted" id="scope-note"></p>' +
        (state.projectBrand
          ? action("inherit-brand", "Use office branding for this project", "plain link")
          : "") +
        "</div>",
      "Save branding",
      action("default-brand", "Reset", "plain link"),
    );
    const f = $("#brand-form"),
      file = $("#logo-file"),
      hex = $("#brand-hex"),
      picker = $("#brand-color");
    const info = () => {
      $("#scope-note").textContent =
        f.elements.scope.value === "office"
          ? (state.demo
              ? "Applies to every project in this demo team, including new ones."
              : "Applies to every project in this data directory, including future projects.") +
            " Replaces project branding."
          : "Only " + state.repo + " will use this look. Other projects keep their current branding.";
    };
    info();
    f.elements.scope.onchange = info;
    const inherit = f.querySelector("[data-do=inherit-brand]");
    if (inherit)
      inherit.onclick = async () => {
        if (await mutate({ action: "brand", scope: "project", brand: null }))
          toast("Office branding restored.");
      };
    f.elements.finish.onchange = () => {
      draft.finish = f.elements.finish.value;
      preview();
    };
    f.elements.uniform.onchange = () => {
      draft.uniform = f.elements.uniform.checked;
    };
    let updateID = 0,
      frame;
    function preview() {
      const box = $("#brand-preview");
      box.style.setProperty("--tint", draft.color);
      box.querySelector("img").src = mark(draft);
      box.querySelector("b").textContent = draft.name || "Company";
      const id = ++updateID;
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(async () => {
        const base = await Office.picture("huddle");
        if (id !== updateID || !f.isConnected) return;
        const canvas = box.querySelector("canvas");
        canvas.getContext("2d").drawImage(Interior.plate(base, "huddle", draft, null, 800), 0, 0);
        const sign = box.querySelector("div");
        sign.style.transform =
          "translate(-50%,-50%) scale(" + Math.min(1, (box.clientWidth * 0.38) / sign.offsetWidth) + ")";
      });
      f.querySelector("[data-do=use-letter]").hidden = !draft.logo;
      f.querySelectorAll("[data-color]").forEach((b) =>
        b.setAttribute("aria-pressed", String(b.dataset.color === draft.color)),
      );
      picker.value = draft.color;
      hex.value = draft.color;
    }
    f.elements.company.oninput = (e) => {
      draft.name = e.target.value.trim();
      preview();
    };
    picker.oninput = (e) => {
      draft.color = e.target.value;
      preview();
    };
    hex.oninput = () => {
      if (hex.validity.valid) {
        draft.color = hex.value.toLowerCase();
        preview();
      }
    };
    f.querySelectorAll("[data-color]").forEach(
      (b) =>
        (b.onclick = () => {
          draft.color = b.dataset.color;
          preview();
        }),
    );
    const submit = f.querySelector("[type=submit]");
    file.onchange = async () => {
      if (!file.files.length) return;
      submit.disabled = file.disabled = true;
      try {
        draft.logo = await logo(file.files[0]);
        preview();
        f.querySelector("#logo-file").value = "";
      } catch (e) {
        if (f.isConnected) toast(e.message);
      } finally {
        submit.disabled = file.disabled = false;
      }
    };
    f.querySelector("[data-do=use-letter]").onclick = () => {
      delete draft.logo;
      preview();
    };
    f.querySelector("[data-do=default-brand]").onclick = () => {
      delete draft.logo;
      Object.assign(draft, defaults);
      f.elements.company.value = draft.name;
      f.elements.finish.value = draft.finish;
      f.elements.uniform.checked = draft.uniform;
      preview();
    };
    f.onsubmit = async (e) => {
      e.preventDefault();
      e.stopPropagation();
      if (!draft.name) return toast("Enter a company name.");
      const scope = f.elements.scope.value;
      if (!submit.disabled && (await mutate({ action: "brand", scope, brand: draft })))
        toast(scope === "office" ? "Office branding saved." : "Project branding saved.");
    };
    preview();
  }
  return {
    apply,
    title,
    edit,
    dressed(a) {
      return current.uniform ? { ...a, outfit: "branded", fabric: "" } : a;
    },
    get theme() {
      return current;
    },
    get chrome() {
      return mix(current.color, 0.62, 22);
    },
    get color() {
      return current.color;
    },
    get name() {
      return current.name;
    },
  };
})();
