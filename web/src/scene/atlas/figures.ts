import { Layer, type Material, type Paint } from "../paint";
import { realGhost, realPerson } from "./people";
import { lookup } from "./pixels";

/** People, Souls and animals for the sơn mài diorama, drawn from shapes so they scale with age and stand in any scene. */

export type Hat = "non" | "khan" | "cap" | "top" | "bowler" | "gat" | "ushanka" | "turban" | "scarf" | "veil" | "official" | "helmet" | "crown" | "horns" | "hood";
export interface Garb {
  top: Material;
  bottom: Material;
  /** A tunic or robe that falls past the hips. */
  long?: boolean;
  hat?: Hat;
  belt?: Material;
  hair?: "short" | "long" | "bun" | "braid";
  feet?: Material;
  /** A cloth drawn over one shoulder (a sari's pallu, a stole). */
  drape?: Material;
  skirt?: Material;
}
export interface Person extends Garb {
  h: number;
  face?: 1 | -1;
  skin?: Material;
  hairColour?: Material;
  ghost?: boolean;
  /** Arm pose: raised (holding a kite string), forward (on handlebars), or holding an umbrella. */
  arm?: "up" | "forward";
  umbrella?: { material: Material; radius: number; offset: number };
  /** Narrower shoulders and waist (drawn for women). */
  slim?: boolean;
}
export interface Body {
  hcy: number; hr: number; top: number; hip: number; leftHand: number; rightHand: number; width: number;
  /** Where the hands are, when the figure is drawn with hands. */
  hands?: { left: readonly [number, number]; right: readonly [number, number] };
}

