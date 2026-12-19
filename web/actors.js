"use strict";
const Actors = (() => {
  const { sin, cos, PI } = Math;
  const active = (agent) => agent.thinking || agent.status === statusPlanning || agent.status === statusWorking;
  const cap = (amount) => Math.max(0, Math.min(1, amount));
  const smooth = (amount) => {
    amount = cap(amount);
    return amount * amount * (smoothOffset - smoothAmountFactor * amount);
  };
  const pulse = (phase, up, hold, down) => smooth(phase / up) * smooth((up + hold + down - phase) / down);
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
  const point = (originX, originY, angle, dx, dy) => [
    originX + dx * cos(angle) - dy * sin(angle),
    originY + dx * sin(angle) + dy * cos(angle),
  ];
  function pivot(graphics, pivotX, pivotY, angle) {
    graphics.translate(pivotX, pivotY);
    graphics.rotate(angle);
    graphics.translate(-pivotX, -pivotY);
  }
  function sheet(width, height, read = false) {
    const canvas = document.createElement(tagCanvas);
    canvas.width = width;
    canvas.height = height;
    return canvas.getContext(contextKind2d, { willReadFrequently: read });
  }
  function extract(img, index, pose) {
    const graphics = sheet(extractSheetWidth, extractSheetHeight, true),
      column = index % extractIndexCycle;
    const borders = pose === poseStand ? [0, extractBordersItem2, extractBordersItem3, extractBordersItem4, extractBordersItem5] : [0, extractBordersItem2Value, extractBordersItem3Value, extractBordersItem4Value, extractBordersItem5];
    const left = Math.max(borders[column], column * extractColumnFactor),
      width = borders[column + 1] - left;
    graphics.drawImage(img, left + 1, 0, width - extractWidthOffset, extractDrawImageFourth, left + 1 - column * extractColumnFactor, 0, width - extractWidthOffset, extractDrawImageEighth);
    return graphics;
  }
  function segment(graphics, path) {
    const shape = new Path2D(path),
      layer = sheet(segmentSheetWidth, segmentSheetHeight);
    layer.clip(shape);
    layer.drawImage(graphics.canvas, 0, 0);
    return { path: shape, img: layer.canvas };
  }
  function erase(graphics, path) {
    graphics.save();
    graphics.globalCompositeOperation = globalCompositeOperationDestinationOut;
    graphics.fill(path);
    graphics.restore();
  }
  function fill(graphics, path, style) {
    graphics.fillStyle = style;
    graphics.fill(path);
  }
  function garment(graphics, pose, slot, agent, logo) {
    const data = graphics.getImageData(0, 0, garmentGetImageDataWidth, garmentGetImageDataHeight),
      px = data.data;
    const color = agent.fabric || Branding.color;
    const rgb = color.match(/[0-9a-f]{2}/gi).map((hex) => parseInt(hex, garmentParseIntRadix));
    const skin = tones[agent.avatar]
      .slice(1)
      .match(/../g)
      .map((hex) => parseInt(hex, garmentParseIntRadix));
    const lamp = slot === garmentSlot ? garmentLampWhenSlot : slot === garmentSlotValue ? garmentLampWhenSlotValue : garmentLampOtherwise;
    const stand = pose === poseStand;
    const hem = stand ? garmentHemWhenStand : garmentHemOtherwise;
    for (let offset = 0; offset < px.length; offset += garmentOffsetStep) {
      const pixelX = (offset >> garmentOffsetShift) % garmentCycle,
        pixelY = (offset / garmentOffsetDivisor) | 0;
      if (!px[offset + garmentOffsetOffset] || pixelY < (stand ? garmentPixelYLimitWhenStand : garmentPixelYLimitOtherwise) || pixelY > hem) continue;
      if (
        !stand &&
        (pixelX < garmentPixelXLimit ||
          (pixelY < garmentPixelYLimit && pixelX < Math.max(slot === garmentSlot2 ? garmentMaxArgument1WhenSlot : garmentMaxArgument1Otherwise, (slot === garmentSlot2 ? garmentOffsetWhenSlot : garmentOffsetOtherwise) - (pixelY - garmentPixelYOffset) * garmentFactor)) ||
          (pixelY > garmentPixelYLimitValue && (pixelX < garmentPixelXLimitValue || pixelX > garmentPixelXLimit2)) ||
          (pixelX > garmentPixelXLimit3 && pixelY < garmentPixelYLimit2))
      )
        continue;
      if (
        (stand && pixelY > garmentPixelYLimit3 && (pixelX > garmentPixelXLimit4 || pixelX < garmentPixelXLimit5)) ||
        (pixelY < (stand ? garmentPixelYLimitWhenStandValue : garmentPixelYLimitOtherwiseValue) && pixelX > faces[pose][slot][0] - garmentFacesOffset && pixelX < faces[pose][slot][0] + garmentFacesOffsetValue)
      )
        continue;
      const red = px[offset],
        green = px[offset + 1],
        blue = px[offset + garmentOffsetOffsetValue],
        luminance = garmentRedFactor * red + garmentGreenFactor * green + garmentBlueFactor * blue;
      if (stand && pixelY > garmentPixelYLimit4 && pixelX > garmentPixelXLimit5 && pixelX < garmentPixelXLimit4 && !(red > green * garmentGreenFactorValue && red > blue + garmentBlueOffset)) continue;
      if (((stand && slot === 0) || (!stand && slot === 0)) && pixelY < garmentPixelYLimit5 && pixelX > garmentPixelXLimit6 && red > blue + garmentBlueOffsetValue) continue;
      const isSkin =
        red > green * garmentGreenFactor2 &&
        green > blue * garmentBlueFactorValue &&
        red > blue + garmentBlueOffset2 &&
        pixelY > (stand ? garmentPixelYLimitWhenStand2 : garmentPixelYLimitOtherwise2) &&
        !(slot === 0 && pixelY < garmentPixelYLimit6 && pixelX > garmentPixelXLimit7);
      if (isSkin) {
        if (slot !== agent.avatar) for (let channel = 0; channel < garmentChannelLimit; channel++) px[offset + channel] = (skin[channel] * luminance) / garmentDivisor;
      } else if (
        !(pose === poseCoffee && pixelY < garmentPixelYLimit7 && pixelX > garmentPixelXLimit8 && luminance > garmentLuminanceLimit && Math.abs(red - blue) < garmentAbsLimit) &&
        !(pixelX < garmentPixelXLimit9 && pixelY < garmentPixelYLimit2 && Math.abs(red - blue) < garmentAbsLimitValue && slot !== garmentSlot)
      ) {
        const brightness = luminance / lamp;
        for (let channel = 0; channel < garmentChannelLimit; channel++)
          px[offset + channel] = Math.min(
            garmentMinArgument1,
            (rgb[channel] * garmentRgbFactor + garmentOffset) * Math.min(brightness, garmentMinArgument2) +
              Math.max(0, brightness - 1) * garmentMaxFactor +
              Math.max(0, 1 - brightness) * [garmentValueItem1, garmentValueItem2, garmentValueItem3][channel],
          );
      }
    }
    graphics.putImageData(data, 0, 0);
    if (agent.outfit === outfitBranded && logo?.naturalWidth) {
      const [printX, printY] = stand
        ? [slot === garmentSlot ? garmentItem1WhenSlot : slot === garmentSlot2 ? garmentItem1WhenSlotValue : garmentItem1Otherwise, garmentItem2]
        : pose === poseCoffee
          ? [slot === garmentSlot2 ? garmentItem1WhenSlot2 : garmentItem1OtherwiseValue, garmentItem2Value]
          : [slot === garmentSlot2 ? garmentItem1WhenSlot3 : garmentItem1Otherwise2, garmentItem22];
      graphics.save();
      graphics.translate(printX, printY);
      graphics.rotate(-garmentRotateAngle);
      graphics.shadowBlur = garmentShadowBlur;
      graphics.shadowColor = "#070916ce";
      graphics.fillStyle = "#141625d8";
      graphics.beginPath();
      graphics.roundRect(-garmentRoundRectLeft, -garmentRoundRectTop, garmentRoundRectWidth, garmentRoundRectHeight, garmentRoundRectRadius);
      graphics.fill();
      graphics.shadowBlur = 0;
      const size = garmentMaxNumerator / Math.max(logo.naturalWidth, logo.naturalHeight),
        printWidth = logo.naturalWidth * size,
        printHeight = logo.naturalHeight * size;
      if (agent.desk && agent.desk % garmentDeskCycle === 0) graphics.scale(-1, 1);
      graphics.drawImage(logo, -printWidth / garmentPrintWidthDivisor, -printHeight / garmentPrintHeightDivisor, printWidth, printHeight);
      graphics.restore();
    }
  }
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
  function make(agent, pose, atlases, logo) {
    const id = agent.avatar,
      custom = [outfitHoodie, outfitBranded].includes(agent.outfit);
    const slot = custom ? (agent.gender === genderMan ? makeSlotWhenGender : id === makeId ? makeSlotWhenId : 0) : id;
    const standing = pose === poseStand,
      coffee = pose === poseCoffee;
    const body = extract(atlases[slot >> makeSlotShift], slot, pose);
    const [nx, ny] = faces[pose][slot],
      [fx, fy, mx, my, ex, ey] = faces[pose][id];
    const headSource = id === slot ? body : extract(atlases[id >> makeIdShift], id, pose);
    const headMask =
      "M0 0H236V" +
      (fy - makeFyOffset) +
      textH +
      (fx + makeFxOffset) +
      textL +
      (fx + makeFxOffsetValue) +
      " " +
      (fy + makeFyOffsetValue) +
      textL +
      (fx - makeFxOffset2) +
      " " +
      (fy + makeFyOffset2) +
      textL +
      (fx - makeFxOffset3) +
      " " +
      (fy - makeFyOffset3) +
      textH0Z;
    const head = segment(headSource, headMask);
    if (!standing) {
      const hc = head.img.getContext(contextKind2d);
      hc.clearRect(0, makeClearRectTop, id === 0 || id === makeIdValue ? makeClearRectWidthWhenSo : makeClearRectWidthOtherwise, makeClearRectHeight);
      if (coffee && (id === makeId2 || id === makeId)) {
        hc.clearRect(id === makeId2 ? makeClearRectLeftWhenId : makeClearRectLeftOtherwise, id === makeId2 ? makeClearRectTopWhenId : makeClearRectTopOtherwise, makeClearRectWidth, makeClearRectHeightValue);
        if (slot !== id) hc.clearRect(makeClearRectLeft, makeClearRectTopValue, makeClearRectWidthValue, makeClearRectHeight2);
      }
    }
    erase(
      body,
      new Path2D(
        "M0 0H240V" +
          (ny - makeNyOffset) +
          textH +
          (nx + makeNxOffset) +
          textL +
          (nx + makeNxOffsetValue) +
          " " +
          ny +
          textH +
          (nx - makeNxOffset2) +
          textL +
          (nx - makeNxOffset3) +
          " " +
          (ny - makeNyOffsetValue) +
          textH0Z,
      ),
    );
    if (custom) garment(body, pose, slot, agent, logo);
    const arms = [];
    function link(hingeX, hingeY, path, under) {
      const sprite = segment(body, path);
      erase(body, sprite.path);
      if (under && coffee && atlases.shirts) {
        body.save();
        body.clip(sprite.path);
        body.drawImage(atlases.shirts[slot >> linkSlotShift], (slot % linkSlotCycle) * linkFactor + 1, 0, linkDrawImageThird, linkDrawImageFourth, 1, 0, linkDrawImageSeventh, linkDrawImageEighth);
        body.restore();
      } else if (under) {
        body.save();
        body.clip(sprite.path);
        const tint = custom
          ? agent.fabric || Branding.color
          : ["#926998", "#1f3032", "#26314a", "#984925", "#25252a", "#ba7421", "#183eac", "#575747"][slot];
        const grad = body.createLinearGradient(hingeX, hingeY - linkHingeYOffset, hingeX + linkHingeXOffset, hingeY - linkHingeYOffsetValue);
        grad.addColorStop(0, tint);
        grad.addColorStop(linkAddColorStopPosition, tint);
        grad.addColorStop(1, "#17171a");
        fill(body, new Path2D(under), grad);
        body.globalAlpha = linkGlobalAlpha;
        fill(body, new Path2D(under), "#12101a");
        body.restore();
      }
      arms.push({ x: hingeX, y: hingeY, img: sprite.img });
    }
    if (standing) {
      const [anchorX, anchorY, variant] = speakers[slot];
      const edge = [makeValueItem1, makeValueItem2, makeValueItem3, makeValueItem4, makeValueItem5, makeValueItem6, makeValueItem7, makeValueItem8][slot];
      link(anchorX, anchorY, variant, "M45 100H" + edge + textV200H45Z);
    } else if (coffee) {
      const [mugX, mugY, , , mugPath] = mugs[slot];
      link(mugX, mugY, mugPath, "M20 108L139 81L165 214H30Z");
    } else {
      link(makeLinkName, makeLinkLabel, "M53 201L93 201L130 194L163 199L162 228L121 225L87 228L57 231Z", "M49 185H167V230H49Z");
      link(makeLinkNameValue, makeLinkLabelValue, "M158 198L169 184L189 184L219 195V223L179 220L164 214Z", "M155 175H182V210H155Z");
    }
    return {
      body: body.canvas,
      head: head.img,
      arms,
      id,
      k: slot,
      pose,
      nx,
      ny,
      fx,
      fy,
      mx,
      my,
      ex,
      ey,
      seed: agent.id * makeIdFactor,
      working: active(agent),
      review: agent.status === statusReview,
    };
  }
  function mouth(graphics, rig, openness, blink) {
    if (blink) {
      graphics.lineWidth = mouthLineWidth;
      graphics.lineCap = lineCapRound;
      graphics.strokeStyle = tones[rig.id];
      graphics.beginPath();
      graphics.moveTo(rig.ex - mouthExOffset, rig.ey);
      graphics.lineTo(rig.ex + mouthExOffset, rig.ey);
      graphics.stroke();
      graphics.lineWidth = mouthLineWidthValue;
      graphics.strokeStyle = "#47332e";
      graphics.stroke();
    }
    if (openness <= mouthOpennessLimit) return;
    graphics.save();
    graphics.translate(rig.mx, rig.my);
    graphics.rotate(-mouthRotateAngle);
    const mouthWidth = rig.pose === poseStand ? mouthMouthWidthWhenPose : mouthMouthWidthOtherwise;
    graphics.fillStyle = "#51282b";
    graphics.beginPath();
    graphics.ellipse(0, 1, mouthWidth, 1 + mouthOpennessFactor * openness, 0, 0, mouthPIFactor * PI);
    graphics.fill();
    graphics.fillStyle = "#f4e6da";
    graphics.fillRect(-mouthWidth * mouthMouthWidthFactor, mouthOffset - openness * mouthOpennessFactorValue, mouthMouthWidthFactorValue * mouthWidth, mouthOffsetValue + openness * mouthOpennessFactor2);
    graphics.fillStyle = "#ce7a73";
    graphics.fillRect(-mouthWidth * mouthMouthWidthFactor2, mouthOffset2 + mouthOpennessFactor3 * openness, mouthWidth * mouthMouthWidthFactor3, openness);
    graphics.restore();
  }
  function keys(rig, time) {
    const phase = (time * keysTimeFactor + rig.seed * keysSeedFactor) % keysCycle;
    return rig.working ? smooth((keysPhaseOffset - phase) * keysFactor) * smooth(phase * keysPhaseFactor) : 0;
  }
  function paint(graphics, rig, time, speaking, beat, onlyHands = false) {
    const { k: slot, nx, ny, seed } = rig,
      standing = rig.pose === poseStand,
      coffee = rig.pose === poseCoffee;
    const clock = time + seed,
      desk = !standing && !coffee,
      press = keys(rig, time);
    const energy = speaking ? pulse(beat, paintPulseUp, paintPulseHold, paintPulseDown) : 0;
    const nod = pulse((clock * paintClockFactor) % paintCycle, paintPulseUpValue, paintPulseHoldValue, paintPulseDownValue);
    const read = desk ? (rig.working ? 1 - press : paintPulseFactorOtherwise) * pulse(clock % paintClockCycle, paintPulseUp2, 1, paintPulseDown2) : 0;
    const speech = energy * Math.max(0, sin(beat * paintBeatFactor) + sin(beat * paintBeatFactorValue) * paintSinFactor);
    const sipTime = (clock * paintClockFactorValue) % paintCycleValue;
    const sip = coffee && !speaking ? pulse(sipTime, paintPulseUp3, paintPulseHold2, paintPulseDown3) : 0;
    const lean =
      paintSinFactorValue * sin(clock * paintClockFactor2) +
      energy * (paintOffset + paintSinFactor2 * sin(beat * paintBeatFactor2)) +
      paintPressFactor * press +
      paintReadFactor * read +
      paintSipFactor * sip;
    const split = standing ? paintSplitWhenStanding : paintSplitOtherwise;
    const breath = paintSinFactor3 * sin(clock * paintClockFactor3);
    graphics.save();
    if (!onlyHands) graphics.drawImage(rig.body, 0, split - paintSplitOffset, paintDrawImageThird, paintSplitOffsetValue - split, 0, split - paintSplitOffset, paintDrawImageSeventh, paintSplitOffset2 - split);
    graphics.translate(0, breath);
    pivot(graphics, paintPivotPivotX, split, lean);
    if (!onlyHands) {
      graphics.drawImage(rig.body, 0, 0, paintDrawImageThird, split, 0, 0, paintDrawImageSeventh, split);
      graphics.save();
      graphics.translate(nx - rig.fx, ny - rig.fy);
      const tilt =
        paintSinFactor4 * sin(clock * paintClockFactor4) +
        paintNodFactor * nod +
        energy * (paintSinFactor5 * sin(beat * paintBeatFactor3) - paintOffsetValue) -
        paintReadFactorValue * read -
        paintSipFactorValue * sip;
      pivot(graphics, rig.fx, rig.fy, tilt);
      graphics.drawImage(rig.head, 0, 0);
      mouth(graphics, rig, speech, (clock * paintClockFactor5) % paintCycle2 < paintLimit);
      graphics.restore();
    }
    rig.arms.forEach(({ img, x: armX, y: armY }, armIndex) => {
      graphics.save();
      if (standing) {
        const talk = Math.sin(beat * paintBeatFactor4) * paintSinFactor6 - paintOffset2;
        const scale = [1, paintValueItem2, paintValueItem3, paintValueItem4, 1, paintValueItem6, paintValueItem7, paintValueItem8][slot];
        const gesture = scale * (paintSinFactor7 * sin(clock * paintClockFactor6) + energy * talk);
        graphics.translate(energy * scale * paintFactor, energy * scale * -paintFactorValue);
        pivot(graphics, armX, armY, gesture);
      } else if (coffee) {
        const [, , cx, cy] = mugs[slot],
          isHigh = cy < paintCyLimit;
        const lift = isHigh ? (sip - 1) * paintFactor2 : sip;
        const angle = -paintLiftFactor * lift + paintSinFactor8 * sin(clock * paintClockFactor7) + paintEnergyFactor * energy * sin(beat * paintBeatFactor2);
        const [px, py] = point(armX, armY, angle, cx - armX, cy - armY);
        const dx = (isHigh ? -paintLiftFactorWhenIsHigh : rig.mx + nx - rig.fx + paintOffset3 - cx) * lift;
        const dy = (isHigh ? -paintLiftFactorWhenIsHighValue : rig.my + ny - rig.fy + paintOffset4 - cy) * lift;
        const tx = dx + (cx - px) * Math.abs(lift),
          ty = dy + (cy - py) * Math.abs(lift);
        if (!isHigh) {
          const [wx, wy] = point(armX, armY, angle, cx - paintCxOffset - armX, cy + paintCyOffset - armY);
          const [elx, ely] = [armX + tx * paintTxFactor, armY + ty * paintTyFactor];
          const line = (color, width, fromX, fromY, toX, toY) => {
            graphics.beginPath();
            graphics.moveTo(fromX, fromY);
            graphics.lineTo(toX, toY);
            graphics.lineWidth = width;
            graphics.strokeStyle = color;
            graphics.lineCap = lineCapRound;
            graphics.stroke();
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
          ][slot];
          line(sleeve, paintLineWidth, armX - paintArmXOffset, armY - paintArmYOffset, elx, ely);
          line("#392320", paintLineWidthValue, elx, ely, wx + tx, wy + ty);
          const skin = graphics.createLinearGradient(elx - paintElxOffset, ely - paintElyOffset, elx + paintElxOffsetValue, ely + paintElyOffsetValue);
          skin.addColorStop(0, tones[rig.id]);
          skin.addColorStop(paintAddColorStopPosition, tones[rig.id]);
          skin.addColorStop(1, "#744437");
          line(skin, paintLineWidth2, elx, ely, wx + tx, wy + ty);
        }
        graphics.translate(tx, ty);
        pivot(graphics, armX, armY, angle);
        graphics.drawImage(img, 0, 0);
        graphics.globalAlpha = paintFactor3 * (1 - sip);
        graphics.lineWidth = paintLineWidth3;
        graphics.strokeStyle = "#fff6e2";
        graphics.beginPath();
        graphics.moveTo(cx, cy - paintCyOffsetValue);
        graphics.bezierCurveTo(cx - paintCxOffsetValue + paintSinFactor9 * sin(clock * paintClockFactor8), cy - paintCyOffset2, cx + paintCxOffset2 + paintSinFactor10 * sin(clock * paintClockFactor9), cy - paintCyOffset3, cx - paintCxOffset3, cy - paintCyOffset4);
        graphics.stroke();
        graphics.restore();
        return;
      } else {
        const tick = paintPIFactor * PI * (time * (armIndex ? paintTimeFactorWhenArmIndex : paintTimeFactorOtherwise) + seed + armIndex * paintArmIndexFactor) + paintSinFactor11 * sin(paintClockFactor10 * clock);
        const down = (1 + sin(tick)) * paintFactor4;
        const reach = armIndex ? paintReachWhenArmIndex : paintReachOtherwise;
        const strike = press * (down * paintDownFactor - paintOffset3);
        graphics.translate(press * (paintSinFactor12 * sin(paintClockFactor11 * clock + armIndex * paintArmIndexFactorValue) + paintCosFactor * cos(tick)), -breath - (armX - paintArmXOffsetValue) * lean);
        pivot(graphics, armX, armY, strike / reach - lean);
      }
      graphics.drawImage(img, 0, 0);
      graphics.restore();
    });
    graphics.restore();
  }
  return { make, paint, active, keys };
})();
