/// <reference types="node" />
// Loại đầu vào: silhouette atlas location (web/src/scene/atlas), renderer source outside the atlas, Territory ids of content/world/world.yml, Realm ids of content/afterlife/realms.yml, pixel-art rendering hints
//
// Black-box probe of the phase 8a layout rule on the files written: the silhouette part atlas lives
// apart from the renderer (web/src/scene/atlas), the renderer has no Territory- or Realm-specific
// code paths (no Territory/Realm id literal outside the atlas) and draws SVG without pixel-art hints.
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, test } from "vitest";

// vitest runs from web/ (`pnpm --dir web test`); the repository root is one level up.
const root = join(process.cwd(), "..");
const sceneDir = join(root, "web", "src", "scene");

function walk(dir: string): string[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name);
    return statSync(p).isDirectory() ? walk(p) : [p];
  });
}

const isSource = (p: string) => /\.(ts|tsx)$/.test(p) && !/\.test\.(ts|tsx)$/.test(p);
const isAtlas = (p: string) => /[\\/]scene[\\/]atlas([\\/]|\.(ts|tsx)$)/.test(p);
const sources = walk(sceneDir).filter(isSource);
const atlas = sources.filter(isAtlas);
const renderer = sources.filter((p) => !isAtlas(p));

function ids(file: string): string[] {
  const text = readFileSync(join(root, "content", file), "utf8");
  return [...text.matchAll(/^ {2}- id: ([a-z0-9_]+)\s*$/gm)].map((m) => m[1] ?? "");
}

/** String literals in a source file that equal one of the ids. */
function idLiterals(file: string, idList: string[]): string[] {
  const text = readFileSync(file, "utf8");
  return idList.filter((id) => new RegExp(`["'\`]${id}["'\`]`).test(text));
}

describe("scene atlas probe", () => {
  test("silhouette atlas location (web/src/scene/atlas)", () => {
    expect(atlas.length, "web/src/scene/atlas must hold the silhouette part atlas").toBeGreaterThan(0);
  });

  test("renderer source outside the atlas", () => {
    expect(renderer.length, "the scene renderer must live in web/src/scene, outside the atlas").toBeGreaterThan(0);
    const all = sources.map((p) => readFileSync(p, "utf8")).join("\n");
    expect(all, "the scene is drawn as SVG").toMatch(/<svg|createElementNS|"svg"/);
  });

  test("Territory ids of content/world/world.yml", () => {
    const territories = ids("world/world.yml");
    expect(territories).toHaveLength(9);
    for (const p of renderer) expect(idLiterals(p, territories), `${p} must not branch on Territories`).toEqual([]);
  });

  test("Realm ids of content/afterlife/realms.yml", () => {
    const realms = ids("afterlife/realms.yml");
    expect(realms.length).toBeGreaterThan(0);
    for (const p of renderer) expect(idLiterals(p, realms), `${p} must not branch on Realms`).toEqual([]);
  });

  test("pixel-art rendering hints", () => {
    for (const p of sources) {
      expect(readFileSync(p, "utf8"), `${p} must not render as pixel art`).not.toMatch(/pixelated|crispEdges|crisp-edges/);
    }
  });
});
