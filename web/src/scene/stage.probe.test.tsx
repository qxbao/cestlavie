/// <reference types="node" />
// Loại đầu vào: Life scene with several Figures (child to elder), Afterlife Underworld Realm (ten_courts), Afterlife Hell Realm (hell_1), Afterlife Heavenly Court Realm (heaven), crossing (ghostly), bare untagged Picture (kind only), unknown atlas names, prefers-reduced-motion on, prefers-reduced-motion off
//
// Black-box probe of the phase 8a+ shadow-puppet stage through the public renderer `SceneView({ picture })`.
// It only reads the rendered SVG: names the spec uses (lamp, screen, rail, gunungan, audience, rod) may appear
// in any attribute (data-*, id, class); colours are read from fill/stroke/stop-color/style attributes and the
// gradients they reference. Costume per Territory and the focal puppet are not probed here: the Picture does not
// yet carry the field they will need, and guessing its name would test the implementation, not the request.
import { cleanup, render } from "@testing-library/react";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { afterEach, describe, expect, test } from "vitest";
import { SceneView, type ScenePicture } from "./SceneView";

afterEach(cleanup);

function setReducedMotion(reduce: boolean) {
  const mql = (query: string) => ({
    matches: reduce && /prefers-reduced-motion:\s*reduce/.test(query),
    media: query, onchange: null,
    addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {}, dispatchEvent: () => false,
  });
  Object.defineProperty(window, "matchMedia", { configurable: true, writable: true, value: mql });
}

function draw(picture: ScenePicture): HTMLElement {
  return render(<SceneView picture={picture} />).container;
}

/** Elements whose own attributes (name or value) match the pattern. */
function named(root: Element, re: RegExp): Element[] {
  return [root, ...root.querySelectorAll("*")].filter((el) =>
    [...el.attributes].some((a) => (a.name.startsWith("data-") && re.test(a.name)) || ((a.name === "id" || a.name === "class" || a.name.startsWith("data-")) && re.test(a.value))),
  );
}

function rgb(c: string): [number, number, number] | undefined {
  const s = c.trim().toLowerCase();
  let m = /^#([0-9a-f]{3,8})$/.exec(s);
  if (m) {
    let h = m[1] ?? "";
    if (h.length === 3 || h.length === 4) h = [...h.slice(0, 3)].map((x) => x + x).join("");
    return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)];
  }
  m = /^rgba?\(\s*([\d.]+)[\s,]+([\d.]+)[\s,]+([\d.]+)/.exec(s);
  if (m) return [Number(m[1]), Number(m[2]), Number(m[3])];
  return undefined;
}

