import type { Material, Paint, Tone } from "../paint";
import type { Body, Hat, Person } from "./figures";

/** A mortal drawn on the device grid: real proportions (a head about a seventh of the height), shoulders that slope,
 *  arms bent at the elbow with hands, legs that taper to the ankle and feet, clothes with collar, buttons, belt and
 *  folds, and a face with brows, eyes, nose, mouth and ear. The figure turns three quarters towards `face`: the
 *  arm on the far side is drawn behind the body, the ear shows on the back of the head. Light comes from the left.
 *  Positions are in scene pixels; fractions reach the half pixels of the device grid. */

type Pt = readonly [number, number];
type OldHat = (p: Paint, kind: Hat, x: number, hcy: number, hr: number, h: number, f: number) => void;

/** A limb from `a` to `b`, `wa` wide at a and `wb` at b, with a rounded end. */
function limb(p: Paint, a: Pt, b: Pt, wa: number, wb: number, m: Material, tone: Tone | "cyl" = "cyl") {
  const dx = b[0] - a[0];
  const dy = b[1] - a[1];
  const l = Math.hypot(dx, dy) || 1;
  const nx = -dy / l;
  const ny = dx / l;
  p.poly([
    [a[0] + (nx * wa) / 2, a[1] + (ny * wa) / 2], [b[0] + (nx * wb) / 2, b[1] + (ny * wb) / 2],
    [b[0] - (nx * wb) / 2, b[1] - (ny * wb) / 2], [a[0] - (nx * wa) / 2, a[1] - (ny * wa) / 2],
  ], m, tone);
  p.ell(b[0], b[1], wb / 2, wb / 2, m, tone === "cyl" ? 1 : tone);
}

/** Every second device pixel of a line: a soft fold or a ring on a hat. */
function stitch(p: Paint, x0: number, y0: number, x1: number, y1: number, m: Material, tone: Tone) {
  const s = p.scale;
  const n = Math.max(1, Math.ceil(Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0)) * s));
  for (let i = 0; i <= n; i += 2) p.fine(x0 + ((x1 - x0) * i) / n, y0 + ((y1 - y0) * i) / n, m, tone);
}