export function person(p: Paint, x: number, feet: number, o: Person): Body {
  if (!o.ghost) return realPerson(p, x, feet, o, hat);
  if (o.h >= 14) return realGhost(p, x, feet, o, hat);
  const { h } = o;
  const f = o.face ?? 1;
  const skin = o.skin ?? "skin";
  const hr = Math.max(2, Math.round(h * 0.11));
  const hcy = feet - h + hr + 1;
  const top = hcy + hr + 1;
  const legs = Math.round(h * 0.42);
  const hip = feet - legs;
  const sw = Math.max(4, Math.round(h * 0.3));
  const hw = Math.max(4, Math.round(h * 0.26));
  const hem = o.ghost ? feet - 2 : o.long ? hip + Math.round(h * 0.2) : hip + 1;
  const lw = Math.max(2, Math.round(h * 0.09));
  const arm = Math.round(h * 0.3);
  if (!o.ghost) {
    p.rect(x - lw, hip, lw, legs, o.bottom, 1);
    p.rect(x + 1, hip, lw, legs, o.bottom, 0);
    const shoe = o.feet ?? "hair";
    p.rect(f > 0 ? x - lw : x - lw - 1, feet - 1, lw + 1, 1, shoe, 0);
    p.rect(f > 0 ? x + 1 : x, feet - 1, lw + 1, 1, shoe, 0);
    if (h >= 30 && o.bottom !== "hair") p.rect(x - lw, feet - 4, lw * 2 + 1, 1, o.bottom, 3);
  }
  const flare = o.long || o.ghost ? 2 : 0;
  p.poly(o.ghost
    ? [[x - sw / 2, top], [x + sw / 2, top], [x + hw / 2 + 2, hem - 3], [x - f * 4, hem + 2], [x - hw / 2 - 2, hem - 3]]
    : [[x - sw / 2, top], [x + sw / 2, top], [x + hw / 2 + flare, hem], [x - hw / 2 - flare, hem]], o.top, "cyl");
  if (h >= 30 && !o.ghost) {
    for (let y = top + 2; y < hem - 1; y += 3) p.dot(x + f, y, o.top, 3);
    if (o.belt) p.rect(x - hw / 2 - flare, hip - 1, hw + flare * 2, 1, o.belt, 1);
  }
  if (o.drape) p.poly([[x - sw / 2, top], [x - sw / 2 + 3, top], [x + hw / 2 + flare, hem], [x + hw / 2 - 2, hem]], o.drape, "cyl");
  if (o.skirt) {
    const waist = top + Math.round(h * 0.22);
    p.poly([[x - sw / 2, waist], [x + sw / 2, waist], [x + hw / 2 + 3, feet - 2], [x - hw / 2 - 3, feet - 2]], o.skirt, "cyl");
    p.line(x, waist, x - 2, feet - 3, o.skirt, 2);
  }
  const left = x - Math.ceil(sw / 2) - 1;
  const right = x + Math.floor(sw / 2);
  if (o.umbrella) {
    const { material, radius, offset } = o.umbrella;
    const hand = top + Math.round(h * 0.16);
    p.rect(right, top + 1, 2, hand - top, o.top, 0);
    p.dot(right + 1, hand, skin, 1);
    const pole = right + 1;
    const canopy = hcy - hr - 6;
    p.line(pole, hand, pole, canopy, "hair", 1);
    p.ell(pole - offset, canopy, radius, radius * 0.45, material, "sph", "top");
    for (let k = -2; k <= 2; k++) p.line(pole - offset, canopy - radius * 0.4, pole - offset + k * radius * 0.45, canopy, material, 3);
  } else if (o.arm === "up") {
    p.line(right, top + 1, right + 3, top - 5, o.top, 0);
    p.line(right + 1, top + 1, right + 4, top - 5, o.top, 0);
    p.rect(right + 3, top - 7, 2, 2, skin, 1);
  } else if (!o.ghost) {
    p.rect(right, top + 1, 2, arm, o.top, 0);
    p.rect(right, top + 1 + arm, 2, 2, skin, 0);
  }
  if (o.arm === "forward") {
    p.line(left + 1, top + 2, left + 6, top + 8, o.top, 2);
    p.rect(left + 6, top + 8, 2, 2, skin, 1);
  } else if (!o.ghost) {
    p.rect(left, top + 1, 2, arm, o.top, 2);
    p.rect(left, top + 1 + arm, 2, 2, skin, 1);
  }
  p.rect(x - 1, hcy + hr, 2, 1, skin, 0);
  p.ell(x + 0.5, hcy + 0.5, hr + 0.6, hr + 0.6, skin, "sph");
  const hair = o.hairColour ?? "hair";
  if (o.hair) {
    p.ell(x + 0.5 - f * 0.6, hcy - 0.5, hr + 0.9, hr * 0.85, hair, "sph", "top");
    p.rect(f > 0 ? x - hr : x + hr, hcy - 1, 2, hr + 1, hair, 1);
    if (o.hair === "long") p.rect(f > 0 ? x - hr : x + hr - 1, hcy, 3, Math.round(h * 0.32), hair, 0);
    if (o.hair === "bun") p.ell(x - f * (hr + 0.5), hcy - hr * 0.6, 1.8, 1.8, hair, "sph");
    if (o.hair === "braid") p.line(x - f * hr, hcy, x - f * (hr + 1), top + Math.round(h * 0.3), hair, 1);
  }
  if (h >= 24 && !o.ghost) {
    const eye = x + f * Math.ceil(hr * 0.5);
    p.dot(eye, hcy, "hair", 3);
    if (h >= 34) {
      p.dot(eye, hcy + 2, skin, 0);
      p.dot(eye - f, hcy + 1, "pink", 1);
    }
  }
  if (o.ghost && h >= 20) {
    p.dot(x + f * 2, hcy, "stone", 0);
    p.dot(x + f * 2, hcy + 1, "stone", 0);
  }
  if (o.hat) hat(p, o.hat, x, hcy, hr, h, f);
  return { hcy, hr, top, hip, leftHand: left, rightHand: right, width: sw };
}

