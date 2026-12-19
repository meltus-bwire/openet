"use strict";
const Interior = (() => {
  let revision,
    rooms = new Map();
  function plate(base, view, brand, logo, width = plateWidthDefault) {
    const canvas = document.createElement(tagCanvas);
    canvas.width = width;
    canvas.height = width / plateWidthDivisor;
    const graphics = canvas.getContext(contextKind2d, { alpha: false });
    graphics.scale(width / plateWidthDivisorValue, width / plateWidthDivisor2);
    graphics.drawImage(base, 0, 0, plateDrawImageThird, plateDrawImageFourth);
    const { color, finish } = brand;
    const glass = finish === finishGraphite ? "#343947" : color;
    function material(path, paint, amount, blend = blendColor) {
      graphics.save();
      graphics.globalCompositeOperation = blend;
      graphics.globalAlpha = amount;
      graphics.fillStyle = paint;
      graphics.fill(new Path2D(path), argument2Evenodd);
      graphics.restore();
    }
    function lit(left, top, width, height, strength) {
      graphics.save();
      graphics.translate(left, top);
      graphics.scale(width, height);
      graphics.globalCompositeOperation = globalCompositeOperationScreen;
      const light = graphics.createRadialGradient(0, 0, 0, 0, 0, 1);
      light.addColorStop(0, color);
      light.addColorStop(1, color + color00);
      graphics.globalAlpha = strength;
      graphics.fillStyle = light;
      graphics.fillRect(-1, -1, litFillRectWidth, litFillRectHeight);
      graphics.restore();
    }
    function strip(path, weight) {
      graphics.save();
      graphics.strokeStyle = graphics.shadowColor = color;
      graphics.shadowBlur = weight * stripWeightFactor;
      graphics.lineCap = lineCapRound;
      graphics.lineWidth = weight;
      graphics.stroke(new Path2D(path));
      graphics.strokeStyle = "rgba(255,255,255,0.65)";
      graphics.lineWidth = weight * stripWeightFactorValue;
      graphics.stroke(new Path2D(path));
      graphics.restore();
    }
    function wall(path) {
      if (finish === finishOak) return;
      material(path, glass, wallMaterialAmount);
      material(path, glass, finish === finishGraphite ? wallMaterialAmountWhenFinish : wallMaterialAmountOtherwise, blendMultiply);
    }
    function stamp(centerX, centerY, size, tilt = 0) {
      if (!logo?.naturalWidth) return;
      const scale = size / Math.max(logo.naturalWidth, logo.naturalHeight);
      graphics.save();
      graphics.translate(centerX, centerY);
      graphics.transform(1, tilt, -tilt * stampTiltFactor, stampTransformArgument4, 0, 0);
      graphics.shadowBlur = stampShadowBlur;
      graphics.shadowColor = "#0009";
      graphics.drawImage(
        logo,
        (-logo.naturalWidth * scale) / stampDivisor,
        (-logo.naturalHeight * scale) / stampDivisor,
        logo.naturalWidth * scale,
        logo.naturalHeight * scale,
      );
      graphics.restore();
    }
    if (view === viewStudio) {
      wall(
        "M567 0H1033L1016 229H964V210H944V226H929L918 213H861L822 205V226H781L778 205L733 216V226H663V194L685 163L610 155L606 218H634V226H584Z",
      );
      lit(plateLitLeft, plateLitTop, plateLitWidth, plateLitHeight, plateLitStrength);
      lit(plateLitLeft, plateLitTopValue, plateLitWidthValue, plateLitHeightValue, plateLitStrengthValue);
      strip("M569 0L585 228M1031 0L1015 228M593 228H632M664 228H732M781 228H819M965 228H1004", plateStripWeight);
      for (const side of [1, -1]) {
        graphics.save();
        if (side < 0) {
          graphics.translate(plateTranslateX, 0);
          graphics.scale(-1, 1);
        }
        strip("M509 472L544 459M582 445L614 433M659 393V412M645 287L669 280M701 273L726 265M762 238V254", plateStripWeightValue);
        material(
          "M348 539L399 521L410 536L487 509L492 524L532 510L547 527L446 565L445 535L356 552ZM522 338L555 328L564 335L529 339Z",
          color,
          plateMaterialAmount,
        );
        graphics.fillStyle = "#241e23";
        graphics.fillRect(plateFillRectLeft, plateFillRectTop, plateFillRectWidth, plateFillRectHeight);
        graphics.fillRect(plateFillRectLeftValue, plateFillRectTopValue, plateFillRectWidthValue, plateFillRectHeight);
        graphics.restore();
        stamp(plateOffset - side * plateSideFactor, plateStampCenterY, plateStampSize, -side * plateSideFactorValue);
        stamp(plateOffset - side * plateSideFactor2, plateStampCenterYValue, plateStampSizeValue, -side * plateSideFactor3);
      }
    } else if (view === viewHuddle) {
      graphics.scale(plateNumerator / plateDivisor, plateNumerator / plateDivisor);
      wall(
        "M410 0H990L982 372H914V336H887V370H869L866 350H769V370H520L525 337L547 286L536 269L452 269L440 340L480 354V370H418Z",
      );
      lit(plateLitLeftValue, plateLitTop2, plateLitWidth2, plateLitHeight2, plateLitStrength2);
      lit(plateLitLeft2, plateLitTop3, plateLitWidth3, plateLitHeight3, plateLitStrength3);
      strip("M410 0L418 379M989 0L980 379M434 373H479M521 373H769M870 373H886M916 373H968", plateStripWeight2);
      strip("M411 510H987", plateStripWeight3);
    } else {
      wall(
        "M0 0H960L952 196L638 189L630 193L634 294L369 323L370 229L341 216L337 87L265 70L216 101L161 79L133 92L58 123L81 191L159 196L177 254L6 306L0 305Z",
      );
      material("M960 0H1600V294L1525 364L1451 376L1491 150L1219 144L1187 210L955 196Z", color, plateMaterialAmountValue);
      material(
        "M157 696L280 597L488 581L499 528L817 547L800 588L889 597L873 752Z M273 654L303 625L337 623L350 638L315 688L273 684Z M350 696L410 626L694 652L670 721Z",
        color,
        plateMaterialAmount2,
      );
      lit(plateLitLeft3, plateLitTop4, plateLitWidth4, plateLitHeight4, plateLitStrength4);
      strip("M0 40L985 37", plateStripWeight4);
      strip("M161 696L872 753", plateStripWeight3);
      stamp(plateStampCenterX, plateStampCenterY2, plateStampSize2, -plateStampTilt);
      graphics.save();
      graphics.translate(plateTranslateXValue, plateTranslateY);
      graphics.shadowColor = color;
      graphics.shadowBlur = plateShadowBlur;
      graphics.font = "760 39px Geist, sans-serif";
      graphics.textBaseline = textBaselineMiddle;
      graphics.fillStyle = "#fff";
      const nameWidth = Math.min(plateMinArgument1, graphics.measureText(brand.name).width);
      stamp(-nameWidth / plateNameWidthDivisor - plateOffsetValue, 0, plateStampSize3);
      graphics.fillText(brand.name, -nameWidth / plateNameWidthDivisor, 0, plateFillTextMaximumWidth);
      graphics.restore();
    }
    return canvas;
  }
  function room(base, view) {
    if (revision !== state.brandID) {
      rooms.clear();
      revision = state.brandID;
    }
    if (!rooms.has(view))
      rooms.set(view, plate(base, view, Branding.theme, document.getElementById(argument1WallLogo)));
    return rooms.get(view);
  }
  return { room, plate };
})();
