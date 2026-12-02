import { expect, test } from "vitest";
import { composeScene } from "./composeScene";
import type { Rgba } from "./atlas/pixels";
import type { IndexedFrame } from "./raster";

function pixelAt(frame: IndexedFrame, x: number, y: number): Rgba {
  return frame.palette[frame.pixels[y * frame.width + x] ?? 0] ?? [0, 0, 0, 0];
}

/** How many pixels differ in colour (each frame builds its own palette, so indices do not compare). */
function differs(a: IndexedFrame, b: IndexedFrame, rows: readonly [number, number] = [0, 360]): number {
  let count = 0;
  for (let i = rows[0] * 640; i < rows[1] * 640; i++) {
    const x = i % 640;
    const y = Math.floor(i / 640);
    const left = pixelAt(a, x, y);
    const right = pixelAt(b, x, y);
    if (left[0] !== right[0] || left[1] !== right[1] || left[2] !== right[2] || left[3] !== right[3]) count++;
  }
  return count;
}

test("the diorama draws the scene vocabulary and falls back for unknown names", () => {
  const neutral = { kind: "life", setting: "unknown", era: "unknown" };
  const frame = composeScene(neutral);
  expect([frame.width, frame.height, frame.pixels.length]).toEqual([640, 360, 230_400]);
  expect(frame.pixels.every((pixel) => pixel > 0 && pixel < frame.palette.length)).toBe(true);

  for (const setting of ["village", "city", "stilt_house", "western_street", "korean_town", "indonesian_town", "market", "nordic_harbor", "german_town", "german_blocks"]) {
    const old = composeScene({ kind: "life", setting, era: "old" });
    const modern = composeScene({ kind: "life", setting, era: "modern" });
    expect(differs(old, modern), setting).toBeGreaterThan(0);
    if (setting === "nordic_harbor") {
      const village = composeScene({ kind: "life", setting: "village", era: "old" });
      expect(differs(old, village), "the harbor has its own backdrop").toBeGreaterThan(0);
    }
  }

  for (const [field, names] of Object.entries({
    props: ["desk", "market_stall", "rifle", "gambling_table", "altar", "hearth", "envelope", "throne", "ledger"],
    overlays: ["fire", "flood", "famine"],
  })) {
    for (const name of names) {
      const scene = composeScene({ ...neutral, [field]: [name] });
      expect(differs(scene, frame), name).toBeGreaterThan(0);
    }
  }
  for (const focal of ["rifle", "envelope", "throne", "ledger"]) {
    const scene = composeScene({ ...neutral, focal });
    expect(differs(scene, frame), focal).toBeGreaterThan(0);
  }
  for (const weather of ["rain", "fog", "snow"]) {
    const scene = composeScene({ ...neutral, weather });
    expect(differs(scene, frame), weather).toBeGreaterThan(0);
  }
  expect(pixelAt(composeScene({ ...neutral, time: "night" }), 0, 0)).not.toEqual(pixelAt(frame, 0, 0));
  const seasons = ["spring", "summer", "autumn", "winter"].map((season) => composeScene({ ...neutral, season }));
  seasons.forEach((a, i) => seasons.slice(i + 1).forEach((b) => expect(differs(a, b, [256, 360])).toBeGreaterThan(0)));

  expect(composeScene({ ...neutral, props: ["constructor"], overlays: ["__proto__"] })).toEqual(frame);
});

test("depth uses neutral silhouettes, Realm light and a translucent crossing", () => {
  const [underRed, , underBlue] = pixelAt(composeScene({ kind: "afterlife", realm: "ten_courts" }), 200, 40);
  const [hellRed, , hellBlue] = pixelAt(composeScene({ kind: "afterlife", realm: "hell_12" }), 200, 40);
  const [heavenRed, heavenGreen, heavenBlue] = pixelAt(composeScene({ kind: "afterlife", realm: "heaven" }), 200, 40);
  expect(underBlue).toBeGreaterThan(underRed);
  expect(hellRed).toBeGreaterThan(hellBlue);
  expect(heavenRed).toBeGreaterThan(heavenGreen);
  expect(heavenGreen).toBeGreaterThan(heavenBlue);
  // A Realm of another Cosmology has its own backdrop, and the court's throne never stands over it.
  const courts = composeScene({ kind: "afterlife", realm: "ten_courts" });
  for (const realm of ["limbo", "jannah", "tokoyo", "yomi"]) expect(differs(composeScene({ kind: "afterlife", realm }), courts), realm).toBeGreaterThan(1000);
  expect(composeScene({ kind: "afterlife", realm: "limbo", focal: "throne" })).toEqual(composeScene({ kind: "afterlife", realm: "limbo" }));
  // A Soul judged to a hell or a heaven still stands before Diêm Vương at the court.
  for (const realm of ["hell_3", "heaven"]) {
    expect(composeScene({ kind: "afterlife", realm, focal: "throne", soul: {} }), realm)
      .toEqual(composeScene({ kind: "afterlife", realm: "ten_courts", focal: "throne", soul: {} }));
  }
  const shallow = composeScene({ kind: "afterlife", realm: "hell_12", depth: 1 });
  const deep = composeScene({ kind: "afterlife", realm: "hell_12", depth: 12 });
  expect(differs(deep, shallow)).toBeGreaterThan(0);

  // The household stands in front in colour; a Figure outside the home stands behind as a far silhouette.
  const figures = [{ role: "father", age: 48 }, { role: "mother", age: 45 }, { role: "friend", age: 28 }];
  const home = composeScene({ kind: "life", costume: "qing", figures: figures.slice(0, 2) });
  const life = composeScene({ kind: "life", costume: "qing", figures });
  // Palettes are built per frame, so frames are compared by colour, not by index.
  const colourAt = (frame: IndexedFrame, i: number) => pixelAt(frame, i % 640, Math.floor(i / 640)).join();
  const added = [...life.pixels.keys()].filter((i) => colourAt(life, i) !== colourAt(home, i));
  const lacquerBlack = added.filter((i) => {
    const [r, g, b] = pixelAt(life, i % 640, Math.floor(i / 640));
    return Math.max(r, g, b) < 100 && Math.max(r, g, b) - Math.min(r, g, b) <= 8;
  });
  expect(lacquerBlack.length).toBeGreaterThan(20);
  expect(Math.max(...lacquerBlack.map((i) => Math.floor(i / 640)))).toBeLessThan(284);
  // The Life itself stands in its scene: living alone is not an empty street.
  const alone = composeScene({ kind: "life", self: { age: 30, sex: "female" } });
  expect(differs(alone, composeScene({ kind: "life" }))).toBeGreaterThan(0);

  const soul = { role: "underworld_service", rankNo: 3, ranks: 6 };
  const opaque = composeScene({ kind: "life", soul });
  const crossing = composeScene({ kind: "crossing", ghostly: true, soul });
  const crossingBackdrop = composeScene({ kind: "life", ghostly: true });
  expect(pixelAt(crossing, 0, 0)).not.toEqual(pixelAt(opaque, 0, 0));
  const changed = differs(crossing, crossingBackdrop);
  const opaqueBackdrop = composeScene({ kind: "life" });
  const onSolid = differs(opaque, opaqueBackdrop);
  expect(changed).toBeGreaterThan(30);
  expect(changed).toBeLessThan(onSolid * 0.6);

  const summerNight = composeScene({ kind: "life", time: "night", season: "summer" });
  const winterNight = composeScene({ kind: "life", time: "night", season: "winter" });
  expect(differs(summerNight, winterNight, [256, 360])).toBeGreaterThan(0);
});