export function hat(p: Paint, kind: Hat, x: number, hcy: number, hr: number, h: number, f: number) {
  const crown = hcy - hr;
  switch (kind) {
    case "non": {
      const rows = Math.max(3, Math.round(h * 0.17));
      const base = hcy - Math.round(hr * 0.3);
      const reach = hr * 2.2;
      for (let r = 0; r < rows; r++) {
        const half = Math.round(((r + 1) / rows) * reach);
        const y = base - rows + 1 + r;
        for (let i = x - half; i <= x + half; i++) {
          const u = (i - x + reach) / (reach * 2);
          p.dot(i, y, "hat", r === rows - 1 ? 0 : (i + r) % 5 === 0 ? 3 : u < 0.3 ? 2 : u > 0.7 ? 0 : 1);
        }
      }
      return;
    }
    case "gat":
      p.ell(x, crown + 2, hr * 2.15, 1.5, "hair", "sph");
      p.poly([[x - hr / 2, crown - 3], [x + hr / 2, crown - 3], [x + hr * 0.7, crown + 2], [x - hr * 0.7, crown + 2]], "hair", "cyl");
      return;
    case "khan":
      p.ell(x + 0.5, hcy - hr * 0.35, hr + 1.4, hr * 0.9, "hair", "sph", "top");
      p.dot(x, crown - 2, "hair", 1);
      p.dot(x + 1, crown - 2, "hair", 2);
      return;
    case "scarf":
      p.ell(x + 0.5, hcy - hr * 0.2, hr + 1.4, hr + 0.6, "red", "sph", "top");
      p.rect(x - f * (hr + 1), hcy, 2, hr + 2, "red", 0);
      return;
    case "veil":
      p.ell(x + 0.5, hcy - hr * 0.2, hr + 1.6, hr + 0.8, "cloth3", "sph", "top");
      p.rect(x - f * (hr + 1) - (f > 0 ? 1 : 0), hcy - 1, 3, Math.round(h * 0.4), "cloth3", 1);
      return;
    case "cap":
      p.ell(x + 0.5, crown + 1, hr + 1, hr * 0.6, "cloth2", "sph", "top");
      p.rect(x + f * hr - (f > 0 ? 0 : 3), crown + 1, 4, 1, "cloth2", 0);
      return;
    case "top":
      p.rect(x - hr - 2, crown, hr * 2 + 5, 1, "hair", 1);
      p.rect(x - hr + 1, crown - Math.round(h * 0.14), hr * 2, Math.round(h * 0.14), "hair", "cyl");
      return;
    case "bowler":
      p.rect(x - hr - 2, crown + 1, hr * 2 + 5, 1, "hair", 1);
      p.ell(x + 0.5, crown + 1, hr + 0.5, hr * 0.8, "hair", "sph", "top");
      return;
    case "ushanka":
      p.ell(x + 0.5, crown + 1, hr + 2, hr * 0.9, "wall", "sph", "top");
      p.rect(x - hr - 2, crown, 2, hr + 2, "wall", 1);
      p.rect(x + hr + 1, crown, 2, hr + 2, "wall", 0);
      return;
    case "turban":
      p.ell(x + 0.5, crown + 1, hr + 1.6, hr * 0.95, "cloth3", "sph", "top");
      for (let k = -hr; k <= hr; k += 2) p.dot(x + k, crown - 1 + (k & 1), "cloth3", 3);
      return;
    case "official":
      p.rect(x - hr - 1, crown - 3, hr * 2 + 3, 4, "hair", "box");
      p.rect(x - hr - 5, crown - 2, 4, 1, "hair", 1);
      p.rect(x + hr + 2, crown - 2, 4, 1, "hair", 1);
      return;
    case "helmet":
      p.ell(x + 0.5, crown + 1, hr + 1.4, hr, "silver", "sph", "top");
      p.line(x, crown - hr + 1, x - f * 3, crown - hr - 3, "red", 2);
      return;
    case "crown":
      p.rect(x - hr, crown - 3, hr * 2 + 1, 3, "gold", "box");
      for (let k = -hr; k <= hr; k += 2) p.dot(x + k, crown - 4, "gold", 2);
      return;
    case "horns":
      p.line(x - hr, crown + 1, x - hr - 2, crown - 4, "cloth3", 2);
      p.line(x + hr, crown + 1, x + hr + 2, crown - 4, "cloth3", 2);
      return;
    case "hood":
      p.ell(x + 0.5, hcy - 0.5, hr + 1.6, hr + 1.4, "stone", "sph", "top");
      p.rect(x - f * (hr + 1) - (f > 0 ? 1 : 0), hcy - 1, 3, hr + 3, "stone", 1);
      return;
  }
}

