import { readFileSync } from "node:fs";
import { join } from "node:path";
import { cleanup, render } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { atlas, THEATRE } from "./atlas";
import { SceneView, type ScenePicture } from "./SceneView";

afterEach(cleanup);

const draw = (p: ScenePicture) => {
  const { container } = render(<SceneView picture={p} still />);
  const svg = container.querySelector("svg") as SVGSVGElement;
  const layers = [...container.querySelectorAll("[data-layer]")].map((n) => n.getAttribute("data-layer"));
  const puppets = [...container.querySelectorAll<SVGGElement>("[data-puppet], [data-prop]")];
  return { svg, layers, puppets, container };
};
const num = (el: Element, name: string) => Number(el.getAttribute(name));
const height = (el: Element) => num(el, "data-bottom") - num(el, "data-top");
const soul = { role: "underworld_service", rank: "clerk" };

// Every scene is staged on the same theatre; only what stands on it differs. In the Afterlife the lamp takes the
// colour of the Realm, and a crossing keeps the ghostly tint over the mortal scene.
test("every kind of scene renders the shared stage, the lamp follows the Realm, a crossing stays ghostly", () => {
  const life = draw({ kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", figures: [{ role: "mother", age: 30 }], props: ["desk"] });
  const crossing = draw({ kind: "crossing", setting: "city", era: "modern", costume: "western_modern", time: "night", ghostly: true, figures: [{ role: "child", age: 12 }], soul });
  const realms = ["shadow", "torment", "blessed"].map((realm) => draw({ kind: "afterlife", realm, depth: 2, soul }));

  for (const s of [life, crossing, ...realms]) {
    expect(s.layers).toEqual(expect.arrayContaining(["screen", "lamp", "gunungan", "puppets", "rail", "audience"]));
    expect(s.svg.querySelectorAll("[data-gunungan]")).toHaveLength(2);
  }
  expect(life.svg.getAttribute("data-scene")).toBe("life");
  expect(life.layers).not.toContain("tint");
  expect(crossing.svg.getAttribute("data-ghostly")).toBe("true");
  expect(crossing.layers).toContain("tint");

  const lamps = realms.map((s) => s.svg.getAttribute("data-lamp"));
  expect(new Set(lamps).size).toBe(3);
  expect(lamps[0]).toMatch(/^#[0-9a-f]{6}$/i); // a colour the atlas names, not a default
});

// Puppets are planted whole on the rail at every age (so every size), none reaches below the frame, held-back
// puppets are bigger and dark, and a card's focal stands larger at the centre.
test("puppets stand whole in the frame, with near and far layers and a focal at the centre", () => {
  const ages = [0, 2, 8, 15, 30, 60, 90];
  const crowd = draw({
    kind: "life", setting: "city", era: "modern", costume: "western_old", props: ["rifle", "desk"], focal: "rifle",
    figures: ages.map((age, i) => ({ role: ["mother", "father", "child", "friend", "enemy", "patron", "sibling"][i] ?? "friend", age })),
  });
  const court = draw({ kind: "afterlife", realm: "torment", depth: 3, soul: { role: "underworld_service", rank: "yama" }, focal: "throne", props: ["throne"] });

  for (const s of [crowd, court]) {
    expect(s.puppets.length).toBeGreaterThan(0);
    for (const p of s.puppets) {
      expect(num(p, "data-top"), `${p.getAttribute("data-puppet") ?? p.getAttribute("data-prop")} top`).toBeGreaterThanOrEqual(0);
      expect(num(p, "data-left")).toBeGreaterThanOrEqual(0);
      expect(num(p, "data-right")).toBeLessThanOrEqual(THEATRE.w);
      expect(num(p, "data-bottom")).toBeLessThanOrEqual(THEATRE.h);
    }
    for (const r of s.container.querySelectorAll("[data-rod-bottom]")) expect(num(r, "data-rod-bottom")).toBeLessThanOrEqual(THEATRE.h);
  }

  const near = crowd.puppets.filter((p) => p.getAttribute("data-depth") === "near" && p.getAttribute("data-kind") === "figure");
  const far = crowd.puppets.filter((p) => p.getAttribute("data-depth") === "far");
  expect(near.length).toBeGreaterThan(0);
  expect(far.length).toBeGreaterThan(0);
  const adultNear = Math.max(...near.map(height));
  expect(Math.max(...far.map(height))).toBeGreaterThan(adultNear); // a held-back adult looms larger than a puppet at the screen
  const farBody = far[0]?.querySelector("path")?.getAttribute("fill");
  const nearBody = near[0]?.querySelector("path")?.getAttribute("fill");
  expect(farBody).toBe(atlas.far.fill); // a dark shadow
  expect(nearBody).not.toBe(atlas.far.fill); // a painted puppet
  expect(crowd.container.querySelector("g[filter]")).toBeTruthy(); // the far layer is blurred

  const focal = crowd.puppets.find((p) => p.getAttribute("data-kind") === "focal");
  expect(focal).toBeTruthy();
  expect(height(focal as Element)).toBeGreaterThan(adultNear);
  expect((num(focal as Element, "data-left") + num(focal as Element, "data-right")) / 2).toBeCloseTo(THEATRE.w / 2, 0);
  expect(crowd.puppets.filter((p) => p.getAttribute("data-prop") === "rifle" && p.getAttribute("data-kind") === "prop")).toHaveLength(0); // the focal replaces its small prop

  const bare = draw({ kind: "life" }); // untagged and empty: still a coherent stage
  expect(bare.layers).toContain("screen");
  expect(bare.puppets).toHaveLength(0);
});

// The dress follows the Territory and era the engine names: every costume cuts a different silhouette, men's and
// women's cuts differ, and the military uniform is the focal of a rifle.
test("costumes differ by name, by cut and for the uniform", () => {
  const names = ["viet_old", "viet_modern", "qing", "indian", "western_old", "western_modern", "china_modern", "russian"];
  const body = (costume: string, role: string) =>
    draw({ kind: "life", costume, figures: [{ role, age: 30 }] }).puppets[0]?.querySelector("path")?.getAttribute("d");
  expect(new Set(names.map((n) => body(n, "father"))).size).toBe(names.length);
  expect(body("western_old", "mother")).not.toBe(body("western_old", "father"));
  const uniform = draw({ kind: "life", focal: "rifle", props: ["rifle"] }).puppets.find((p) => p.getAttribute("data-kind") === "focal");
  expect(uniform?.getAttribute("data-costume")).toBe("uniform");
  expect(uniform?.querySelector("path")?.getAttribute("d")).not.toBe(body("viet_modern", "father"));
});

// Reduced motion: every animation sits in the no-preference block, so with a reduce preference the stage is still.
test("stage animation is declared only for users without a reduced-motion preference", () => {
  const css = readFileSync(join(process.cwd(), "src", "styles.css"), "utf8").replace(/\/\*[\s\S]*?\*\//g, ""); // without comments
  const start = css.indexOf("@media (prefers-reduced-motion: no-preference)");
  expect(start).toBeGreaterThan(-1);
  let depth = 0;
  let end = css.indexOf("{", start);
  for (let i = end; i < css.length; i++) {
    if (css[i] === "{") depth++;
    if (css[i] === "}" && --depth === 0) {
      end = i;
      break;
    }
  }
  const outside = css.slice(0, start) + css.slice(end + 1);
  expect(outside).not.toMatch(/@keyframes|animation|transition/);
  expect(css.slice(start, end)).toMatch(/stage-plant/);
  expect(css.slice(start, end)).toMatch(/stage-pull/);
  expect(css.slice(start, end)).toMatch(/stage-flicker/);
});
