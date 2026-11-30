import { expect, test } from "vitest";
import { composePortrait } from "./composePortrait";

test("an employed Life wears the era's work outfit in Territory colours", () => {
  const life = { kind: "life", age: 30, sex: "female", costume: "viet_modern", era: "old" } as const;
  const work = { occupation: "army_service", outfit: "soldier", retired: false };
  const ordinary = composePortrait(life);
  const old = composePortrait({ ...life, work });
  const modern = composePortrait({ ...life, work, era: "modern" });
  const british = composePortrait({ ...life, work, costume: "western_modern" });
  const colours = (image: typeof old) => Array.from(image.pixels, (pixel) => image.palette[pixel]);

  expect(old.pixels).not.toEqual(ordinary.pixels);
  expect(modern.pixels).not.toEqual(old.pixels);
  expect(british.pixels).toEqual(old.pixels);
  expect(colours(british)).not.toEqual(colours(old));
  expect(composePortrait({ ...life, work: { ...work, retired: true } })).toEqual(ordinary);
  expect(composePortrait({ ...life, work: { ...work, occupation: "" } })).toEqual(ordinary);
});

test("portraits preserve the Life's appearance and the Soul's Role, rank and light", () => {
  const life = { kind: "life", age: 36, sex: "female", costume: "viet_old" } as const;
  const portrait = composePortrait(life);
  expect([portrait.width, portrait.height, portrait.pixels.length]).toEqual([48, 48, 2304]);
  expect(portrait.pixels.some((pixel) => pixel !== 0)).toBe(true);
  const changed = (left: Uint16Array, right: Uint16Array) => left.some((pixel, offset) => pixel !== right[offset]);
  for (const age of [3, 15, 72]) {
    expect(changed(portrait.pixels, composePortrait({ ...life, age }).pixels), String(age)).toBe(true);
  }
  expect(changed(portrait.pixels, composePortrait({ ...life, sex: "male" }).pixels)).toBe(true);
  for (const costume of ["viet_modern", "qing", "china_modern", "indian", "russian", "western_old", "western_modern"]) {
    expect(changed(portrait.pixels, composePortrait({ ...life, costume }).pixels), costume).toBe(true);
  }

  const wandering = composePortrait({ kind: "soul", realm: "ten_courts" });
  const roles = [
    "underworld_service", "folk_deities", "heavenly_court", "heaven_host", "purgatory_penance",
    "hell_hierarchy", "jannah_garden", "jahannam_cleansing", "valkyrie_path", "draugr_barrow", "yama_service",
  ];
  const uniforms = new Set(roles.map((role) => {
    const image = composePortrait({ kind: "soul", realm: "ten_courts", role });
    expect(changed(image.pixels, wandering.pixels), role).toBe(true);
    return image.pixels.join(",");
  }));
  expect(uniforms.size).toBe(roles.length);

  const soul = { kind: "soul", role: "underworld_service", rankNo: 1, ranks: 10, realm: "ten_courts" } as const;
  const ranks = new Set([1, 5, 8, 10].map((rankNo) => composePortrait({ ...soul, rankNo }).pixels.join(",")));
  expect(ranks.size).toBe(4);
  const hell = { kind: "soul", realm: "circle_9", role: "hell_hierarchy", ranks: 5 } as const;
  const hellRanks = new Set([1, 3, 4, 5].map((rankNo) => composePortrait({ ...hell, rankNo }).pixels.join(",")));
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
