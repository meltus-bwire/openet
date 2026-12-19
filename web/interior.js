// The still plates use the same camera coordinates as the exported desks.
// Repaint materials once per brand change, before actors and the depth matte.
"use strict";
const Interior = (() => {
  let revision,
    rooms = new Map();
  function plate(base, view, brand, logo, width = 1600) {
    const c = document.createElement("canvas");
    c.width = width;
    c.height = width / 2;
    const g = c.getContext("2d", { alpha: false });
    g.scale(width / 1600, width / 1600);
    g.drawImage(base, 0, 0, 1600, 800);
    const { color, finish } = brand;
    const glass = finish === "graphite" ? "#343947" : color;
    function material(path, paint, amount, blend = "color") {
      g.save();
      g.globalCompositeOperation = blend;
      g.globalAlpha = amount;
      g.fillStyle = paint;
      g.fill(new Path2D(path), "evenodd");
      g.restore();
    }
    function lit(x, y, w, h, strength) {
      g.save();
      g.translate(x, y);
      g.scale(w, h);
      g.globalCompositeOperation = "screen";
      const light = g.createRadialGradient(0, 0, 0, 0, 0, 1);
      light.addColorStop(0, color);
      light.addColorStop(1, color + "00");
      g.globalAlpha = strength;
      g.fillStyle = light;
      g.fillRect(-1, -1, 2, 2);
      g.restore();
    }
    function strip(path, weight) {
      g.save();
      g.strokeStyle = g.shadowColor = color;
      g.shadowBlur = weight * 3;
      g.lineCap = "round";
      g.lineWidth = weight;
      g.stroke(new Path2D(path));
      g.strokeStyle = "rgba(255,255,255,0.65)";
      g.lineWidth = weight * 0.32;
      g.stroke(new Path2D(path));
      g.restore();
    }
    function wall(path) {
      if (finish === "oak") return;
      material(path, glass, 0.92);
      material(path, glass, finish === "graphite" ? 0.57 : 0.34, "multiply");
    }
    function stamp(x, y, size, tilt = 0) {
      if (!logo?.naturalWidth) return;
      const k = size / Math.max(logo.naturalWidth, logo.naturalHeight);
      g.save();
      g.translate(x, y);
      g.transform(1, tilt, -tilt * 0.46, 0.94, 0, 0);
      g.shadowBlur = 2;
      g.shadowColor = "#0009";
      g.drawImage(
        logo,
        (-logo.naturalWidth * k) / 2,
        (-logo.naturalHeight * k) / 2,
        logo.naturalWidth * k,
        logo.naturalHeight * k,
      );
      g.restore();
    }
    if (view === "studio") {
      wall(
        "M567 0H1033L1016 229H964V210H944V226H929L918 213H861L822 205V226H781L778 205L733 216V226H663V194L685 163L610 155L606 218H634V226H584Z",
      );
      lit(800, 72, 244, 138, 0.29);
      lit(800, 714, 685, 260, 0.105);
      strip("M569 0L585 228M1031 0L1015 228M593 228H632M664 228H732M781 228H819M965 228H1004", 4);
      // The back of each laptop carries the company mark. No editor
      // content is visible from this camera.
      for (const side of [1, -1]) {
        g.save();
        if (side < 0) {
          g.translate(1600, 0);
          g.scale(-1, 1);
        }
        strip("M509 472L544 459M582 445L614 433M659 393V412M645 287L669 280M701 273L726 265M762 238V254", 3);
        material(
          "M348 539L399 521L410 536L487 509L492 524L532 510L547 527L446 565L445 535L356 552ZM522 338L555 328L564 335L529 339Z",
          color,
          0.68,
        );
        g.fillStyle = "#241e23";
        g.fillRect(396, 558, 16, 12);
        g.fillRect(556, 344, 13, 12);
        g.restore();
        stamp(800 - side * 396, 564, 22, -side * 0.19);
        stamp(800 - side * 238, 350, 16, -side * 0.12);
      }
    } else if (view === "huddle") {
      g.scale(1600 / 1400, 1600 / 1400);
      wall(
        "M410 0H990L982 372H914V336H887V370H869L866 350H769V370H520L525 337L547 286L536 269L452 269L440 340L480 354V370H418Z",
      );
      lit(700, 156, 311, 240, 0.36);
      lit(700, 613, 532, 178, 0.12);
      strip("M410 0L418 379M989 0L980 379M434 373H479M521 373H769M870 373H886M916 373H968", 6);
      strip("M411 510H987", 3);
    } else {
      wall(
        "M0 0H960L952 196L638 189L630 193L634 294L369 323L370 229L341 216L337 87L265 70L216 101L161 79L133 92L58 123L81 191L159 196L177 254L6 306L0 305Z",
      );
      material("M960 0H1600V294L1525 364L1451 376L1491 150L1219 144L1187 210L955 196Z", color, 0.5);
      material(
        "M157 696L280 597L488 581L499 528L817 547L800 588L889 597L873 752Z M273 654L303 625L337 623L350 638L315 688L273 684Z M350 696L410 626L694 652L670 721Z",
        color,
        0.44,
      );
      lit(540, 50, 573, 164, 0.33);
      strip("M0 40L985 37", 8);
      strip("M161 696L872 753", 3);
      stamp(83, 632, 50, -0.13);
      g.save();
      g.translate(679, 149);
      g.shadowColor = color;
      g.shadowBlur = 17;
      g.font = "760 39px Geist, sans-serif";
      g.textBaseline = "middle";
      g.fillStyle = "#fff";
      const w = Math.min(423, g.measureText(brand.name).width);
      stamp(-w / 2 - 35, 0, 45);
      g.fillText(brand.name, -w / 2, 0, 423);
      g.restore();
    }
    return c;
  }
  function room(base, view) {
    if (revision !== state.brandID) {
      rooms.clear();
      revision = state.brandID;
    }
    if (!rooms.has(view))
      rooms.set(view, plate(base, view, Branding.theme, document.getElementById("wall-logo")));
    return rooms.get(view);
  }
  return { room, plate };
})();