/** Mortal dress by costume (content/scene_vocab.yml `costumes`) and sex; children and teens drop the adult headwear. */
const costumes: Readonly<Record<string, { male: Garb; female: Garb }>> = {
  viet_old: {
    male: { top: "cloth1", bottom: "hair", hat: "non", feet: "skin", belt: "cloth1", hair: "short" },
    female: { top: "cloth1", bottom: "hair", long: true, hat: "khan", belt: "red", hair: "bun" },
  },
  viet_modern: {
    male: { top: "cloth3", bottom: "cloth2", hair: "short" },
    female: { top: "red", bottom: "cloth3", long: true, hair: "long" },
  },
  qing: {
    male: { top: "blue", bottom: "hair", long: true, hat: "cap", hair: "braid" },
    female: { top: "blue", bottom: "hair", long: true, belt: "gold", hair: "bun" },
  },
  china_modern: {
    male: { top: "green", bottom: "green", hat: "cap", hair: "short" },
    female: { top: "green", bottom: "cloth2", hair: "short" },
  },
  indian: {
    male: { top: "cloth3", bottom: "cloth3", long: true, hat: "turban", feet: "skin", hair: "short" },
    female: { top: "pink", bottom: "pink", long: true, drape: "gold", hair: "braid", feet: "skin" },
  },
  russian: {
    male: { top: "red", bottom: "cloth2", belt: "hair", hat: "ushanka", hair: "short" },
    female: { top: "red", bottom: "cloth2", long: true, hat: "scarf", hair: "long" },
  },
  // Japan before 1945: the kimono tied with an obi, wooden geta; the topknot was banned in 1871, so short hair.
  japan_old: {
    male: { top: "blue", bottom: "blue", long: true, belt: "ink", hair: "short", feet: "wood" },
    female: { top: "pink", bottom: "pink", long: true, belt: "gold", hair: "bun", feet: "wood" },
  },
  hanbok: {
    male: { top: "cloth3", bottom: "silver", long: true, hat: "gat", belt: "blue", hair: "bun" },
    female: { top: "pink", bottom: "wood", skirt: "blue", hair: "bun" },
  },
  korean_modern: {
    male: { top: "stone", bottom: "cloth2", hair: "short" },
    female: { top: "cloth3", bottom: "red", hair: "short" },
  },
  western_old: {
    male: { top: "cloth2", bottom: "cloth2", hat: "top", hair: "short" },
    female: { top: "wall", bottom: "wall", long: true, belt: "cloth3", hair: "bun" },
  },
  western_modern: {
    male: { top: "thatch", bottom: "blue", hair: "short" },
    female: { top: "pink", bottom: "blue", hair: "long" },
  },
};
const childTops: Readonly<Record<string, Material>> = {
  viet_old: "cloth1", viet_modern: "cloth3", qing: "blue", china_modern: "green", indian: "cloth3", russian: "red",
  western_old: "wall", western_modern: "thatch", japan_old: "blue", hanbok: "pink", korean_modern: "silver",
};
const plain: { male: Garb; female: Garb } = {
  male: { top: "cloth1", bottom: "cloth2", hair: "short" },
  female: { top: "cloth1", bottom: "cloth2", long: true, hair: "long" },
};

export type AgeBand = "child" | "teen" | "adult" | "elder";
export function ageBand(age: number): AgeBand {
  return age < 13 ? "child" : age < 18 ? "teen" : age < 65 ? "adult" : "elder";
}
const heights: Readonly<Record<AgeBand, number>> = { child: 24, teen: 33, adult: 40, elder: 37 };

/** A mortal of `age` and `sex` in `costume`, standing with its feet on `feet`. */
export function mortal(p: Paint, x: number, feet: number, figure: { age: number; sex?: string; costume?: string; face?: 1 | -1 },
  extra: Partial<Person> = {}): Body {
  const band = ageBand(figure.age);
  const set = lookup(costumes, figure.costume) ?? plain;
  const garb = figure.sex === "female" ? set.female : set.male;
  const young = band === "child" || band === "teen";
  const top = young ? lookup(childTops, figure.costume) ?? garb.top : garb.top;
  return person(p, x, feet, {
    ...garb, top, h: heights[band] + (figure.sex === "female" && band !== "child" ? -2 : 0), face: figure.face,
    slim: figure.sex === "female" && band !== "child",
    skirt: band === "child" ? undefined : garb.skirt,
    hat: young ? undefined : garb.hat, long: band === "child" ? false : garb.long, drape: young ? undefined : garb.drape,
    hairColour: band === "elder" ? "silver" : "hair", ...extra,
  });
}

