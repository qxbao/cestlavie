// Loại đầu vào: bối cảnh theo thời đại, trang phục theo nhóm tuổi, Nhân vật ở xa, vật cảnh, vật trung tâm, lớp phủ, thời tiết, buổi trong ngày, mùa, Cõi giới, ánh sáng Cõi giới, tầng ngục, Vai trò và bậc, hồn lang thang, qua dương gian, Picture thiếu trường, tên chưa biết, cùng Picture qua nhiều lượt hiển thị, cảnh Phán xét, cảnh mặc định, Tam giới sụp đổ, Đại kiếp, tệp sân khấu cũ

import { createHash } from "node:crypto";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeAll, describe, expect, test, vi } from "vitest";
import { vi as words } from "../i18n";
import { SceneView, type ScenePicture } from "./SceneView";
import { sceneDescription } from "./description";

const repo = resolve(process.cwd(), "..");
const read = (path: string) => readFileSync(resolve(repo, path), "utf8");
const vocab = read("content/scene_vocab.yml");
const names = (key: string) => {
  const list = vocab.match(new RegExp(`^ {0,2}${key}: \\[([^\\]]+)\\]`, "m"))?.[1];
  if (!list) throw new Error(`No scene vocabulary for ${key}`);
  return list.split(",").map((name) => name.trim());
};
const afterlifeContent = "content/afterlife";
const catalogs = readdirSync(resolve(repo, afterlifeContent));
const contentRecords = (files: RegExp) => catalogs.filter((file) => files.test(file)).flatMap((file) =>
  [...read(`${afterlifeContent}/${file}`).matchAll(/^ {2}- id: (\w+)\r?\n([\s\S]*?)(?=^ {0,2}\S|(?![\s\S]))/gm)]
    .map(([, id, body]) => ({ id: id!, body: body! })),
);
const realms = contentRecords(/^(realms|hells).*\.yml$/).map(({ id, body }) => ({
  id, depth: Number(body.match(/^ {4}depth: (\d+)/m)?.[1] ?? 0),
}));
const roles = contentRecords(/^roles.*\.yml$/).map(({ id, body }) => {
  const ladder = body.split(/^ {4}ranks:\s*$/m)[1]?.split(/^ {4}\S/m)[0] ?? "";
  return {
    id,
    realm: body.match(/^ {4}realm: (\w+)/m)?.[1],
    ranks: [...ladder.matchAll(/^ {6}- id: (\w+)/gm)].map(([, rank]) => rank!),
  };
});

const life: ScenePicture = {
  kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", season: "summer", weather: "clear",
};
const afterlife = (realm: string | undefined, depth = 0): ScenePicture => ({ kind: "afterlife", realm, depth });
const width = 640;
const height = 360;

type ComposeScene = (picture: ScenePicture) => unknown;
// The contract names the export. Allow the renderer to choose its module and indexed buffer type.
const sceneModules = import.meta.glob(["./**/*.{ts,tsx}", "!./atlas/**", "!./**/*.test.{ts,tsx}"], {
  import: "composeScene",
});

function numericSequence(value: unknown): value is ArrayLike<number> {
  return Array.isArray(value) || (ArrayBuffer.isView(value) && "length" in value);
}

function indexedPixels(frame: unknown): number[] {
  const candidates = frame && typeof frame === "object" ? [frame, ...Object.values(frame)] : [];
  for (const candidate of candidates) {
    if (numericSequence(candidate) && candidate.length === width * height) {
      return Array.from(candidate);
    }
    if (Array.isArray(candidate) && candidate.length === height &&
        candidate.every((row) => numericSequence(row) && row.length === width)) {
      return candidate.flatMap((row: ArrayLike<number>) => Array.from(row));
    }
  }
  throw new Error(`composeScene must return ${width * height} indexed pixels`);
}

