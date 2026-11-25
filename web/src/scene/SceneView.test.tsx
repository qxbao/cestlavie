import { cleanup, render } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { SceneView, type ScenePicture } from "./SceneView";

afterEach(cleanup);

const layers = (p: ScenePicture) => {
  const { container } = render(<SceneView picture={p} />);
  const svg = container.querySelector("svg");
  return { svg, names: [...container.querySelectorAll("[data-layer]")].map((n) => n.getAttribute("data-layer")) };
};

// The three kinds of scene compose different layers: a Life shows people and props under a light palette, an
// Afterlife shows the Soul against its Realm's palette, a crossing is the mortal scene tinted ghostly.
test("a Life, an Afterlife and a crossing render distinct layered scenes", () => {
  const life = layers({
    kind: "life", setting: "village", era: "old", time: "day", season: "summer", weather: "rain",
    figures: [{ role: "mother", age: 30 }, { role: "child", age: 5 }], props: ["desk"], overlays: ["fire"],
  });
  const afterlife = layers({ kind: "afterlife", realm: "torment", depth: 2, soul: { role: "underworld_service", rank: "clerk" } });
  const crossing = layers({
    kind: "crossing", setting: "city", era: "modern", time: "night", ghostly: true,
    figures: [{ role: "child", age: 12 }], soul: { role: "underworld_service", rank: "clerk" },
  });

  expect(life.svg?.getAttribute("data-scene")).toBe("life");
  expect(life.names).toEqual(expect.arrayContaining(["sky", "far", "mid", "near", "figures", "weather", "overlay"]));
  expect(life.names).not.toContain("soul");
  expect(life.names).not.toContain("tint");

  expect(afterlife.svg?.getAttribute("data-palette")).toBe("torment");
  expect(afterlife.names).toContain("soul");
  expect(afterlife.names).not.toContain("figures");

  expect(crossing.svg?.getAttribute("data-ghostly")).toBe("true");
  expect(crossing.names).toEqual(expect.arrayContaining(["figures", "soul", "tint"]));

  expect(new Set([life.svg?.getAttribute("data-palette"), afterlife.svg?.getAttribute("data-palette")]).size).toBe(2);
});
