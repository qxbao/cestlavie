import { carry, chicken, figureSex, kite, mortal, silhouette, soul, workGarb } from "./atlas/figures";
import { otherRealm, otherStyle } from "./atlas/otherRealms";
import { lookup } from "./atlas/pixels";
import { blessedRealm, courtThrone, realmFamily, shadowRealm, tormentRealm } from "./atlas/realms";
import { drawSetting, frontLine, mortalSky, type Place } from "./atlas/settings";
import { focals, overlays, props, seasonal, weather } from "./atlas/things";
import { detail } from "./atlas/detail";
import { finish, look, type Look } from "./lacquer";
import { Layer, Paint } from "./paint";
import type { ScenePicture } from "./picture";
import type { IndexedFrame } from "./raster";

/** The roles that share the Life's home (engine home.go isHousehold); everyone else stands far behind. */
const household = new Set(["mother", "father", "sibling", "child", "spouse", "partner"]);

function sceneLook(picture: ScenePicture, family: ReturnType<typeof realmFamily>): Look {
  if (picture.kind === "afterlife") return look(family ?? "shadow");
  const ghostly = picture.kind === "crossing" || !!picture.ghostly;
  const base = ghostly ? "ghost" : picture.time === "night" ? "night" : "day";
  const fog = picture.weather === "fog" ? 0.3 : picture.weather === "rain" || picture.weather === "snow" ? 0.12 : 0;
  const [r, g, b] = look(base).light;
  const dim = picture.weather === "rain" ? 0.86 : 1;
  return look(base, { fog, light: [r * dim, g * dim, b * dim] });
}

/** Where a child can fly a kite: outdoors, by day, in clear weather. */
const kiteSettings = new Set(["village", "stilt_house", "market"]);

/** The household in front (the Life second, a child between its parents), the people outside the home as small
 *  silhouettes behind; the line-up moves left when an event's focal object takes the right side. Working people
 *  wear their work and carry its tools; the first child out on a clear day flies a kite. */
function people(p: Paint, picture: ScenePicture, feet: number, centre: number, t: number) {
  const all = (picture.figures ?? []).map(({ role, age, sex, outfit }) =>
    ({ age, sex: sex || lookup(figureSex, role), outfit, far: !household.has(role) }));
  const near = all.filter((f) => !f.far);
  const self = picture.self ? [{ ...picture.self, outfit: picture.outfit, far: false }] : [];
  const line = [...near.slice(0, 1), ...self, ...near.slice(1)].slice(0, 6);
  const far = all.filter((f) => f.far).slice(0, Math.max(0, 8 - line.length));

  p.layer = Layer.back;
  far.forEach((figure, i) => {
    const x = Math.round(40 + ((i + 0.5) * 240) / far.length);
    p.shadow(x, 140, 4, 1);
    silhouette(p, x, 140, figure);
  });

  p.layer = Layer.actors;
  const outdoors = picture.kind !== "afterlife" && kiteSettings.has(picture.setting ?? "village") && picture.time !== "night"
    && (picture.weather ?? "clear") === "clear";
  let kiteFlown = false;
  const spacing = Math.min(30, 180 / Math.max(1, line.length));
  const start = centre - ((line.length - 1) * spacing) / 2;
  line.forEach((figure, i) => {
    const x = Math.round(start + i * spacing);
    const flies = outdoors && !kiteFlown && figure.age >= 5 && figure.age < 13;
    kiteFlown ||= flies;
    const dress = figure.outfit && figure.age >= 13 ? workGarb(figure.outfit, picture.era, picture.costume) : undefined;
    p.shadow(x + 2, feet, figure.age < 13 ? 5 : 8, 2);
    const body = mortal(p, x, feet, { ...figure, costume: picture.costume, face: x <= centre ? 1 : -1 },
      { ...dress, ...(flies ? { arm: "up" as const } : {}) });
    if (flies) kite(p, body, t);
    else if (dress) carry(p, x, body, figure.outfit, t);
  });
}

// The still frames last composed, by picture: a still frame is a pure function of its picture, and composing one at
// 640×360 costs well over a hundred milliseconds, so a re-render, the landing's cross-fade or a test that draws the
// same picture again takes the frame already made. Callers only read a frame (blit), never write it.
const stills = new Map<string, IndexedFrame>();
const STILLS_KEPT = 16;

/** Compose a Picture into a palette-indexed 320×180 sơn mài frame. `t` (seconds) animates water, flames, smoke,
 *  weather, lanterns and birds; t = 0 is the still frame. Unknown names fall back to a neutral scene. */