export function realPerson(p: Paint, x: number, feet: number, o: Person, oldHat: OldHat): Body {
  const h = o.h;
  const f = o.face ?? 1;
  const skin = o.skin ?? "skin";
  const hairM = o.hairColour ?? "hair";
  const flat = skin === "ink";
  const child = h < 28;
  const elder = hairM === "silver";
  const detail = h >= 30 && !flat;
  const Y = (k: number) => feet - k * h;

  // Landmarks, from the feet up.
  const hh = h * (child ? 0.185 : 0.138);
  const stoop = elder ? f * h * 0.025 : 0;
  const crown = feet - h + (elder ? h * 0.015 : 0);
  const hx = x + stoop * 1.6;
  const rx = hh * 0.39;
  const ry = hh * 0.5;
  const hcy = crown + ry;
  const chin = hcy + ry;
  const shoulderY = Y(child ? 0.775 : 0.805) + (elder ? h * 0.01 : 0);
  const sw = h * (child ? 0.25 : o.slim ? 0.225 : 0.255);
  const waistY = Y(0.6);
  const hip = Y(0.49);
  const waistHalf = h * (o.slim ? 0.068 : 0.083);
  const long = !!o.long;
  const hemY = long ? Y(child ? 0.3 : 0.2) : Y(0.41);
  const hemHalf = h * (long ? 0.118 : 0.098);
  const skirted = !!o.skirt || (!!o.slim && long);
  const barefoot = o.feet === "skin";

  // ---- the far arm, behind the body (on the side the figure turns to)
  const armW = h * (child ? 0.06 : 0.058);
  const shoulder = (side: number): Pt => [x + side * (sw / 2 - armW * 0.5) + (side === f ? stoop : 0), shoulderY + h * 0.022];
  const restArm = (side: number) => {
    const s = shoulder(side);
    const elbow: Pt = [x + side * (sw / 2 + h * 0.004) + stoop, Y(0.615)];
    const wrist: Pt = [x + side * (sw / 2 - h * 0.012) + f * h * 0.014 + stoop, Y(0.47)];
    return { s, elbow, wrist };
  };
  const hands: Record<number, Pt> = {};
  const drawArm = (side: number, far: boolean) => {
    const rest = restArm(side);
    const s = rest.s;
    let { elbow, wrist } = rest;
    if (o.arm === "up" && side === 1) {
      elbow = [s[0] + h * 0.06, s[1] - h * 0.1];
      wrist = [s[0] + h * 0.085, s[1] - h * 0.24];
    }
    if (o.umbrella && side === 1) {
      elbow = [s[0] + h * 0.02, Y(0.63)];
      wrist = [s[0] + h * 0.045, Y(0.71)];
    }
    if (o.arm === "forward" && side === -f) {
      elbow = [s[0] + f * h * 0.05, s[1] + h * 0.13];
      wrist = [s[0] + f * h * 0.17, s[1] + h * 0.16];
    }
    const sleeve = o.top;
    limb(p, s, elbow, armW * 1.1, armW * 0.92, sleeve, far ? 0 : "cyl");
    const cuff: Pt = [elbow[0] + (wrist[0] - elbow[0]) * 0.82, elbow[1] + (wrist[1] - elbow[1]) * 0.82];
    limb(p, elbow, cuff, armW * 0.92, armW * 0.86, sleeve, far ? 0 : "cyl");
    if (detail) stitch(p, cuff[0] - armW * 0.45, cuff[1], cuff[0] + armW * 0.45, cuff[1], sleeve, 3);
    limb(p, cuff, wrist, armW * 0.55, armW * 0.5, skin, far ? 0 : 1);
    // the hand: a palm with the thumb towards the front
    const handC: Pt = [wrist[0], wrist[1] + h * 0.022];
    p.ell(handC[0], handC[1], h * 0.021, h * 0.03, skin, far ? 0 : "sph");
    if (detail) {
      p.fine(handC[0] + f * h * 0.022, handC[1] - h * 0.012, skin, far ? 0 : 1);
      p.fine(handC[0] - h * 0.006, handC[1] + h * 0.022, skin, 0);
    }
    hands[side] = handC;
  };
  drawArm(f, true);

  // ---- long hair falls behind the back
  if (o.hair === "long" && !flat) {
    p.poly([[hx - rx * 1.05, hcy - ry * 0.2], [hx + rx * 0.6, hcy - ry * 0.2], [x + sw * 0.3, shoulderY + h * 0.14],
      [x - sw * 0.42, shoulderY + h * 0.15]], hairM, 0);
  }

  // ---- legs, trousers and feet
  const ankleY = feet - h * 0.045;
  const kneeY = Y(0.27);
  const legW = h * (child ? 0.075 : 0.072);
  const gap = h * 0.012;
  const ankles: number[] = [];
  for (const side of [-1, 1]) {
    const inner = x + side * gap;
    const outerTop = x + side * (gap + legW * 1.25);
    const outerKnee = x + side * (gap + legW * 1.05);
    const outerAnkle = x + side * (gap + legW * 0.95);
    const ankle = x + side * (gap + legW * 0.48);
    ankles.push(ankle);
    if (skirted) continue;
    const cuffY = barefoot ? Y(0.17) : child ? Y(0.2) : ankleY;
    p.poly([[inner, hip - h * 0.02], [outerTop, hip - h * 0.02], [outerKnee, kneeY], [outerAnkle, cuffY], [x + side * gap * 1.3, cuffY],
      [x + side * gap * 1.2, kneeY]], o.bottom, side < 0 ? "cyl" : 0);
    if (detail) stitch(p, x + side * (gap + legW * 0.55), hip + h * 0.02, x + side * (gap + legW * 0.5), cuffY - 1, o.bottom, side < 0 ? 0 : 3);
    if (cuffY < ankleY - 0.5) {
      // rolled up: a cuff, then the bare calf
      p.poly([[x + side * gap * 1.2, cuffY - h * 0.015], [outerAnkle + side * 0.4, cuffY - h * 0.015], [outerAnkle + side * 0.4, cuffY + h * 0.012],
        [x + side * gap * 1.2, cuffY + h * 0.012]], o.bottom, side < 0 ? 2 : 1);
      p.poly([[x + side * gap * 1.6, cuffY], [x + side * (gap + legW * 0.9), cuffY], [x + side * (gap + legW * 0.75), ankleY],
        [x + side * (gap + legW * 0.2), ankleY]], skin, side < 0 ? 1 : 0);
    }
  }
  if (skirted) {
    const skirt = o.skirt ?? o.bottom;
    p.poly([[x - waistHalf, waistY], [x + waistHalf, waistY], [x + h * 0.11, ankleY], [x - h * 0.11, ankleY]], skirt, "cyl");
    if (detail) for (const k of [-0.5, 0, 0.45]) stitch(p, x + k * waistHalf, hip, x + k * h * 0.1, ankleY - 0.5, skirt, k < 0 ? 2 : 3);
  }
  const shoe: Material = o.feet ?? "hair";
  for (const ankle of ankles) {
    const toe = ankle + f * h * 0.062;
    p.poly([[ankle - h * 0.022, ankleY - h * 0.012], [ankle + h * 0.022, ankleY - h * 0.012], [toe, feet - h * 0.01], [toe, feet],
      [ankle - h * 0.03, feet]], shoe, barefoot ? 1 : "cyl");
    if (barefoot && detail) p.hair(ankle - h * 0.03, feet - 0.25, toe, feet - 0.25, skin, 0);
  }

  // ---- the torso: sloping shoulders, a waist, a hem; a long tunic splits at the front
  const neckHalf = h * 0.03;
  const torso: Pt[] = [
    [x - sw / 2, shoulderY + h * 0.03], [x - sw / 2 + h * 0.045, shoulderY], [hx - neckHalf, shoulderY - h * 0.014],
    [hx + neckHalf, shoulderY - h * 0.014], [x + sw / 2 - h * 0.045, shoulderY], [x + sw / 2, shoulderY + h * 0.03],
    [x + sw / 2 - h * 0.018, Y(0.67)], [x + waistHalf, waistY], [x + hemHalf, hemY], [x - hemHalf, hemY], [x - waistHalf, waistY],
    [x - sw / 2 + h * 0.018, Y(0.67)],
  ];
  p.poly(torso, o.top, "cyl");
  if (long && detail) {
    // the front panels part below the belt
    p.poly([[x + f * h * 0.015, waistY + h * 0.03], [x + f * h * 0.015 + h * 0.02, hemY], [x + f * h * 0.015 - h * 0.02, hemY]], o.skirt ?? o.bottom, 0);
  }
  if (detail) {
    // collar, placket and buttons on a buttoned shirt; folds that pull from the armpit to the waist
    const nx = hx + f * h * 0.004;
    p.hair(nx - neckHalf, shoulderY - h * 0.01, nx, shoulderY + h * 0.03, o.top, 3);
    p.hair(nx + neckHalf, shoulderY - h * 0.01, nx, shoulderY + h * 0.03, o.top, 3);
    if (!long || !o.slim) {
      p.hair(nx + f * h * 0.012, shoulderY + h * 0.03, x + f * h * 0.02, hemY - 0.5, o.top, 0);
      for (let y = shoulderY + h * 0.06; y < hemY - 1; y += h * 0.065) p.fine(x + f * h * 0.032, y, o.top, 2);
    }
    if (o.slim && long && !o.drape) {
      // the yếm (or the inner layer) shows in the open collar
      p.poly([[nx - neckHalf * 0.8, shoulderY], [nx + neckHalf * 0.8, shoulderY], [nx, shoulderY + h * 0.06]], o.belt === "red" ? "red" : "cloth3", 1);
    }
    stitch(p, x - f * sw * 0.32, Y(0.75), x - f * waistHalf * 0.4, waistY - h * 0.01, o.top, 0);
    stitch(p, x + f * sw * 0.35, Y(0.73), x + f * waistHalf * 0.8, waistY - h * 0.03, o.top, 3);
    stitch(p, x - waistHalf * 0.2, waistY + h * 0.04, x - hemHalf * 0.5, hemY - 0.5, o.top, 0);
  }
  if (o.belt) {
    const by = waistY - h * 0.012;
    p.poly([[x - waistHalf - 0.3, by], [x + waistHalf + 0.3, by], [x + waistHalf + 0.4, by + h * 0.032], [x - waistHalf - 0.4, by + h * 0.032]], o.belt, "cyl");
    if (detail) {
      // the knot and its two hanging ends, on the back hip
      const kx = x - f * waistHalf * 0.8;
      p.ell(kx, by + h * 0.016, h * 0.014, h * 0.014, o.belt, 2);
      p.poly([[kx - 0.4, by + h * 0.03], [kx + 0.5, by + h * 0.03], [kx - f * 0.6 + 0.4, by + h * 0.13], [kx - f * 0.6 - 0.5, by + h * 0.12]], o.belt, 0);
    }
  }
  if (o.drape) p.poly([[x - f * sw / 2, shoulderY], [x - f * (sw / 2 - h * 0.07), shoulderY], [x + f * hemHalf, hemY], [x + f * (hemHalf - h * 0.07), hemY]], o.drape, "cyl");

  // ---- the near arm, in front of the body
  drawArm(-f, false);

  // ---- neck and head
  p.poly([[hx - h * 0.022, hcy + ry * 0.5], [hx + h * 0.022, hcy + ry * 0.5], [hx + h * 0.026, shoulderY + h * 0.005],
    [hx - h * 0.026, shoulderY + h * 0.005]], skin, 0);
  const head: Pt[] = [];
  for (let i = 0; i < 28; i++) {
    const a = (i / 28) * Math.PI * 2;
    const s = Math.sin(a);
    const narrow = s > 0 ? 1 - 0.26 * s * s : 1;
    head.push([hx + Math.cos(a) * rx * narrow + (s > 0 ? f * 0.12 * s * rx : 0), hcy + s * ry]);
  }
  p.poly(head, skin, "sph");
  const ear: Pt = [hx - f * rx * 0.8, hcy + ry * 0.05];
  p.ell(ear[0], ear[1], rx * 0.22, ry * 0.24, skin, 1);
  if (!flat) p.fine(ear[0], ear[1], skin, 0);
  // the jaw throws a shadow on the neck
  if (!flat) p.hair(hx - h * 0.018, chin + 0.3, hx + h * 0.02, chin + 0.3, skin, 3);

  // hair
  const hairCap = () => {
    p.ell(hx - f * rx * 0.12, hcy - ry * 0.34, rx * 1.14, ry * 0.86, hairM, "sph", "top");
    if (o.slim) p.ell(hx - f * rx * 0.2, hcy - ry * 0.1, rx * 1.2, ry * 0.9, hairM, 1, "top");
    p.poly([[hx - f * rx * 1.08, hcy - ry * 0.35], [hx - f * rx * 0.55, hcy - ry * 0.35], [hx - f * rx * 0.62, hcy + ry * 0.2],
      [hx - f * rx * 1.02, hcy + ry * 0.35]], hairM, 1);
  };
  if (o.hair) {
    hairCap();
    if (o.hair === "bun") p.ell(hx - f * rx * 1.05, hcy - ry * 0.45, rx * 0.5, rx * 0.48, hairM, "sph");
    if (o.hair === "braid") p.line(hx - f * rx, hcy, hx - f * (rx + 1), shoulderY + h * 0.25, hairM, 1);
  }

  // face
  if (!flat && h >= 22) {
    const mid = hx + f * rx * 0.32;
    const eyeY = hcy - ry * 0.02;
    const eyes = child ? [mid - rx * 0.42, mid + rx * 0.42] : [mid - rx * 0.4, mid + rx * 0.4];
    for (const ex of eyes) {
      const far = Math.sign(ex - mid) === f;
      p.fine(ex, eyeY, "hair", 3);
      if (!far && !child && h >= 36) p.fine(ex - f / p.scale, eyeY, "hair", 3);
      if (detail) p.hair(ex - 0.5, eyeY - 1, ex + 0.5, eyeY - 1, hairM === "silver" ? "silver" : "hair", 1);
    }
    if (detail) {
      p.fine(mid + f * rx * 0.55, hcy + ry * 0.32, skin, 0);
      p.fine(mid + f * rx * 0.4, hcy + ry * 0.1, skin, 2);
      p.fine(mid, hcy + ry * 0.6, o.slim ? "red" : skin, 0);
      if (child || o.slim) p.fine(mid - f * rx * 0.55, hcy + ry * 0.35, "pink", 1);
      if (elder) {
        p.fine(eyes[0]!, eyeY + 1, skin, 0);
        p.fine(eyes[1]!, eyeY + 1, skin, 0);
        if (!o.slim) for (let k = 0; k < 4; k++) p.fine(mid + (k % 2) * 0.5, chin + k * 0.5, "silver", k ? 1 : 2);
      }
    }
  }

  // hats
  if (o.hat === "non") {
    const R = h * 0.155;
    const base = crown + hh * 0.2;
    const H = R * 0.7;
    const apex: Pt = [hx + f * 0.3, base - H];
    if (!flat) for (let y = base + 0.5; y < base + 1; y += 0.5) p.hair(hx - rx * 0.9, y, hx + rx * 1.0, y, skin, 0);
    p.poly([[hx - R, base], apex, [hx + R, base], [hx + R * 0.9, base + 0.6], [hx - R * 0.9, base + 0.6]], "hat", "cyl");
    if (!flat) {
      for (let k = 1; k < 6; k++) {
        const y = base - (H * k) / 6;
        const half = R * (1 - k / 6);
        stitch(p, hx - half + f * 0.3 * (k / 6), y, hx + half + f * 0.3 * (k / 6), y, "hat", k % 2 ? 3 : 0);
      }
      p.hair(hx - R * 0.9, base + 0.5, hx + R * 0.9, base + 0.5, "hat", 0);
      // the chin strap
      p.hair(hx - f * rx * 0.75, base + 0.6, hx + f * rx * 0.25, chin + 0.2, "cloth3", 0);
    }
  } else if (o.hat === "khan") {
    p.ell(hx - f * rx * 0.05, hcy - ry * 0.3, rx * 1.18, ry * 0.86, "hair", "sph", "top");
    p.poly([[hx - f * rx * 1.15, hcy - ry * 0.35], [hx - f * rx * 0.6, hcy - ry * 0.35], [hx - f * rx * 0.55, hcy + ry * 0.75],
      [hx - f * rx * 1.05, hcy + ry * 0.7]], "hair", 1);
    p.poly([[hx + f * rx * 0.85, hcy - ry * 0.35], [hx + f * rx * 1.12, hcy - ry * 0.3], [hx + f * rx * 1.0, hcy + ry * 0.4],
      [hx + f * rx * 0.82, hcy + ry * 0.3]], "hair", 0);
    // the crow's beak, the point over the forehead
    const bx = hx + f * rx * 0.25;
    p.poly([[bx - rx * 0.35, crown + ry * 0.25], [bx, crown - ry * 0.55], [bx + rx * 0.35, crown + ry * 0.25]], "hair", 1);
  } else if (o.hat) {
    const hr = Math.max(2, Math.round(rx * 1.05));
    oldHat(p, o.hat, Math.round(hx), crown + ry * 0.45 + hr, hr, h, f);
  }

  if (o.umbrella) {
    const { material, radius, offset } = o.umbrella;
    const [px, py] = hands[1]!;
    const canopy = crown - 4;
    p.line(px, py + 2, px, canopy, "hair", 1);
    p.ell(px, py, h * 0.022, h * 0.03, skin, 1);
    p.ell(px - offset, canopy, radius, radius * 0.45, material, "sph", "top");
    for (let k = -2; k <= 2; k++) p.hair(px - offset, canopy - radius * 0.4, px - offset + k * radius * 0.45, canopy, material, 3);
    p.hair(px - offset - radius, canopy, px - offset + radius, canopy, material, 0);
  }

  return {
    hcy, hr: rx, top: shoulderY, hip, leftHand: x - sw / 2 - 1, rightHand: x + sw / 2, width: sw,
    hands: { left: hands[-1]!, right: hands[1]! },
  };
}