/** A Figure outside the household: a small lacquer-black silhouette, its outline caught in gold. */
export function silhouette(p: Paint, x: number, feet: number, figure: { age: number; sex?: string }) {
  const h = Math.round(heights[ageBand(figure.age)] * 0.62);
  person(p, x, feet, {
    h, top: "ink", bottom: "ink", skin: "ink", hairColour: "ink", long: figure.sex === "female",
    hair: figure.sex === "female" ? "long" : "short",
  });
}

/** What a Soul wears for each Afterlife Role (content/afterlife/roles*.yml); unknown Roles wander unclothed. */
interface RoleDress { robe: Material; trim: Material; hat: Hat; emblem: Material }
const roleDress: Readonly<Record<string, RoleDress>> = {
  underworld_service: { robe: "cloth2", trim: "silver", hat: "official", emblem: "silver" },
  folk_deities: { robe: "red", trim: "gold", hat: "turban", emblem: "pink" },
  heavenly_court: { robe: "gold", trim: "red", hat: "crown", emblem: "pearl" },
  heaven_host: { robe: "silver", trim: "gold", hat: "helmet", emblem: "gold" },
  purgatory_penance: { robe: "stone", trim: "wood", hat: "hood", emblem: "thatch" },
  hell_hierarchy: { robe: "hair", trim: "red", hat: "horns", emblem: "fire" },
  jannah_garden: { robe: "green", trim: "cloth3", hat: "turban", emblem: "leaf2" },
  jahannam_cleansing: { robe: "wood", trim: "fire", hat: "hood", emblem: "lamp" },
  valkyrie_path: { robe: "silver", trim: "cloth3", hat: "helmet", emblem: "blue" },
  draugr_barrow: { robe: "ink", trim: "stone", hat: "crown", emblem: "pearl" },
  yama_service: { robe: "red", trim: "hair", hat: "official", emblem: "gold" },
  shinto_service: { robe: "cloth3", trim: "red", hat: "khan", emblem: "pearl" },
};

export interface SoulLook { role?: string; rankNo?: number; ranks?: number; reigning?: boolean }

/** A Soul: a pale spirit with a trailing hem; a Role dresses it and its rank (low, middle, high, reigning)
 *  adds a sash, a halo or a crown of light. `translucent` paints it through the dither (a crossing). */
export function soul(p: Paint, x: number, feet: number, look: SoulLook, translucent = false, h = 30) {
  const dress = lookup(roleDress, look.role);
  const draw = () => {
    const body = person(p, x, feet, {
      h, ghost: true, top: dress?.robe ?? "soul", bottom: "soul", skin: "soul", hair: dress ? undefined : "short",
      hairColour: "soul", hat: dress?.hat,
    });
    if (dress) {
      p.rect(x - body.width / 2, body.top, body.width, 1, dress.trim, 2);
      p.line(x, body.top + 1, x, feet - 4, dress.trim, 1);
      p.ell(x + 0.5, body.top + 5, 1.6, 1.6, dress.emblem, "sph");
    }
    p.with({ density: 0.35, noEdge: true }, () => p.ell(x - 3, feet + 1, 4, 2, "soul", 1));
    const rank = look.rankNo ?? 0;
    const ranks = look.ranks ?? 0;
    if (!dress || !rank || !ranks) return;
    const ordinary = Math.max(1, ranks - 1);
    if (look.reigning ?? rank === ranks) {
      p.ring(x + 0.5, body.hcy, body.hr + 6, "gold", 2);
      for (let a = 0; a < 8; a++) p.dot(x + Math.cos(a * 0.785) * (body.hr + 8), body.hcy + Math.sin(a * 0.785) * (body.hr + 8), "pearl", 1);
      p.light(x, body.hcy, 22, "pearl", 0.8);
    } else if (rank > Math.ceil((ordinary * 2) / 3)) {
      p.ring(x + 0.5, body.hcy - body.hr - 2, body.hr + 1, "gold", 2, Math.PI, Math.PI * 2);
      p.light(x, body.hcy - body.hr, 12, "gold", 0.5);
    } else if (rank > Math.ceil(ordinary / 3)) {
      p.line(x - body.width / 2, body.top + 2, x + body.width / 2, body.hip, "gold", 2);
    }
  };
  if (translucent) p.with({ density: 0.6 }, draw);
  else draw();
  // A Soul crossing into the living world is a faint shape with no glow of its own.
  if (!translucent) p.light(x, feet - h / 2, h * 1.4, "soul", 0.6);
}

