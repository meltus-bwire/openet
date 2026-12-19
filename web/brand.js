"use strict";
const Branding = (() => {
  const defaults = { name: "Openet", color: "#9264f6", finish: "oak", uniform: false };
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
  const rgb = (hex) => [1, rgbValue, rgbValueValue].map((start) => parseInt(hex.slice(start, start + rgbStartOffset), rgbParseIntRadix));
  const mix = (color, fraction, to = mixToDefault) =>
    "#" +
    rgb(color)
      .map((channel) =>
        Math.round(channel * (1 - fraction) + fraction * to)
          .toString(mixToStringRadix)
          .padStart(mixPadStartLength, fill0),
      )
      .join("");
  function light(color) {
    const [red, green, blue] = rgb(color).map((channel) => (channel / lightChannelDivisor) ** lightExponent);
    return lightRedFactor * red + lightGreenFactor * green + lightBlueFactor * blue;
  }
  function mark(brand) {
    if (brand.logo) return "data:image/png;base64," + brand.logo;
    if (brand.name === defaults.name && brand.color === defaults.color) return "/icon.svg";
    const canvas = document.createElement(tagCanvas),
      graphics = canvas.getContext(contextKind2d);
    canvas.width = canvas.height = markHeight;
    const gradient = graphics.createLinearGradient(0, 0, markCreateLinearGradientEndX, markCreateLinearGradientEndY);
    gradient.addColorStop(0, mix(brand.color, markMixFraction));
    gradient.addColorStop(1, mix(brand.color, markMixFractionValue, 0));
    graphics.beginPath();
    graphics.roundRect(0, 0, markRoundRectWidth, markRoundRectHeight, markRoundRectRadius);
    graphics.fillStyle = gradient;
    graphics.fill();
    graphics.fillStyle = light(brand.color) > markLightLimit ? "#13131a" : fillStyleWhite;
    graphics.font = "bold 62px system-ui";
    graphics.textAlign = textAlignCenter;
    graphics.textBaseline = textBaselineMiddle;
    graphics.fillText(Array.from(brand.name)[0]?.toUpperCase() || textB, markFillTextLeft, markFillTextTop, markFillTextMaximumWidth);
    return canvas.toDataURL();
  }
  function title() {
    document.title = current.name + " · " + view[0].toUpperCase() + view.slice(1);
  }
  function apply() {
    if (version === state.brandID) return;
    version = state.brandID;
    current = state.brand || defaults;
    queryElement("meta[name=theme-color]").content = current.color;
    const { name, color } = current,
      style = document.documentElement.style;
    const luminance = light(color);
    const primary = luminance < applyLuminanceLimit ? mix(color, applyMixFraction) : color;
    style.setProperty(propertyBrand, color);
    style.setProperty(propertyPrimary, primary);
    style.setProperty(propertyOnPrimary, light(primary) > applyLightLimit ? "#0d1017" : "#fff");
    style.setProperty(propertyAccent, mix(color, luminance < applyLuminanceLimit ? applyMixFractionWhenLuminance : applyMixFractionOtherwise));
    queryElement("#brand-name").textContent = queryElement("#wall-name").textContent = name;
    queryElement(".brand").title = name;
    queryElement(".brand").setAttribute(attributeAriaLabel, name + " home");
    const url = mark(current);
    queryElement("#wall-logo").src = queryElement(".brand img").src = queryElement("link[rel=icon]").href = url;
    queryElement("#wall-logo").hidden = !current.logo && name === defaults.name;
    function fit() {
      const graphics = document.createElement(tagCanvas).getContext(contextKind2d);
      graphics.font = "790 100px Geist, sans-serif";
      const em = graphics.measureText(name).width / fitWidthDivisor + (queryElement("#wall-logo").hidden ? 0 : fitOffsetOtherwise);
      queryElement("#wall").style.setProperty(propertyFit, String(Math.min(1, fitEmNumerator / em)));
    }
    fit();
    document.fonts.ready.then(fit);
    title();
  }
  async function logo(file) {
    if (![typeImagePng, typeImageJpeg, typeImageWebp].includes(file.type) || file.size > logoSizeLimit)
      throw Error("Choose a PNG, JPEG or WebP up to 5 MB.");
    const bitmap = await createImageBitmap(file);
    try {
      const canvas = document.createElement(tagCanvas);
      const scale = Math.min(1, logoMaxNumerator / Math.max(bitmap.width, bitmap.height));
      canvas.width = Math.max(1, Math.round(bitmap.width * scale));
      canvas.height = Math.max(1, Math.round(bitmap.height * scale));
      canvas.getContext(contextKind2d).drawImage(bitmap, 0, 0, canvas.width, canvas.height);
      return canvas.toDataURL(argument1ImagePng).split(",")[1];
    } finally {
      bitmap.close();
    }
  }
  function edit() {
    const draft = { ...current, finish: state.brand?.finish || finishBrand };
    form(
      "Company branding",
      nameBrandForm,
      '<div id="brand-preview"><canvas width="800" height="400" aria-hidden="true"></canvas><div><img alt=""><b></b></div></div>' +
        '<label>Company name<input name="company" required maxlength="42" autocomplete="organization" value="' +
        esc(current.name) +
        '"></label>' +
        '<div><h4>Company logo</h4><div class="wrap logo-row"><label class="upload">Choose image<input type="file" id="logo-file" accept="image/png,image/jpeg,image/webp"></label>' +
        action(keyUseLetter, "Use default logo", "plain link") +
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
        field(nameFinish, { brand: "Company color", graphite: graphiteGraphite, oak: "Natural oak" }, draft.finish) +
        "</label><label>Apply to" +
        field(nameScope, { office: "Entire office", project: "This project only" }, currentOffice) +
        "</label></div>" +
        '<label class="check"><input name="uniform" type="checkbox" ' +
        (draft.uniform ? uniformChecked : "") +
        ">Dress everyone in branded hoodies</label>" +
        '<div class="scope-note"><p class="muted" id="scope-note"></p>' +
        (state.projectBrand
          ? action(keyInheritBrand, "Use office branding for this project", "plain link")
          : "") +
        "</div>",
      "Save branding",
      action(keyDefaultBrand, txtReset, "plain link"),
    );
    const formElement = queryElement("#brand-form"),
      file = queryElement("#logo-file"),
      hex = queryElement("#brand-hex"),
      picker = queryElement("#brand-color");
    const info = () => {
      queryElement("#scope-note").textContent =
        formElement.elements.scope.value === valueOffice
          ? (state.demo
              ? "Applies to every project in this demo team, including new ones."
              : "Applies to every project in this data directory, including future projects.") +
            " Replaces project branding."
          : "Only " + state.repo + " will use this look. Other projects keep their current branding.";
    };
    info();
    formElement.elements.scope.onchange = info;
    const inherit = formElement.querySelector("[data-do=inherit-brand]");
    if (inherit)
      inherit.onclick = async () => {
        if (await mutate({ action: actionBrand, scope: scopeProject, brand: null }))
          toast("Office branding restored.");
      };
    formElement.elements.finish.onchange = () => {
      draft.finish = formElement.elements.finish.value;
      preview();
    };
    formElement.elements.uniform.onchange = () => {
      draft.uniform = formElement.elements.uniform.checked;
    };
    let updateID = 0,
      frame;
    function preview() {
      const box = queryElement("#brand-preview");
      box.style.setProperty(propertyTint, draft.color);
      box.querySelector(argument1Img).src = mark(draft);
      box.querySelector(argument1B).textContent = draft.name || textContentCompany;
      const id = ++updateID;
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(async () => {
        const base = await Office.picture(argument1Huddle);
        if (id !== updateID || !formElement.isConnected) return;
        const canvas = box.querySelector(argument1Canvas);
        canvas.getContext(contextKind2d).drawImage(Interior.plate(base, argument2Huddle, draft, null, previewPlateArgument5), 0, 0);
        const sign = box.querySelector(argument1Div);
        sign.style.transform =
          "translate(-50%,-50%) scale(" + Math.min(1, (box.clientWidth * previewClientWidthFactor) / sign.offsetWidth) + ")";
      });
      formElement.querySelector("[data-do=use-letter]").hidden = !draft.logo;
      formElement.querySelectorAll("[data-color]").forEach((swatch) =>
        swatch.setAttribute(attributeAriaPressed, String(swatch.dataset.color === draft.color)),
      );
      picker.value = draft.color;
      hex.value = draft.color;
    }
    formElement.elements.company.oninput = (event) => {
      draft.name = event.target.value.trim();
      preview();
    };
    picker.oninput = (event) => {
      draft.color = event.target.value;
      preview();
    };
    hex.oninput = () => {
      if (hex.validity.valid) {
        draft.color = hex.value.toLowerCase();
        preview();
      }
    };
    formElement.querySelectorAll("[data-color]").forEach(
      (swatch) =>
        (swatch.onclick = () => {
          draft.color = swatch.dataset.color;
          preview();
        }),
    );
    const submit = formElement.querySelector("[type=submit]");
    file.onchange = async () => {
      if (!file.files.length) return;
      submit.disabled = file.disabled = true;
      try {
        draft.logo = await logo(file.files[0]);
        preview();
        formElement.querySelector("#logo-file").value = "";
      } catch (error) {
        if (formElement.isConnected) toast(error.message);
      } finally {
        submit.disabled = file.disabled = false;
      }
    };
    formElement.querySelector("[data-do=use-letter]").onclick = () => {
      delete draft.logo;
      preview();
    };
    formElement.querySelector("[data-do=default-brand]").onclick = () => {
      delete draft.logo;
      Object.assign(draft, defaults);
      formElement.elements.company.value = draft.name;
      formElement.elements.finish.value = draft.finish;
      formElement.elements.uniform.checked = draft.uniform;
      preview();
    };
    formElement.onsubmit = async (event) => {
      event.preventDefault();
      event.stopPropagation();
      if (!draft.name) return toast("Enter a company name.");
      const scope = formElement.elements.scope.value;
      if (!submit.disabled && (await mutate({ action: actionBrand, scope, brand: draft })))
        toast(scope === scopeOffice ? "Office branding saved." : "Project branding saved.");
    };
    preview();
  }
  return {
    apply,
    title,
    edit,
    dressed(agent) {
      return current.uniform ? { ...agent, outfit: outfitBranded, fabric: "" } : agent;
    },
    get theme() {
      return current;
    },
    get chrome() {
      return mix(current.color, chromeMixFraction, chromeMixTo);
    },
    get color() {
      return current.color;
    },
    get name() {
      return current.name;
    },
  };
})();
