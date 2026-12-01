import { expect, test } from "vitest";
import { composePortrait } from "./composePortrait";
import type { IndexedFrame } from "./raster";

/** Each frame builds its own palette, so portraits are compared by colour; the shape is where alpha is set. */
const colours = (image: IndexedFrame) => Array.from(image.pixels, (pixel) => image.palette[pixel]!.join()).join(" ");
const shape = (image: IndexedFrame) => Array.from(image.pixels, (pixel) => (pixel ? 1 : 0)).join("");

test("an employed Life wears the era's work outfit in Territory colours", () => {
  const life = { kind: "life", age: 30, sex: "female", costume: "viet_modern", era: "old" } as const;
  const work = { occupation: "army_service", outfit: "soldier", retired: false };
  const ordinary = composePortrait(life);
  const old = composePortrait({ ...life, work });
  const modern = composePortrait({ ...life, work, era: "modern" });
  const british = composePortrait({ ...life, work, costume: "western_modern" });

  expect(colours(old)).not.toEqual(colours(ordinary));
  expect(colours(modern)).not.toEqual(colours(old));
  expect(shape(british)).toEqual(shape(old));
  expect(colours(british)).not.toEqual(colours(old));
  expect(composePortrait({ ...life, work: { ...work, retired: true } })).toEqual(ordinary);
  expect(composePortrait({ ...life, work: { ...work, occupation: "" } })).toEqual(ordinary);
});

test("portraits preserve the Life's appearance and the Soul's Role, rank and light", () => {
  const life = { kind: "life", age: 36, sex: "female", costume: "viet_old" } as const;
  const portrait = composePortrait(life);
  expect([portrait.width, portrait.height, portrait.pixels.length]).toEqual([96, 96, 9216]);
  expect(portrait.pixels.some((pixel) => pixel !== 0)).toBe(true);
  const changed = (left: IndexedFrame, right: IndexedFrame) => colours(left) !== colours(right);
  for (const age of [3, 15, 72]) {
    expect(changed(portrait, composePortrait({ ...life, age })), String(age)).toBe(true);
  }
  expect(changed(portrait, composePortrait({ ...life, sex: "male" }))).toBe(true);
  for (const costume of ["viet_modern", "qing", "china_modern", "indian", "russian", "western_old", "western_modern", "japan_old", "hanbok", "korean_modern", "indonesian_batik"]) {
    expect(changed(portrait, composePortrait({ ...life, costume })), costume).toBe(true);
  }

  const wandering = composePortrait({ kind: "soul", realm: "ten_courts" });
  const roles = [
    "underworld_service", "folk_deities", "heavenly_court", "heaven_host", "purgatory_penance",
    "hell_hierarchy", "jannah_garden", "jahannam_cleansing", "valkyrie_path", "draugr_barrow", "yama_service", "shinto_service",
    "pure_land_vow",
  ];
  const uniforms = new Set(roles.map((role) => {
    const image = composePortrait({ kind: "soul", realm: "ten_courts", role });
    expect(changed(image, wandering), role).toBe(true);
    return colours(image);
  }));
  expect(uniforms.size).toBe(roles.length);

  const soul = { kind: "soul", role: "underworld_service", rankNo: 1, ranks: 10, realm: "ten_courts" } as const;
  const ranks = new Set([1, 5, 8, 10].map((rankNo) => colours(composePortrait({ ...soul, rankNo }))));
  expect(ranks.size).toBe(4);
  const hell = { kind: "soul", realm: "circle_9", role: "hell_hierarchy", ranks: 5 } as const;
  const hellRanks = new Set([1, 3, 4, 5].map((rankNo) => colours(composePortrait({ ...hell, rankNo }))));
  expect(hellRanks.size).toBe(4);
  const opaque = composePortrait(soul);
  const crossing = composePortrait({ ...soul, translucent: true });
  const used = new Set(crossing.pixels);
  used.delete(0);
  expect(used.size).toBeGreaterThan(0);
  expect([...used].every((pixel) => {
    const alpha = crossing.palette[pixel]?.[3] ?? 0;
    return alpha > 0 && alpha < 255;
  })).toBe(true);
  expect(composePortrait({ ...soul, realm: "heaven" }).palette).not.toEqual(opaque.palette);
});