export function chicken(p: Paint, x: number, y: number, f: 1 | -1, peck: boolean) {
  p.shadow(x, y, 5, 1);
  p.ell(x, y - 3, 4, 3, "thatch", "sph");
  p.rect(x - f * 5 - (f > 0 ? 0 : 1), y - 8, 2, 4, "hair", 1);
  p.dot(x - f * 6, y - 9, "leaf2", 2);
  const hx = x + f * 4;
  const hy = peck ? y - 2 : y - 6;
  p.line(x + f * 2, y - 4, hx, hy, "thatch", 1);
  p.ell(hx + 0.5, hy + 0.5, 1.6, 1.6, "thatch", 2);
  p.dot(hx, hy - 2, "red", 1);
  p.dot(hx - f, hy - 2, "red", 1);
  p.dot(hx + f * 2, hy, "gold", 1);
  p.dot(x - 1, y, "gold", 0);
  p.dot(x + 1, y, "gold", 0);
}

/** A water buffalo grazing, with a child herder on its back when `rider`. */
export function buffalo(p: Paint, x: number, y: number, t: number, rider: boolean) {
  p.ell(x, y - 6, 10, 5, "stone", "sph");
  for (const [dx, tone] of [[-8, 0], [-4, 1], [4, 1], [7, 0]] as const) p.rect(x + dx, y - 3, 2, 4, "stone", tone);
  p.ell(x + 11, y - 4, 3.5, 3, "stone", "sph");
  p.line(x + 9, y - 8, x + 6, y - 11, "cloth3", 2);
  p.line(x + 12, y - 8, x + 15, y - 11, "cloth3", 2);
  p.line(x - 10, y - 7, x - 12 + Math.sin(t * 3) * 1.5, y - 1, "stone", 0);
  if (rider) person(p, x - 1, y - 10, { h: 13, top: "cloth1", bottom: "cloth1", hair: "short", hat: "non" });
}

export function stork(p: Paint, x: number, y: number, phase: number) {
  p.ell(x, y, 3, 1.4, "cloud", 1);
  p.line(x + 3, y, x + 6, y - 1, "cloud", 1);
  p.dot(x + 7, y - 1, "gold", 2);
  p.dot(x + 8, y - 1, "gold", 2);
  p.line(x - 3, y, x - 6, y + 1, "hair", 1);
  if (phase < 0.5) {
    p.line(x, y - 1, x - 3, y - 5, "cloud", 2);
    p.line(x + 1, y - 1, x - 1, y - 6, "cloud", 1);
  } else {
    p.line(x, y, x - 3, y + 3, "cloud", 1);
    p.line(x + 1, y, x, y + 4, "cloud", 0);
  }
}

export function crow(p: Paint, x: number, y: number, phase: number) {
  p.ell(x, y, 2, 1, "ink", 1);
  p.dot(x + 2, y - 1, "ink", 1);
  const up = phase < 0.5 ? -2 : 1;
  p.line(x, y, x - 3, y + up, "ink", 1);
  p.line(x, y, x + 2, y + up, "ink", 1);
}

/** Flock birds for any sky: storks over a mortal day, cranes in the Heavens. */
export function flock(p: Paint, t: number, y: number, count: number, kind: "stork" | "crow") {
  p.with({ layer: Layer.sky }, () => {
    for (let k = 0; k < count; k++) {
      const x = ((t * 13 + k * 26) % 440) - 50;
      const yy = y + k * 6 + Math.sin(t + k) * 2;
      const phase = (t * 2.4 + k * 0.3) % 1;
      if (kind === "stork") stork(p, x, yy, phase);
      else crow(p, x, yy, phase);
    }
  });
}

