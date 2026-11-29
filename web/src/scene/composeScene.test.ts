import { expect, test } from "vitest";
import { composeScene } from "./composeScene";
import type { Rgba } from "./atlas/pixels";
import type { IndexedFrame } from "./raster";

function pixelAt(frame: IndexedFrame, x: number, y: number): Rgba {
  return frame.palette[frame.pixels[y * frame.width + x] ?? 0] ?? [0, 0, 0, 0];
}

test("the diorama draws the scene vocabulary and falls back for unknown names", () => {
  const neutral = { kind: "life", setting: "unknown", era: "unknown" };
  const frame = composeScene(neutral);
  expect([frame.width, frame.height, frame.pixels.length]).toEqual([320, 180, 57_600]);
  expect(frame.pixels.every((pixel) => pixel > 0 && pixel < frame.palette.length)).toBe(true);

  for (const setting of ["village", "city", "stilt_house", "western_street", "market", "nordic_harbor"]) {
    const old = composeScene({ kind: "life", setting, era: "old" });
    const modern = composeScene({ kind: "life", setting, era: "modern" });
    expect(old.pixels.some((pixel, offset) => pixel !== modern.pixels[offset]), setting).toBe(true);
  }

  for (const [field, names] of Object.entries({
    props: ["desk", "market_stall", "rifle", "gambling_table", "altar", "hearth", "envelope", "throne", "ledger"],
    overlays: ["fire", "flood", "famine"],
  })) {
    for (const name of names) {
      const scene = composeScene({ ...neutral, [field]: [name] });
      expect(scene.pixels.some((pixel, offset) => pixel !== frame.pixels[offset]), name).toBe(true);
    }
  }
  for (const focal of ["rifle", "envelope", "throne", "ledger"]) {
    const scene = composeScene({ ...neutral, focal });
    expect(scene.pixels.some((pixel, offset) => pixel !== frame.pixels[offset]), focal).toBe(true);
  }
  for (const weather of ["rain", "fog", "snow"]) {
    const scene = composeScene({ ...neutral, weather });
    expect(scene.pixels.some((pixel, offset) => pixel !== frame.pixels[offset]), weather).toBe(true);
  }
  expect(pixelAt(composeScene({ ...neutral, time: "night" }), 0, 0)).not.toEqual(pixelAt(frame, 0, 0));
  const seasonalGround = ["spring", "summer", "autumn", "winter"].map((season) =>
    pixelAt(composeScene({ ...neutral, season }), 0, 150).join(","));
  expect(new Set(seasonalGround).size).toBe(4);

  expect(composeScene({ ...neutral, props: ["constructor"], overlays: ["__proto__"] })).toEqual(frame);
});

test("depth uses neutral silhouettes, Realm light and a translucent crossing", () => {
  const [underRed, , underBlue] = pixelAt(composeScene({ kind: "afterlife", realm: "ten_courts" }), 0, 0);
  const [hellRed, , hellBlue] = pixelAt(composeScene({ kind: "afterlife", realm: "hell_12" }), 0, 0);
  const [heavenRed, heavenGreen, heavenBlue] = pixelAt(composeScene({ kind: "afterlife", realm: "heaven" }), 0, 0);
  expect(underBlue).toBeGreaterThan(underRed);
  expect(hellRed).toBeGreaterThan(hellBlue);
  expect(heavenRed).toBeGreaterThan(heavenGreen);
  expect(heavenGreen).toBeGreaterThan(heavenBlue);
  const shallow = composeScene({ kind: "afterlife", realm: "hell_12", depth: 1 });
  const deep = composeScene({ kind: "afterlife", realm: "hell_12", depth: 12 });
  expect(deep.pixels.some((pixel, i) => pixel !== shallow.pixels[i])).toBe(true);

  // The household stands in front in colour; a Figure outside the home stands behind as a far silhouette.
  const figures = [{ role: "father", age: 48 }, { role: "mother", age: 45 }, { role: "friend", age: 28 }];
  const life = composeScene({ kind: "life", costume: "qing", figures });
  expect(pixelAt(life, 212, 114)).toEqual([37, 37, 37, 255]);
  expect(pixelAt(life, 160, 140)).not.toEqual([37, 37, 37, 255]);
  // The Life itself stands in its scene: living alone is not an empty street.
  const alone = composeScene({ kind: "life", self: { age: 30, sex: "female" } });
  expect(alone.pixels.some((pixel, i) => pixel !== composeScene({ kind: "life" }).pixels[i])).toBe(true);
  expect(pixelAt(life, 160, 140)).not.toEqual([37, 37, 37, 255]);

  const soul = { role: "underworld_service", rankNo: 3, ranks: 6 };
  const opaque = composeScene({ kind: "life", soul });
  const crossing = composeScene({ kind: "crossing", ghostly: true, soul });
  const crossingBackdrop = composeScene({ kind: "life", ghostly: true });
  expect(pixelAt(crossing, 0, 0)).not.toEqual(pixelAt(opaque, 0, 0));
  const changed = crossing.pixels.reduce((count, pixel, i) => count + Number(pixel !== crossingBackdrop.pixels[i]), 0);
  const opaqueBackdrop = composeScene({ kind: "life" });
  const onSolid = opaque.pixels.reduce((count, pixel, i) => count + Number(pixel !== opaqueBackdrop.pixels[i]), 0);
  expect(changed).toBeGreaterThan(30);
  expect(changed).toBeLessThan(onSolid * 0.6);

  const summerNight = composeScene({ kind: "life", time: "night", season: "summer" });
  const winterNight = composeScene({ kind: "life", time: "night", season: "winter" });
  expect(pixelAt(summerNight, 0, 150)).not.toEqual(pixelAt(winterNight, 0, 150));
});
