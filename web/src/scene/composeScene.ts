import { focals, pixelOverlays, props, settings } from "./atlas/diorama";
import { realmFamily, realmScenery, scenePalette, tones } from "./atlas/lighting";
import { figureSex } from "./atlas/people";
import { farFigure, ink, lookup } from "./atlas/pixels";
import { drawHuman, drawSoul } from "./drawPeople";
import type { ScenePicture } from "./picture";
import { frame, rect, stamp, type IndexedFrame } from "./raster";

const width = 320;
const height = 180;

function landscape(target: IndexedFrame, picture: ScenePicture) {
  const { setting, era, realm, depth = 0, weather, time } = picture;
  const family = realmFamily(realm);
  const material = lookup(settings, setting) ?? settings.village;
  target.pixels.fill(tones.sky);
  rect(target, 0, 51, width, 56, tones.horizon);

  // Stacked bands and stair-step contours give each backdrop depth on the grid.
  for (let x = 0; x < width; x += 4) {
    const crest = 70 - Math.abs(x % 112 - 56) / 4;
    const ridge = family === "torment" ? 88 - (x % 32) : 58 + Math.floor(crest / 4) * 2;
    rect(target, x, ridge, 4, 111 - ridge, tones.ridge);
  }
  rect(target, 0, 108, width, 32, tones.terrain);
  rect(target, 0, 140, width, 40, tones.ground);
  const river = material.water || family === "shadow";
  for (let y = 109; y < height; y += 6) {
    const left = river ? 12 : 100 - (y - 109);
    const span = river ? width - 24 : width - left * 2;
    rect(target, left, y, span, river ? 2 : 4, river ? ink.water : tones.terrain);
    for (let x = (y * 7) % 31; x < width; x += 40) {
      rect(target, x, y + 3, river ? 12 : 4, 1, river ? tones.ridge : tones.terrain);
    }
  }

  const backdrop = family ? realmScenery[family] : material[era === "modern" ? "modern" : "old"];
  for (const [x, y, art] of backdrop) stamp(target, art, x, y);
  if (family) {
    for (let tier = 0; tier < Math.min(18, depth); tier++) {
      const y = 102 + tier * 2;
      const x = 64 - tier * 3;
      rect(target, x, y, 2 * (160 - x), 1, family === "torment" ? ink.ember : tones.ridge);
    }
  }
  if (!family && (weather === "clear" || !weather)) {
    const y = time === "night" ? 23 : 30;
    rect(target, 244, y, 12, 16, tones.highlight);
    rect(target, 242, y + 3, 16, 10, tones.highlight);
    if (time === "night") rect(target, 251, y - 1, 10, 11, tones.sky);
  }
}

function precipitation(target: IndexedFrame, weather?: string) {
  if (weather === "fog") {
    for (let y = 53; y < 120; y += 12) rect(target, (y * 13) % 54, y, 242, 2, tones.horizon);
  }
  if (weather === "rain" || weather === "snow") {
    for (let i = 0; i < 44; i++) {
      const x = (i * 53) % width;
      const y = (i * 23 + i * i) % 119;
      rect(target, x, y, weather === "snow" ? 2 : 1, weather === "rain" ? 5 : 2, tones.highlight);
    }
  }
}

/** The roles that share the Life's home (engine home.go isHousehold); everyone else is drawn far. */
const household = new Set(["mother", "father", "sibling", "child", "spouse", "partner"]);

/** Compose a Picture into an opaque, palette-indexed 320×180 frame. */
export function composeScene(picture: ScenePicture): IndexedFrame {
  const ghostly = picture.kind === "crossing" || !!picture.ghostly;
  const target = frame(width, height, scenePalette(picture.realm, ghostly, picture.time, picture.season));
  landscape(target, picture);
  precipitation(target, picture.weather);

  for (const name of picture.overlays ?? []) {
    for (const [x, y, art] of lookup(pixelOverlays, name) ?? []) stamp(target, art, x, y);
  }

  // The household stands in the front row in colour, with the Life itself second (a child between its parents), so a
  // Life living alone is not an empty street; the people outside the home (friends, a patron, an enemy) stand
  // behind as far silhouettes.
  const all = (picture.figures ?? []).map(({ role, age, sex }) => ({ age, sex: sex || lookup(figureSex, role), far: !household.has(role) }));
  const near = all.filter((f) => !f.far);
  const self = picture.self ? [{ ...picture.self, far: false }] : [];
  const figures = [...near.slice(0, 1), ...self, ...near.slice(1), ...all.filter((f) => f.far)].slice(0, 8);
  const back = (i: number) => figures[i]!.far;
  const focal = lookup(focals, picture.focal);
  const hasSoul = !!picture.soul || picture.kind === "crossing";
  const spacing = Math.min(52, 244 / Math.max(1, figures.length));
  const start = 160 - Math.floor((figures.length - 1) * spacing / 2);
  const figureX = (i: number) => Math.round(start + i * spacing);
  figures.forEach(({ age, sex }, i) => {
    if (back(i)) drawHuman(target, figureX(i), 123, { age, sex, costume: picture.costume }, farFigure);
  });

  let propSlot = 0;
  for (const name of picture.props ?? []) {
    if (propSlot === 3) break;
    const prop = lookup(props, name);
    if (prop && name !== picture.focal) stamp(target, prop, 43 + 103 * propSlot++, 148);
  }

  figures.forEach(({ age, sex }, i) => {
    if (!back(i)) drawHuman(target, figureX(i), 153, { age, sex, costume: picture.costume });
  });
  if (focal) stamp(target, focal, 160 - Math.floor(focal.width / 2), 139);
  if (hasSoul) drawSoul(target, ghostly || focal ? 110 : 160, 145, picture.soul ?? {}, ghostly);
  return target;
}