/** The roles drawn as women when the engine gives no sex (the rest default to men). */
export const figureSex: Readonly<Record<string, string>> = {
  mother: "female", spouse: "female", grandmother: "female", daughter: "female",
};

/** Work dress by outfit (content/scene_vocab.yml `outfits`) and era; the Territory's colour (by costume) dyes the
 *  belt, so the same job reads the same everywhere and still shows where it is worn. */
const workDress: Readonly<Record<string, { old: Garb; modern: Garb }>> = {
  farmer: {
    old: { top: "cloth1", bottom: "hair", hat: "non", feet: "skin", hair: "short" },
    modern: { top: "blue", bottom: "cloth1", hat: "non", hair: "short" },
  },
  worker: {
    old: { top: "cloth2", bottom: "cloth1", hat: "cap", hair: "short" },
    modern: { top: "blue", bottom: "blue", hat: "helmet", hair: "short" },
  },
  office: {
    old: { top: "cloth2", bottom: "cloth3", long: true, hat: "bowler", hair: "short" },
    modern: { top: "cloth3", bottom: "cloth2", hair: "short", drape: "red" },
  },
  trader: {
    old: { top: "red", bottom: "hair", long: true, hat: "scarf", hair: "bun" },
    modern: { top: "pink", bottom: "cloth2", hair: "long" },
  },
  soldier: {
    old: { top: "green", bottom: "green", hat: "helmet", hair: "short" },
    modern: { top: "green", bottom: "green", hat: "cap", hair: "short" },
  },
  clergy: {
    old: { top: "thatch", bottom: "thatch", long: true, drape: "hat" },
    modern: { top: "thatch", bottom: "thatch", long: true, drape: "red" },
  },
  healer: {
    old: { top: "cloth1", bottom: "cloth1", long: true, hat: "turban", hair: "short" },
    modern: { top: "cloth3", bottom: "cloth3", long: true, hair: "short" },
  },
  student: {
    old: { top: "cloth2", bottom: "cloth2", long: true, hat: "khan", hair: "short" },
    modern: { top: "cloth3", bottom: "blue", hair: "short" },
  },
  underworld: {
    old: { top: "hair", bottom: "cloth2", hat: "khan", hair: "short" },
    modern: { top: "hair", bottom: "hair", hat: "cap", hair: "short", drape: "gold" },
  },
  artist: {
    old: { top: "cloth3", bottom: "cloth2", long: true, hat: "bowler", hair: "long" },
    modern: { top: "pink", bottom: "blue", hat: "bowler", hair: "long" },
  },
};
const territoryDye: Readonly<Record<string, Material>> = {
  viet_old: "red", viet_modern: "red", qing: "gold", china_modern: "red", indian: "thatch", russian: "blue",
  western_old: "wood", western_modern: "blue", japan_old: "ink",
};

export function workGarb(outfit: string, era?: string, costume?: string): Partial<Person> | undefined {
  const dress = lookup(workDress, outfit);
  if (!dress) return undefined;
  const g = era === "modern" ? dress.modern : dress.old;
  // The conical hat (nón) is Vietnamese: elsewhere the Territory's own headwear (or none) replaces it.
  const hat = g.hat === "non" && !costume?.startsWith("viet") ? lookup(costumes, costume)?.male.hat : g.hat;
  return {
    top: g.top, bottom: g.bottom, long: !!g.long, hat, hair: g.hair, feet: g.feet, drape: g.drape,
    belt: lookup(territoryDye, costume) ?? "wood",
  };
}

/** What a working Figure carries, by outfit: the hoe, the shoulder pole with its baskets, the rifle, the hammer,
 *  the briefcase, the books, the medicine chest, the prayer beads, the brush, the cigarette. */
