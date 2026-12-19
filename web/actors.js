// Articulated, camera-space character rig. Angles are radians. Each link keeps
// its length and pivots at a joint. Feet, chairs and the keyboard stay planted.
"use strict";
const Actors = (() => {
  const { sin, cos, PI } = Math;
  const active = (a) => a.thinking || a.status === "Planning" || a.status === "Working";
  const cap = (x) => Math.max(0, Math.min(1, x));
  const smooth = (x) => {
    x = cap(x);
    return x * x * (3 - 2 * x);
  };
  const pulse = (x, up, hold, down) => smooth(x / up) * smooth((up + hold + down - x) / down);
  // Neck root, mouth center, near eye for each pose. Local atlas coordinates.
  const faces = {
    cast: [
      [101, 99, 120, 86, 114, 64],
      [95, 94, 112, 86, 103, 64],
      [95, 97, 119, 89, 108, 64],
      [101, 97, 119, 89, 110, 68],
      [95, 95, 125, 85, 115, 62],
      [100, 100, 117, 88, 109, 67],
      [99, 96, 125, 95, 114, 72],
      [97, 98, 121, 85, 111, 65],
    ],
    stand: [
      [121, 73, 144, 59, 136, 41],
      [96, 72, 118, 58, 111, 41],
      [97, 74, 123, 59, 113, 43],
      [92, 76, 118, 61, 103, 45],
      [103, 74, 127, 58, 117, 41],
      [103, 77, 121, 64, 112, 48],
      [107, 80, 126, 72, 119, 54],
      [93, 75, 118, 62, 109, 45],
    ],
    coffee: [
      [97, 91, 118, 75, 106, 55],
      [81, 90, 104, 76, 94, 53],
      [79, 91, 105, 74, 96, 55],
      [97, 92, 117, 79, 104, 59],
      [103, 91, 123, 76, 113, 55],
      [97, 91, 119, 79, 108, 61],
      [94, 91, 127, 86, 113, 65],
      [93, 93, 122, 82, 111, 60],
    ],
  };
  const tones = ["#e8b290", "#c78962", "#895339", "#f3c9ac", "#e4b18b", "#b7754a", "#78452c", "#bc815d"];
  const point = (x, y, angle, dx, dy) => [
    x + dx * cos(angle) - dy * sin(angle),
    y + dx * sin(angle) + dy * cos(angle),
  ];
  function pivot(g, x, y, a) {
    g.translate(x, y);
    g.rotate(a);
    g.translate(-x, -y);
  }
  function sheet(w, h, read = false) {
    const c = document.createElement("canvas");
    c.width = w;
    c.height = h;
    return c.getContext("2d", { willReadFrequently: read });
  }
  function extract(img, index, pose) {
    const g = sheet(240, 440, true),
      i = index % 4;
    const borders = pose === "stand" ? [0, 243, 435, 657, 880] : [0, 220, 440, 660, 880];
    const x = Math.max(borders[i], i * 220),
      w = borders[i + 1] - x;
    g.drawImage(img, x + 1, 0, w - 2, 440, x + 1 - i * 220, 0, w - 2, 440);
    return g;
  }
  function segment(g, p) {
    const q = new Path2D(p),
      c = sheet(240, 260);
    c.clip(q);
    c.drawImage(g.canvas, 0, 0);
    return { path: q, img: c.canvas };
  }
  function erase(g, p) {
    g.save();
    g.globalCompositeOperation = "destination-out";
    g.fill(p);
    g.restore();
  }
  function fill(g, p, style) {
    g.fillStyle = style;
    g.fill(p);
  }
  // Material tint is evaluated once on outfit changes. Preserve photographed
  // fabric folds, occlusions and rim light. The hands stay independent.
  function garment(g, pose, k, a, logo) {
    const data = g.getImageData(0, 0, 240, 255),
      px = data.data;
    const color = a.fabric || Branding.color;
    const rgb = color.match(/[0-9a-f]{2}/gi).map((x) => parseInt(x, 16));
    const skin = tones[a.avatar]
      .slice(1)
      .match(/../g)
      .map((x) => parseInt(x, 16));
    const lamp = k === 4 ? 89 : k === 6 ? 77 : 151;
    const stand = pose === "stand";
    const hem = stand ? 281 : 240;
    for (let i = 0; i < px.length; i += 4) {
      const x = (i >> 2) % 240,
        y = (i / 960) | 0;
      if (!px[i + 3] || y < (stand ? 73 : 92) || y > hem) continue;
      if (
        !stand &&
        (x < 18 ||
          (y < 145 && x < Math.max(k === 6 ? 27 : 19, (k === 6 ? 50 : 44) - (y - 96) * 0.48)) ||
          (y > 217 && (x < 45 || x > 153)) ||
          (x > 172 && y < 130))
      )
        continue;
      if (
        (stand && y > 213 && (x > 103 || x < 51)) ||
        (y < (stand ? 86 : 111) && x > faces[pose][k][0] - 14 && x < faces[pose][k][0] + 18)
      )
        continue;
      const r = px[i],
        v = px[i + 1],
        b = px[i + 2],
        l = 0.36 * r + 0.47 * v + 0.17 * b;
      if (stand && y > 214 && x > 51 && x < 103 && !(r > v * 1.07 && r > b + 13)) continue;
      if (((stand && k === 0) || (!stand && k === 0)) && y < 156 && x > 120 && r > b + 10) continue;
      const isSkin =
        r > v * 1.07 &&
        v > b * 0.99 &&
        r > b + 11 &&
        y > (stand ? 99 : 109) &&
        !(k === 0 && y < 142 && x > 124);
      if (isSkin) {
        if (k !== a.avatar) for (let j = 0; j < 3; j++) px[i + j] = (skin[j] * l) / 179;
      } else if (
        !(pose === "coffee" && y < 150 && x > 91 && l > 145 && Math.abs(r - b) < 23) &&
        !(x < 45 && y < 130 && Math.abs(r - b) < 14 && k !== 4)
      ) {
        // Blend highlights back toward white and dark creases toward navy.
        const f = l / lamp;
        for (let j = 0; j < 3; j++)
          px[i + j] = Math.min(
            247,
            (rgb[j] * 0.69 + 13) * Math.min(f, 1.18) +
              Math.max(0, f - 1) * 87 +
              Math.max(0, 1 - f) * [4, 6, 14][j],
          );
      }
    }
    g.putImageData(data, 0, 0);
    if (a.outfit === "branded" && logo?.naturalWidth) {
      const [x, y] = stand
        ? [k === 4 ? 94 : k === 6 ? 91 : 110, 112]
        : pose === "coffee"
          ? [k === 6 ? 61 : 48, 137]
          : [k === 6 ? 91 : 84, 139];
      g.save();
      g.translate(x, y);
      g.rotate(-0.09);
      g.shadowBlur = 3;
      g.shadowColor = "#070916ce";
      g.fillStyle = "#141625d8";
      g.beginPath();
      g.roundRect(-13, -13, 26, 26, 5);
      g.fill();
      g.shadowBlur = 0;
      const size = 23 / Math.max(logo.naturalWidth, logo.naturalHeight),
        w = logo.naturalWidth * size,
        h = logo.naturalHeight * size;
      // Right-side actors face left. Counter the pose flip for the print.
      if (a.desk && a.desk % 2 === 0) g.scale(-1, 1);
      g.drawImage(logo, -w / 2, -h / 2, w, h);
      g.restore();
    }
  }
  // Atlas-specific sleeve masks and local hinges. The panel behind a lifted
  // arm is the same material as the shirt underneath.
  const speakers = [
    [172, 157, "M159 148L185 106L235 97V160L190 175L170 170Z"],
    [115, 155, "M87 137L128 136L165 115L166 160L103 180L106 153Z"],
    [58, 170, "M49 160L88 153L115 128L149 144L148 170L96 179L50 189Z"],
    [104, 171, "M61 161L98 151L112 131L174 126L165 189L113 188L72 184L59 180Z"],
    [163, 151, "M159 148L199 95L229 116L226 145L174 167L160 160Z"],
    [137, 162, "M78 124L109 126L116 137L153 144L150 166L105 151L75 150Z"],
    [82, 169, "M78 159L113 138L147 147L147 170L83 178Z"],
    [61, 176, "M54 164L111 152L136 131L183 133L167 183L123 183L88 180L53 185Z"],
  ];
  // Elbow, cup rim, visible forearm path and tip of the cup.
  const mugs = [
    [52, 191, 116, 122, "M76 145L85 131L103 120H130V148L100 151L88 158Z"],
    [41, 183, 107, 116, "M63 138L77 122L95 115H121L120 143L93 148L78 157Z"],
    [52, 192, 121, 109, "M71 137L86 114L105 108H135V136L108 136L90 152Z"],
    [76, 178, 134, 79, "M77 146L99 88L124 76H147L151 106L121 113L101 154Z"],
    [60, 183, 129, 118, "M81 142L94 124L117 116H141V143L111 151L97 161Z"],
    [55, 189, 116, 120, "M74 143L88 127L99 119H128V146L102 149L90 162Z"],
    [74, 173, 140, 91, "M80 143L98 103L126 87H153V118L123 123L99 155Z"],
    [65, 187, 137, 122, "M88 144L106 126L121 120H148L148 148L121 151L102 164Z"],
  ];
  function make(a, pose, atlases, logo) {
    const id = a.avatar,
      custom = ["hoodie", "branded"].includes(a.outfit);
    const k = custom ? (a.gender === "man" ? 4 : id === 6 ? 6 : 0) : id;
    const standing = pose === "stand",
      coffee = pose === "coffee";
    const body = extract(atlases[k >> 2], k, pose);
    const [nx, ny] = faces[pose][k],
      [fx, fy, mx, my, ex, ey] = faces[pose][id];
    const headSource = id === k ? body : extract(atlases[id >> 2], id, pose);
    const headMask =
      "M0 0H236V" +
      (fy - 11) +
      "H" +
      (fx + 46) +
      "L" +
      (fx + 26) +
      " " +
      (fy + 6) +
      "L" +
      (fx - 7) +
      " " +
      (fy + 8) +
      "L" +
      (fx - 27) +
      " " +
      (fy - 6) +
      "H0Z";
    const head = segment(headSource, headMask);
    if (!standing) {
      const hc = head.img.getContext("2d");
      // The rim of the chair and the raised cup belong to separate links.
      hc.clearRect(0, 76, id === 0 || id === 5 ? 29 : 46, 37);
      if (coffee && (id === 3 || id === 6)) {
        hc.clearRect(id === 3 ? 121 : 127, id === 3 ? 77 : 89, 68, 32);
        if (k !== id) hc.clearRect(97, 84, 66, 25);
      }
    }
    erase(
      body,
      new Path2D(
        "M0 0H240V" +
          (ny - 10) +
          "H" +
          (nx + 39) +
          "L" +
          (nx + 15) +
          " " +
          ny +
          "H" +
          (nx - 12) +
          "L" +
          (nx - 28) +
          " " +
          (ny - 11) +
          "H0Z",
      ),
    );
    if (custom) garment(body, pose, k, a, logo);
    const arms = [];
    function link(x, y, path, under) {
      const sprite = segment(body, path);
      erase(body, sprite.path);
      if (under && coffee && atlases.shirts) {
        body.save();
        body.clip(sprite.path);
        body.drawImage(atlases.shirts[k >> 2], (k % 4) * 220 + 1, 0, 218, 240, 1, 0, 218, 240);
        body.restore();
      } else if (under) {
        body.save();
        body.clip(sprite.path);
        const tint = custom
          ? a.fabric || Branding.color
          : ["#926998", "#1f3032", "#26314a", "#984925", "#25252a", "#ba7421", "#183eac", "#575747"][k];
        const grad = body.createLinearGradient(x, y - 15, x + 62, y - 12);
        grad.addColorStop(0, tint);
        grad.addColorStop(0.65, tint);
        grad.addColorStop(1, "#17171a");
        fill(body, new Path2D(under), grad);
        body.globalAlpha = 0.26;
        fill(body, new Path2D(under), "#12101a");
        body.restore();
      }
      arms.push({ x, y, img: sprite.img });
    }
    if (standing) {
      const [x, y, p] = speakers[k];
      const edge = [175, 149, 151, 151, 169, 158, 153, 157][k];
      link(x, y, p, "M45 100H" + edge + "V200H45Z");
    } else if (coffee) {
      const [x, y, , , p] = mugs[k];
      link(x, y, p, "M20 108L139 81L165 214H30Z");
    } else {
      link(60, 215, "M53 201L93 201L130 194L163 199L162 228L121 225L87 228L57 231Z", "M49 185H167V230H49Z");
      link(166, 196, "M158 198L169 184L189 184L219 195V223L179 220L164 214Z", "M155 175H182V210H155Z");
    }
    return {
      body: body.canvas,
      head: head.img,
      arms,
      id,
      k,
      pose,
      nx,
      ny,
      fx,
      fy,
      mx,
      my,
      ex,
      ey,
      seed: a.id * 0.873,
      working: active(a),
      review: a.status === "Review",
    };
  }
  function mouth(g, r, v, blink) {
    if (blink) {
      g.lineWidth = 3;
      g.lineCap = "round";
      g.strokeStyle = tones[r.id];
      g.beginPath();
      g.moveTo(r.ex - 5, r.ey);
      g.lineTo(r.ex + 5, r.ey);
      g.stroke();
      g.lineWidth = 1.3;
      g.strokeStyle = "#47332e";
      g.stroke();
    }
    if (v <= 0.05) return;
    g.save();
    g.translate(r.mx, r.my);
    g.rotate(-0.15);
    const w = r.pose === "stand" ? 5.75 : 7;
    g.fillStyle = "#51282b";
    g.beginPath();
    g.ellipse(0, 1, w, 1 + 3.35 * v, 0, 0, 2 * PI);
    g.fill();
    g.fillStyle = "#f4e6da";
    g.fillRect(-w * 0.8, 0.7 - v * 2.5, 1.6 * w, 0.8 + v * 0.7);
    g.fillStyle = "#ce7a73";
    g.fillRect(-w * 0.42, 1.4 + 1.8 * v, w * 0.82, v);
    g.restore();
  }
  function keys(r, t) {
    const phase = (t * 1.13 + r.seed * 0.33) % 4;
    return r.working ? smooth((3.3 - phase) * 4) * smooth(phase * 6) : 0;
  }
  function paint(g, r, t, speaking, beat, onlyHands = false) {
    const { k, nx, ny, seed } = r,
      standing = r.pose === "stand",
      coffee = r.pose === "coffee";
    const b = t + seed,
      desk = !standing && !coffee,
      press = keys(r, t);
    const energy = speaking ? pulse(beat, 0.3, 2.36, 0.38) : 0;
    const nod = pulse((b * 1.32) % 4.9, 0.35, 0.07, 0.53);
    const read = desk ? (r.working ? 1 - press : 0.4) * pulse(b % 4, 0.5, 1, 0.7) : 0;
    const speech = energy * Math.max(0, sin(beat * 19) + sin(beat * 11) * 0.33);
    const sipTime = (b * 1.24) % 6.1;
    const sip = coffee && !speaking ? pulse(sipTime, 0.92, 0.54, 0.9) : 0;
    const lean =
      0.024 * sin(b * 2.18) +
      energy * (0.044 + 0.025 * sin(beat * 5)) +
      0.022 * press +
      0.04 * read +
      0.045 * sip;
    const split = standing ? 201 : 237;
    const breath = 1.6 * sin(b * 2.94);
    g.save();
    if (!onlyHands) g.drawImage(r.body, 0, split - 6, 240, 446 - split, 0, split - 6, 240, 446 - split);
    g.translate(0, breath);
    pivot(g, 100, split, lean);
    if (!onlyHands) {
      g.drawImage(r.body, 0, 0, 240, split, 0, 0, 240, split);
      g.save();
      g.translate(nx - r.fx, ny - r.fy);
      const tilt =
        0.045 * sin(b * 1.73) +
        0.115 * nod +
        energy * (0.075 * sin(beat * 7.7) - 0.04) -
        0.116 * read -
        0.055 * sip;
      pivot(g, r.fx, r.fy, tilt);
      g.drawImage(r.head, 0, 0);
      mouth(g, r, speech, (b * 1.24) % 4.12 < 0.16);
      g.restore();
    }
    r.arms.forEach(({ img, x, y }, i) => {
      g.save();
      if (standing) {
        const talk = Math.sin(beat * 5.15) * 0.18 - 0.125;
        const scale = [1, 0.29, 0.92, 0.42, 1, 0.23, 0.81, 0.4][k];
        const gesture = scale * (0.058 * sin(b * 3.5) + energy * talk);
        g.translate(energy * scale * 4, energy * scale * -3);
        pivot(g, x, y, gesture);
      } else if (coffee) {
        // Raise the elbow before rotating the forearm, keeping the cup upright.
        const [, , cx, cy] = mugs[k],
          isHigh = cy < 100;
        const lift = isHigh ? (sip - 1) * 0.1 : sip;
        const angle = -0.12 * lift + 0.04 * sin(b * 3.6) + 0.086 * energy * sin(beat * 5);
        const [px, py] = point(x, y, angle, cx - x, cy - y);
        const dx = (isHigh ? -9 : r.mx + nx - r.fx + 8 - cx) * lift;
        const dy = (isHigh ? -24 : r.my + ny - r.fy + 3 - cy) * lift;
        const tx = dx + (cx - px) * Math.abs(lift),
          ty = dy + (cy - py) * Math.abs(lift);
        if (!isHigh) {
          const [wx, wy] = point(x, y, angle, cx - 27 - x, cy + 20 - y);
          const [elx, ely] = [x + tx * 0.34, y + ty * 0.23];
          const line = (color, width, u, v, p, q) => {
            g.beginPath();
            g.moveTo(u, v);
            g.lineTo(p, q);
            g.lineWidth = width;
            g.strokeStyle = color;
            g.lineCap = "round";
            g.stroke();
          };
          const sleeve = [
            "#a47ca6",
            "#203337",
            "#393e4d",
            "#843820",
            "#292828",
            "#c6831b",
            "#14378f",
            "#434641",
          ][k];
          line(sleeve, 28, x - 5, y - 9, elx, ely);
          line("#392320", 20, elx, ely, wx + tx, wy + ty);
          const skin = g.createLinearGradient(elx - 11, ely - 11, elx + 10, ely + 8);
          skin.addColorStop(0, tones[r.id]);
          skin.addColorStop(0.52, tones[r.id]);
          skin.addColorStop(1, "#744437");
          line(skin, 19, elx, ely, wx + tx, wy + ty);
        }
        g.translate(tx, ty);
        pivot(g, x, y, angle);
        g.drawImage(img, 0, 0);
        g.globalAlpha = 0.28 * (1 - sip);
        g.lineWidth = 1.8;
        g.strokeStyle = "#fff6e2";
        g.beginPath();
        g.moveTo(cx, cy - 3);
        g.bezierCurveTo(cx - 10 + 5 * sin(b * 3), cy - 12, cx + 7 + 6 * sin(b * 2), cy - 15, cx - 2, cy - 26);
        g.stroke();
        g.restore();
        return;
      } else {
        // Separate strokes alternate between hands. Counteract shoulder motion
        // so that contact occurs at the same board height on every stroke.
        const tick = 2 * PI * (t * (i ? 3.65 : 3.13) + seed + i * 0.42) + 0.34 * sin(9 * b);
        const down = (1 + sin(tick)) * 0.5;
        const reach = i ? 34 : 83;
        const strike = press * (down * 10 - 8);
        g.translate(press * (4 * sin(4.2 * b + i * 2.5) + 1.5 * cos(tick)), -breath - (x - 100) * lean);
        pivot(g, x, y, strike / reach - lean);
      }
      g.drawImage(img, 0, 0);
      g.restore();
    });
    g.restore();
  }
  return { make, paint, active, keys };
})();