describe("composeScene indexed frames", () => {
  let compose: ComposeScene;
  beforeAll(async () => {
    for (const load of Object.values(sceneModules)) {
      const exported = await load();
      if (typeof exported === "function") {
        compose = exported as ComposeScene;
        return;
      }
    }
    throw new Error("Missing public composeScene(Picture) for the indexed pixel diorama");
  });
  const composeFrame = (picture: ScenePicture) => {
    const frame = compose(picture);
    const pixels = indexedPixels(frame);
    expect(pixels.every(Number.isInteger)).toBe(true);
    expect(pixels.some((index) => index !== pixels[0])).toBe(true);
    return { frame, pixels };
  };
  const visible = (picture: ScenePicture) => {
    const { frame, pixels } = composeFrame(picture);
    const indices = Uint32Array.from(pixels);
    const palette = frame && typeof frame === "object" && "palette" in frame ? frame.palette : undefined;
    return createHash("sha256")
      .update(Buffer.from(indices.buffer))
      .update(JSON.stringify(palette) ?? "")
      .digest("hex");
  };

  test("Picture thiếu trường: a bare Life frame is deterministic and leaves the input intact", () => {
    const input: ScenePicture = Object.freeze({ kind: "life" });
    expect(visible(input)).toBe(visible({ kind: "life" }));
  });

  test("tên chưa biết: old or future descriptors still produce frames", () => {
    const unknown = "unknown_future_tag";
    visible({
      kind: "life", setting: unknown, era: unknown, costume: unknown, time: unknown,
      season: unknown, weather: unknown, props: [unknown, "desk"], focal: unknown,
      overlays: ["rain_of_ash", "flood"], figures: [{ role: unknown, age: 27 }],
    });
    visible({ ...afterlife(unknown, 25), soul: { role: unknown, rank: unknown } });
  });

  test.each(names("setting"))("bối cảnh theo thời đại: %s", (setting) => {
    const frames = names("era").map((era) => visible({ ...life, setting, era }));
    expect(new Set(frames).size).toBe(frames.length);
  });

  test.each(names("era"))("bối cảnh theo thời đại: named settings render in %s", (era) => {
    const frames = names("setting").map((setting) => visible({ ...life, era, setting }));
    expect(new Set(frames).size).toBe(frames.length);
  });

  const ages = [
    { band: "child", role: "child", age: 7 },
    { band: "teen", role: "sibling", age: 15 },
    { band: "adult", role: "spouse", age: 32 },
    { band: "elder", role: "father", age: 78 }, // household roles: a Figure outside the home is a far silhouette
  ];
  test.each(ages)("trang phục theo nhóm tuổi: $band in each costume", ({ role, age }) => {
    const frames = names("costumes").map((costume) => visible({ ...life, costume, figures: [{ role, age }] }));
    expect(new Set(frames).size).toBe(frames.length);
    expect(frames).not.toContain(visible(life));
  });

  test("trang phục theo nhóm tuổi: four Figure sprites in the same costume", () => {
    const frames = ages.map(({ age }) => visible({ ...life, figures: [{ role: "friend", age }] }));
    expect(new Set(frames).size).toBe(ages.length);
  });

  test.each(names("prop"))("vật cảnh: %s", (prop) => {
    expect(visible({ ...life, props: [prop] })).not.toBe(visible(life));
  });
  test.each(names("focal"))("vật trung tâm: %s as an event focal", (focal) => {
    expect(visible({ ...life, props: [focal], focal })).not.toBe(visible({ ...life, props: [focal] }));
  });
  test.each(names("overlay"))("lớp phủ: %s", (overlay) => {
    expect(visible({ ...life, overlays: [overlay] })).not.toBe(visible(life));
  });
  test.each([["thời tiết", "weather"], ["buổi trong ngày", "time"], ["mùa", "season"]] as const)(
    "%s: %s variants", (_type, field) => {
      const frames = names(field).map((value) => visible({ ...life, [field]: value }));
      expect(new Set(frames).size).toBe(frames.length);
    },
  );

  test.each(realms)("Cõi giới: $id at depth $depth", ({ id, depth }) => {
    visible(afterlife(id, depth));
  });
  test("Cõi giới: blessed, shadow and torment backdrops", () => {
    const frames = [afterlife("heaven"), afterlife("ten_courts"), afterlife("hell_1", 1)].map(visible);
    expect(new Set(frames).size).toBe(frames.length);
  });

  test.each([["hell_1", 1, "hell_18", 18], ["circle_1", 1, "circle_9", 9]] as const)(
    "tầng ngục: %s (%i) and %s (%i)", (shallow, start, deep, end) => {
      expect(visible(afterlife(shallow, start))).not.toBe(visible(afterlife(deep, end)));
    },
  );

  test.each(roles)("Vai trò và bậc: $id with its content rank ladder", ({ id, realm, ranks }) => {
    expect(ranks.length).toBeGreaterThan(0);
    const backdrop = afterlife(realm, realms.find(({ id }) => id === realm)?.depth);
    const portraits = ranks.map((rank, index) => {
      const soul = { role: id, rank, rankNo: index + 1, ranks: ranks.length };
      return visible({ ...backdrop, soul });
    });
    const wanderer = visible({ ...backdrop, soul: {} });
    expect(portraits).not.toContain(wanderer);
    expect(portraits[0]).not.toBe(portraits.at(-1));
  });

  test("Vai trò và bậc: low, mid, high and reigning in the same Realm", () => {
    const ladder = roles.find(({ id }) => id === "underworld_service")!;
    const frames = [1, 3, 5, 6].map((rankNo) => {
      const soul = { role: ladder.id, rank: ladder.ranks[rankNo - 1], rankNo, ranks: ladder.ranks.length };
      return visible({ ...afterlife(ladder.realm), soul });
    });
    expect(new Set(frames).size).toBe(frames.length);
  });

  test("Vai trò và bậc: two Roles on the same backdrop need distinct Soul sprites", () => {
    const [court, deity] = roles.filter(({ realm }) => realm === "heaven").map(({ id, ranks }) =>
      visible({ ...afterlife("heaven"), soul: { role: id, rank: ranks[0], rankNo: 1, ranks: ranks.length } }),
    );
    expect(court).toBeDefined();
    expect(deity).toBeDefined();
    expect(court).not.toBe(deity);
  });

  test("hồn lang thang: the empty Soul descriptor draws a spirit", () => {
    const realm = afterlife("ten_courts");
    expect(visible({ ...realm, soul: {} })).not.toBe(visible(realm));
  });

  test("qua dương gian: ghostly backdrop and a visible Soul beside a mortal Figure", () => {
    const ordinary = {
      ...life, setting: "western_street", costume: "western_old", time: "night",
      figures: [{ role: "child", age: 12 }],
    };
    const ghostly = { ...ordinary, kind: "crossing", ghostly: true };
    expect(visible(ghostly)).not.toBe(visible(ordinary));
    const soul = { role: "underworld_service", rank: "collector", rankNo: 3, ranks: 6 };
    expect(visible({ ...ghostly, soul })).not.toBe(visible(ghostly));
  });

  test("cảnh Phán xét: the throne is visible without a Soul descriptor", () => {
    const verdict = afterlife("ten_courts");
    expect(visible({ ...verdict, focal: "throne" })).not.toBe(visible(verdict));
  });
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

function captureCanvas() {
  class PixelImage {
    readonly data: Uint8ClampedArray;
    readonly width: number;
    readonly height: number;

    constructor(dataOrWidth: Uint8ClampedArray | number, widthOrHeight: number, height?: number) {
      if (typeof dataOrWidth === "number") {
        this.width = dataOrWidth;
        this.height = widthOrHeight;
        this.data = new Uint8ClampedArray(this.width * this.height * 4);
      } else {
        this.width = widthOrHeight;
        this.height = height ?? dataOrWidth.length / (this.width * 4);
        this.data = dataOrWidth;
      }
    }
  }
  vi.stubGlobal("ImageData", PixelImage);
  vi.stubGlobal("CanvasRenderingContext2D", class {});
  vi.stubGlobal("ResizeObserver", class {
    observe() {}
    unobserve() {}
    disconnect() {}
  });
  const blit = vi.fn<(image: ImageData) => void>();
  const context = {
    createImageData: (w: number, h: number) => new PixelImage(w, h),
    putImageData: blit,
    clearRect: () => {},
  };
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(context as unknown as CanvasRenderingContext2D);
  return blit;
}

test("cùng Picture qua nhiều lượt hiển thị: an accessible 640×360 canvas blits on Picture changes", () => {
  const blit = captureCanvas();
  const picture = { ...life, time: "night", weather: "rain" };
  const { container, rerender } = render(<SceneView picture={picture} turn={1920} />);
  expect(screen.getByRole("img", { description: /làng quê.*ban đêm.*trời mưa/i })).toBeTruthy();
  const canvas = container.querySelector("canvas");
  expect(canvas?.width).toBe(width);
  expect(canvas?.height).toBe(height);
  expect(container.querySelector("svg filter")).toBeNull();
  const initialBlits = blit.mock.calls.length;
  expect(initialBlits).toBeGreaterThan(0);
  rerender(<SceneView picture={picture} turn={1921} />);
  expect(blit).toHaveBeenCalledTimes(initialBlits);
  rerender(<SceneView picture={{ ...picture, weather: "fog" }} turn={1921} />);
  expect(blit.mock.calls.length).toBeGreaterThan(initialBlits);
});

type RGB = [number, number, number];
const lights: { realm: string; depth: number; hue: string; matches: (pixel: RGB) => boolean }[] = [
  { realm: "ten_courts", depth: 0, hue: "cold blue", matches: ([r, g, b]) => b > r + 12 && b >= g },
  { realm: "hell_1", depth: 1, hue: "red", matches: ([r, g, b]) => r > g + 12 && r > b + 12 },
  { realm: "heaven", depth: 0, hue: "gold", matches: ([r, g, b]) => r >= g && g > b + 12 && g > 75 },
];
test.each(lights)("ánh sáng Cõi giới: $realm has $hue light", ({ realm, depth, matches }) => {
  const blit = captureCanvas();
  render(<SceneView picture={{ ...afterlife(realm, depth), soul: {} }} />);
  const painted = blit.mock.calls.filter(([image]) => image.width === width && image.height === height).at(-1)?.[0];
  expect(painted, "Canvas must receive the logical frame").toBeDefined();
  const data = painted!.data;
  let lit = 0;
  for (let i = 0; i < data.length; i += 4) {
    if (data[i + 3] && matches([data[i]!, data[i + 1]!, data[i + 2]!])) lit++;
  }
  expect(lit).toBeGreaterThan(8);
});

test("Nhân vật ở xa: a crowded scene adds dark, nearly neutral Figure pixels", () => {
  const blit = captureCanvas();
  const { rerender } = render(<SceneView picture={life} />);
  const empty = blit.mock.lastCall?.[0].data.slice();
  expect(empty).toBeDefined();
  const figures = [
    { role: "mother", age: 45 }, { role: "sibling", age: 15 }, { role: "patron", age: 62 },
    { role: "spouse", age: 30 }, { role: "child", age: 7 }, { role: "friend", age: 33 },
  ];
  rerender(<SceneView picture={{ ...life, figures }} />);
  const crowded = blit.mock.lastCall?.[0].data;
  expect(crowded).toBeDefined();
  let darkNeutral = 0;
  for (let i = 0; i < crowded!.length; i += 4) {
    const r = crowded![i]!;
    const g = crowded![i + 1]!;
    const b = crowded![i + 2]!;
    const changed = r !== empty![i] || g !== empty![i + 1] || b !== empty![i + 2];
    if (changed && Math.max(r, g, b) < 100 && Math.max(r, g, b) - Math.min(r, g, b) <= 8) darkNeutral++;
  }
  expect(darkNeutral).toBeGreaterThan(20);
});

test.each([
  ["cảnh mặc định", undefined, words.scene.untagged],
  ["Tam giới sụp đổ", "end", words.scene.collapse],
  ["Đại kiếp", "kalpa", words.scene.kalpaCrossing],
] as const)("%s: displayed scene wording", (_kind, worldScene, text) => {
  const { description } = sceneDescription({ kind: "afterlife" }, undefined, worldScene);
  for (const line of [text, description]) {
    expect(line.trim()).not.toBe("");
    expect(line).not.toMatch(/rối bóng/i);
  }
});

test.each([
  "web/src/scene/Puppet.tsx", "web/src/scene.probe.test.ts",
  "web/src/scene/stage.probe.test.tsx", "web/src/scene/SceneView.test.tsx",
])("tệp sân khấu cũ: %s is removed", (file) => {
  expect(existsSync(resolve(repo, file))).toBe(false);
});

test.each(["proto/cestlavie/v1/life.proto", "content/scene_vocab.yml"])("tệp sân khấu cũ: %s documents the new scene", (file) => {
  expect(read(file)).not.toMatch(/shadow[- ]puppet/i);
});