export function composeScene(picture: ScenePicture, t = 0): IndexedFrame {
  if (t !== 0) return composeFrame(picture, t);
  const key = JSON.stringify(picture);
  const kept = stills.get(key);
  if (kept) return kept;
  const frame = composeFrame(picture, 0);
  if (stills.size >= STILLS_KEPT) stills.delete(stills.keys().next().value as string);
  stills.set(key, frame);
  return frame;
}

function composeFrame(picture: ScenePicture, t: number): IndexedFrame {
  const p = new Paint();
  const afterlife = picture.kind === "afterlife";
  let family = afterlife ? realmFamily(picture.realm) ?? "shadow" : undefined;
  const ghostly = picture.kind === "crossing" || !!picture.ghostly;
  // A Realm outside the Underworld has its own backdrop (otherRealms.ts) and never the court's throne.
  const style = afterlife ? otherStyle(picture.realm) : undefined;
  const focal = style && picture.focal === "throne" ? undefined : lookup(focals, picture.focal);
  // Judgment in the Underworld is held at the court of Diêm Vương, whichever Realm the verdict sends the Soul to.
  const throneCourt = afterlife && !style && picture.focal === "throne";
  if (throneCourt) family = "shadow";

  if (afterlife) {
    if (style) otherRealm(p, t, style, picture.depth ?? Number(/^circle_(\d+)$/.exec(picture.realm ?? "")?.[1] ?? 0));
    else if (family === "torment") tormentRealm(p, t, picture.depth ?? 0, /^hell_\d+$/.test(picture.realm ?? ""));
    else if (family === "blessed") blessedRealm(p, t);
    else shadowRealm(p, t);
    if (throneCourt) courtThrone(p);
  } else {
    const place: Place = {
      setting: picture.setting, modern: picture.era === "modern", night: picture.time === "night",
      // The Indonesian backdrop represents tropical lowlands.
      season: picture.costume === "indonesian_batik" ? undefined : picture.season,
      weather: picture.weather, lettering: picture.costume?.startsWith("viet") ?? false,
      trade: picture.trade, t,
    };
    mortalSky(p, place);
    drawSetting(p, place);
    const farmyard = place.setting === "korean_town" ? !place.modern : !lookup(settingsDrawn, place.setting ?? "village");
    if (farmyard) {
      p.layer = Layer.actors;
      const peck = Math.floor(t * 1.3) % 3 === 0;
      chicken(p, 290, 172, -1, peck);
      chicken(p, 304, 176, 1, !peck && Math.floor(t * 1.7) % 2 === 0);
    }
    for (const name of picture.overlays ?? []) lookup(overlays, name)?.(p, t);
    seasonal(p, place.season, place.night, t);
  }

  const feet = afterlife ? 170 : frontLine(picture.setting);
  people(p, picture, feet, focal && !throneCourt ? 118 : 160, t);

  p.layer = Layer.actors;
  const slots = [64, 262, 212];
  let slot = 0;
  for (const name of picture.props ?? []) {
    if (slot === slots.length) break;
    const draw = lookup(props, name);
    if (!draw || name === picture.focal || (style && name === "throne")) continue;
    draw(p, slots[slot++]!, feet + 4, t);
  }
  if (focal && !throneCourt) focal(p, 236, feet + 4, t);

  const hasSoul = !!picture.soul || picture.kind === "crossing";
  if (hasSoul) {
    const crowded = (picture.figures?.length ?? 0) + (picture.self ? 1 : 0) > 0;
    const x = family === "torment" ? 128 : afterlife ? 160 : focal ? 92 : crowded ? 268 : 160;
    const bob = Math.sin(t * 1.5) * 2;
    p.layer = Layer.actors;
    p.shadow(x, feet + 6, 6, 1.5);
    soul(p, x, feet + 4 + bob, picture.soul ?? {}, ghostly && !afterlife, family === "torment" ? 24 : 30);
  }

  detail(p);
  if (!afterlife) weather(p, picture.weather, t);
  return finish(p, sceneLook(picture, family), t);
}

/** The named settings with their own scenery and no farmyard; any other name is drawn as a village. The Korean town keeps
 *  the farmyard among its old hanok and loses it among the modern blocks. */
const settingsDrawn: Readonly<Record<string, true>> = {
  city: true, stilt_house: true, western_street: true, indonesian_town: true, market: true, nordic_harbor: true,
  german_town: true, german_blocks: true,
};