/** A Soul: the same proportions as a mortal, in a robe whose long sleeves hang to the knee and whose hem trails
 *  away behind it and thins into mist; loose hair down the back, the face only two dark hollows. */
export function realGhost(p: Paint, x: number, feet: number, o: Person, oldHat: OldHat): Body {
  const h = o.h;
  const f = o.face ?? 1;
  const skin = o.skin ?? "soul";
  const hairM = o.hairColour ?? "soul";
  const Y = (k: number) => feet - k * h;
  const hh = h * 0.14;
  const crown = feet - h;
  const rx = hh * 0.39;
  const ry = hh * 0.5;
  const hcy = crown + ry;
  const shoulderY = Y(0.8);
  const sw = h * 0.25;
  const waistY = Y(0.58);
  const hip = Y(0.49);

  // hair down the back
  if (!o.hat) p.poly([[x - rx * 1.05, hcy - ry * 0.3], [x + rx * 0.5, hcy - ry * 0.3], [x - f * sw * 0.1, Y(0.62)], [x - f * sw * 0.5, Y(0.6)]], hairM, 0);
  // the robe: shoulders, a loose waist, then the hem trailing back and fading
  const robe: Pt[] = [
    [x - sw / 2, shoulderY + h * 0.03], [x - sw / 2 + h * 0.045, shoulderY], [x - h * 0.03, shoulderY - h * 0.012],
    [x + h * 0.03, shoulderY - h * 0.012], [x + sw / 2 - h * 0.045, shoulderY], [x + sw / 2, shoulderY + h * 0.03],
    [x + h * 0.1, waistY], [x + h * 0.13, Y(0.3)], [x - f * h * 0.02, Y(0.18)], [x - h * 0.13, Y(0.3)], [x - h * 0.1, waistY],
  ];
  p.poly(robe, o.top, "cyl");
  const tail = (k: number) => [x - f * h * (0.06 + k * 0.16), Y(0.22 - k * 0.2)] as const;
  for (let i = 0; i < 4; i++) {
    const [ax, ay] = tail(i / 4);
    const [bx, by] = tail((i + 1) / 4);
    const w = h * (0.11 - i * 0.022);
    p.with({ density: 1 - i * 0.22 }, () => p.poly([[ax - w, ay - h * 0.04], [ax + w, ay - h * 0.04], [bx + w * 0.8, by], [bx - w * 0.8, by]], o.top, 1));
  }
  p.hair(x + f * h * 0.01, shoulderY + h * 0.02, x - f * h * 0.02, Y(0.2), o.top, 0);
  p.hair(x - h * 0.03, shoulderY - h * 0.01, x + f * h * 0.03, Y(0.6), o.top, 3);
  // long sleeves hanging at the sides
  for (const side of [-1, 1]) {
    const sx = x + side * (sw / 2 - h * 0.02);
    p.poly([[sx - h * 0.03, shoulderY + h * 0.02], [sx + h * 0.03, shoulderY + h * 0.02], [sx + side * h * 0.05, Y(0.42)],
      [sx - side * h * 0.01, Y(0.4)]], o.top, side < 0 ? 2 : 0);
  }
  // neck and head
  p.rect(x - 0.5, hcy + ry * 0.6, 1, Math.max(1, shoulderY - hcy - ry * 0.6), skin, 0);
  const head: Pt[] = [];
  for (let i = 0; i < 24; i++) {
    const a = (i / 24) * Math.PI * 2;
    const s = Math.sin(a);
    head.push([x + Math.cos(a) * rx * (s > 0 ? 1 - 0.25 * s * s : 1), hcy + s * ry]);
  }
  p.poly(head, skin, "sph");
  if (!o.hat) p.ell(x - f * rx * 0.1, hcy - ry * 0.3, rx * 1.12, ry * 0.85, hairM, 1, "top");
  for (const ex of [x + f * rx * 0.05, x + f * rx * 0.65]) p.fine(ex, hcy, "stone", 0);
  if (o.hat) {
    const hr = Math.max(2, Math.round(rx * 1.05));
    oldHat(p, o.hat, Math.round(x), crown + ry * 0.45 + hr, hr, h, f);
  }
  return { hcy, hr: rx, top: shoulderY, hip, leftHand: x - sw / 2 - 1, rightHand: x + sw / 2, width: sw };
}