export function carry(p: Paint, x: number, body: Body, outfit: string | undefined, t: number) {
  const { top, hip, leftHand, rightHand, hcy, hr } = body;
  switch (outfit) {
    case "farmer": {
      if (body.hands) {
        // the hoe rests on the near shoulder, the hand on its handle
        const [hx, hy] = body.hands.left;
        p.line(hx + 2, hy + 6, hx - 7, top - 13, "wood", 1);
        p.poly([[hx - 11, top - 16], [hx - 6, top - 14], [hx - 6.5, top - 12.5], [hx - 11.5, top - 14]], "silver", "box");
        p.ell(hx, hy, 1.1, 1.4, "skin", 1);
        return;
      }
      p.line(leftHand, top + 6, leftHand - 6, top - 12, "wood", 1);
      p.rect(leftHand - 10, top - 14, 6, 3, "silver", "box");
      return;
    }
    case "trader": {
      const y = top + 1;
      p.line(x - 18, y + 1, x + 18, y - 1, "wood", 2);
      for (const bx of [x - 16, x + 16]) {
        const sway = Math.sin(t * 2.2 + bx) * 0.8;
        p.line(bx - 3, y, bx - 4 + sway, y + 11, "wood", 0);
        p.line(bx + 3, y, bx + 4 + sway, y + 11, "wood", 0);
        p.ell(bx + sway, y + 15, 5.5, 4, "thatch", "sph", "bottom");
        p.rect(bx - 5 + sway, y + 11, 11, 1, "thatch", 3);
        p.ell(bx + sway, y + 11, 4.5, 1.6, bx < x ? "leaf2" : "gold", "sph", "top");
      }
      return;
    }
    case "soldier":
      p.line(leftHand + 1, hip, rightHand + 2, top - 8, "wood", 1);
      p.line(rightHand + 1, top - 4, rightHand + 3, top - 12, "silver", 2);
      return;
    case "worker":
      p.line(rightHand + 1, hip - 2, rightHand + 1, hip + 6, "wood", 1);
      p.rect(rightHand - 1, hip + 5, 5, 2, "silver", "box");
      return;
    case "office":
      p.rect(rightHand - 2, hip + 3, 7, 5, "wood", "box");
      p.rect(rightHand, hip + 2, 3, 1, "gold", 2);
      return;
    case "student":
      p.rect(leftHand - 3, top + 7, 5, 6, "red", "box");
      p.rect(leftHand - 2, top + 8, 3, 4, "cloth3", 2);
      return;
    case "healer":
      p.rect(rightHand - 2, hip + 2, 7, 6, "wood", "box");
      p.rect(rightHand + 1, hip + 4, 1, 2, "gold", 2);
      return;
    case "clergy":
      for (let a = 0; a < 7; a++) p.dot(x + Math.cos(a * 0.45 + 0.3) * 3, top + 2 + Math.sin(a * 0.45 + 0.3) * 4, "gold", 2);
      return;
    case "artist":
      p.line(rightHand + 1, hip, rightHand + 4, hip - 6, "wood", 1);
      p.dot(rightHand + 4, hip - 7, "red", 2);
      p.ell(leftHand - 1, hip + 2, 3.5, 2, "thatch", "sph");
      for (const [dx, m] of [[-2, "red"], [0, "blue"], [2, "gold"]] as const) p.dot(leftHand - 1 + dx, hip + 1, m, 2);
      return;
    case "underworld":
      p.dot(x + hr + 1, hcy + 2, "lamp", 2);
      p.with({ density: 0.4, noEdge: true }, () => p.line(x + hr + 2, hcy + 1, x + hr + 3 + Math.sin(t * 2), hcy - 4, "cloud", 1));
      return;
  }
}

/** A child's kite on a string from its raised hand, flown in the sky above the scene. */
export function kite(p: Paint, body: Body, t: number) {
  const [hx, hy] = body.hands?.right ?? [body.rightHand + 4, body.top - 7];
  const kx = body.rightHand + 46 + Math.sin(t * 0.8) * 5;
  const ky = 62 + Math.sin(t * 1.3) * 3;
  p.with({ layer: Layer.weather }, () => {
    p.with({ density: 0.8, noEdge: true }, () => p.line(hx, hy, kx, ky + 5, "cloth3", 0));
    p.poly([[kx, ky - 6], [kx + 5, ky], [kx, ky + 6], [kx - 5, ky]], "red", "cyl");
    p.line(kx, ky - 6, kx, ky + 6, "gold", 1);
    p.line(kx - 5, ky, kx + 5, ky, "gold", 1);
    for (let k = 1; k < 9; k++) p.dot(kx + Math.sin(t * 4 + k * 0.8) * 1.5, ky + 6 + k * 1.4, k % 2 ? "gold" : "red", 2);
  });
}