const COLOUR_ATTRS = ["fill", "stroke", "stop-color", "flood-color", "lighting-color", "color", "style"];
const colourTokens = (v: string) => v.match(/#[0-9a-fA-F]{3,8}\b|rgba?\([^)]*\)/g) ?? [];

/** Colours used by the subtree of `el`, following url(#id) references into <defs>. */
function colours(container: Element, el: Element, attrs = COLOUR_ATTRS, seen = new Set<Element>()): [number, number, number][] {
  if (seen.has(el)) return [];
  seen.add(el);
  const out: [number, number, number][] = [];
  for (const node of [el, ...el.querySelectorAll("*")]) {
    for (const a of node.attributes) {
      if (!attrs.includes(a.name)) continue;
      for (const t of colourTokens(a.value)) { const c = rgb(t); if (c) out.push(c); }
      for (const ref of a.value.matchAll(/url\(\s*#([^)\s]+)\s*\)/g)) {
        const target = container.querySelector(`[id="${ref[1]}"]`);
        if (target) out.push(...colours(container, target, COLOUR_ATTRS, seen));
      }
    }
    if (node.tagName.toLowerCase() === "stop") {
      for (const t of colourTokens(node.getAttribute("stop-color") ?? "")) { const c = rgb(t); if (c) out.push(c); }
    }
  }
  return out;
}

const mean = (cs: [number, number, number][]): [number, number, number] =>
  [0, 1, 2].map((i) => cs.reduce((s, c) => s + c[i]!, 0) / cs.length) as [number, number, number];

/** Gold-ish: warm yellow-orange hue with real saturation. */
function isGold([r, g, b]: [number, number, number]): boolean {
  const max = Math.max(r, g, b), min = Math.min(r, g, b);
  if (max < 90 || max - min < 50) return false;
  if (max !== r) return false;
  const hue = (60 * (g - b)) / (max - min);
  return hue >= 25 && hue <= 62;
}

/** True when the element or one of its ancestors is blurred (SVG feGaussianBlur filter or CSS blur). */
function blurred(container: Element, el: Element | null): boolean {
  for (let n = el; n && n !== container; n = n.parentElement) {
    const filter = `${n.getAttribute("filter") ?? ""} ${n.getAttribute("style") ?? ""} ${n.getAttribute("class") ?? ""}`;
    if (/blur/i.test(filter)) return true;
    for (const ref of filter.matchAll(/url\(\s*#([^)\s]+)\s*\)/g)) {
      if (container.querySelector(`[id="${ref[1]}"] feGaussianBlur`)) return true;
    }
  }
  return false;
}

const puppets = (c: Element) => [...c.querySelectorAll("[data-figure], [data-puppet]")];

const LIFE: ScenePicture = {
  kind: "life", setting: "village", era: "old", time: "day", season: "autumn", weather: "clear",
  figures: [{ role: "mother", age: 34 }, { role: "father", age: 38 }, { role: "child", age: 6 }, { role: "sibling", age: 1 }, { role: "patron", age: 82 }],
  props: ["hearth"],
};
const realmPicture = (realm: string): ScenePicture => ({ kind: "afterlife", realm, depth: 1, soul: { role: "underworld_service", rank: "clerk" } });
const CROSSING: ScenePicture = {
  kind: "crossing", setting: "city", era: "modern", time: "night", ghostly: true,
  figures: [{ role: "child", age: 12 }], soul: { role: "underworld_service", rank: "clerk" },
};

const SCENES: [string, ScenePicture][] = [
  ["Life scene with several Figures", LIFE],
  ["Afterlife Underworld Realm", realmPicture("ten_courts")],
  ["Afterlife Hell Realm", realmPicture("hell_1")],
  ["Afterlife Heavenly Court Realm", realmPicture("heaven")],
  ["crossing", CROSSING],
  ["bare untagged Picture", { kind: "life" }],
  ["unknown atlas names", { kind: "life", setting: "no_such_setting", era: "no_such_era", figures: [{ role: "no_such_role", age: 40 }], props: ["no_such_prop"] }],
];

describe("shadow-puppet stage probe", () => {
  setReducedMotion(false);

  test.each(SCENES)("%s renders the shared stage (screen, lamp, rail, gunungan, audience)", (_name, picture) => {
    setReducedMotion(false);
    const c = draw(picture);
    expect(c.querySelector("svg"), "the scene is an SVG").not.toBeNull();
    for (const [part, re] of [
      ["ivory screen", /screen/i], ["oil lamp", /lamp/i], ["rail", /rail|banana|trunk/i],
      ["gunungan", /gunungan/i], ["audience", /audience/i],
    ] as const) {
      expect(named(c, re).length, `${part} is part of every stage`).toBeGreaterThan(0);
    }
    expect(named(c, /gunungan/i).length, "a gunungan frames each side").toBeGreaterThanOrEqual(2);
  });

  test("Afterlife lamp colour per Realm: Underworld cold blue, Hell red, Heavenly Court gold", () => {
    setReducedMotion(false);
    const lamp = (picture: ScenePicture) => {
      const c = draw(picture);
      const cs = named(c, /lamp/i).flatMap((el) => colours(c, el));
      cleanup();
      expect(cs.length, "the lamp carries a colour").toBeGreaterThan(0);
      return mean(cs);
    };
    const [ur, ug, ub] = lamp(realmPicture("ten_courts"));
    const [hr, hg, hb] = lamp(realmPicture("hell_1"));
    const [gr, gg, gb] = lamp(realmPicture("heaven"));
    const [lr, lg, lb] = lamp(LIFE);
    expect(ub, "Underworld lamp is cold blue").toBeGreaterThan(ur);
    expect(hr, "Hell lamp is red").toBeGreaterThan(hg + 20);
    expect(hr, "Hell lamp is red").toBeGreaterThan(hb + 20);
    expect(gr, "Heavenly Court lamp is gold").toBeGreaterThan(gb + 20);
    expect(gg, "Heavenly Court lamp is gold").toBeGreaterThan(gb + 10);
    const keys = [[ur, ug, ub], [hr, hg, hb], [gr, gg, gb], [lr, lg, lb]].map((c) => c.map(Math.round).join(","));
    expect(new Set(keys).size, "each Realm lamp differs from the others and from a Life lamp").toBe(4);
  });

  test("crossing keeps the ghostly tint", () => {
    setReducedMotion(false);
    const ghost = draw(CROSSING).innerHTML;
    cleanup();
    const plain = draw({ ...CROSSING, ghostly: false }).innerHTML;
    expect(ghost).toMatch(/ghost/i);
    expect(ghost).not.toEqual(plain);
  });

  test("Life scene with several Figures: puppets with rods, perforations and gold edges at every age", () => {
    setReducedMotion(false);
    const c = draw(LIFE);
    const ps = puppets(c);
    expect(ps.length, "every Figure is a puppet").toBeGreaterThanOrEqual(LIFE.figures!.length);
    for (const p of ps) {
      const who = p.getAttribute("data-figure") ?? p.getAttribute("data-puppet");
      expect(named(p, /rod/i).length, `${who}: visible control rods`).toBeGreaterThan(0);
      const perforated = named(p, /perforat|ornament|hole/i).length > 0 || p.querySelector("mask, [mask], [fill-rule='evenodd']") !== null
        || [...p.querySelectorAll("[mask]")].length > 0;
      expect(perforated, `${who}: perforated ornament the lamp shines through`).toBe(true);
      const gold = named(p, /gold/i).length > 0 || colours(c, p, ["stroke", "style"]).some(isGold);
      expect(gold, `${who}: gold edges`).toBe(true);
    }
  });

  test("Life scene with several Figures: a near (sharp) and a far (blurred) puppet layer", () => {
    setReducedMotion(false);
    const c = draw(LIFE);
    const ps = puppets(c);
    expect(ps.some((p) => !blurred(c, p)), "some puppets are pressed to the screen, sharp").toBe(true);
    expect(ps.some((p) => blurred(c, p)), "some puppets are held back as blurred shadows").toBe(true);
  });

  test("prefers-reduced-motion off: the lamp flickers", () => {
    setReducedMotion(false);
    const c = draw(LIFE);
    const css = cssSources();
    const animated = c.querySelector("animate, animateTransform, animateMotion") !== null || /flicker/i.test(c.innerHTML) || /flicker/i.test(css);
    expect(animated, "the lamp has a flicker animation").toBe(true);
  });

  test("prefers-reduced-motion on: no motion", () => {
    setReducedMotion(true);
    for (const [, picture] of SCENES) {
      const c = draw(picture);
      expect(c.querySelector("animate, animateTransform, animateMotion"), `${picture.kind}: no SMIL animation under reduced motion`).toBeNull();
      cleanup();
    }
    const css = cssSources();
    if (/@keyframes|animation\s*:/.test(css)) {
      expect(css, "CSS animations are switched off under prefers-reduced-motion").toMatch(/prefers-reduced-motion/);
    }
    setReducedMotion(false);
  });
});

/** Every stylesheet under web/src (vitest runs from web/). */
function cssSources(): string {
  const walk = (dir: string): string[] =>
    !existsSync(dir) ? [] : readdirSync(dir).flatMap((n) => { const p = join(dir, n); return statSync(p).isDirectory() ? walk(p) : [p]; });
  return walk(join(process.cwd(), "src")).filter((p) => p.endsWith(".css")).map((p) => readFileSync(p, "utf8")).join("\n");
}
