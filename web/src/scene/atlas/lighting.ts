import { farFigure, ink, palette, rgba, sprite, type Rgba } from "./pixels";

type RealmFamily = "shadow" | "torment" | "blessed";
interface Light {
  sky: number;
  horizon: number;
  ridge: number;
  terrain: number;
  ground: number;
  highlight: number;
}

const daylight = { sky: 0xbbccc4, horizon: 0xf0d5ae, ridge: 0x829e92, terrain: 0x597a70, ground: 0x40594e, highlight: 0xf2dec1 };
const moonlight = { sky: 0x263548, horizon: 0x54617a, ridge: 0x485870, terrain: 0x383c51, ground: 0x303149, highlight: 0xdbdfd1 };
const ghostlight = { sky: 0x435369, horizon: 0x8c9db4, ridge: 0x596b84, terrain: 0x46576d, ground: 0x343d52, highlight: 0xc3dbe3 };
const realmLight: Record<RealmFamily, Light> = {
  shadow: { sky: 0x364b6d, horizon: 0x6f88aa, ridge: 0x4d6283, terrain: 0x384969, ground: 0x303c55, highlight: 0xb5d9e6 },
  torment: { sky: 0x462433, horizon: 0xa24c50, ridge: 0x6f303b, terrain: 0x512c3b, ground: 0x372737, highlight: 0xfa9878 },
  blessed: { sky: 0xd0a46e, horizon: 0xf7d39b, ridge: 0xad8459, terrain: 0x8d664c, ground: 0x685445, highlight: 0xffedbc },
};

const terrainBySeason: Readonly<Record<string, readonly [number, number]>> = {
  spring: [0x597a70, 0x40594e], summer: [0x527255, 0x384f4d],
  autumn: [0x967459, 0x61494b], winter: [0xa9afb3, 0x697b89],
};

const circles = Array.from({ length: 9 }, (_, i) => [`circle_${i + 1}`, "torment"] as const);
const hells = Array.from({ length: 18 }, (_, i) => [`hell_${i + 1}`, "torment"] as const);
const realmFamilies = new Map<string, RealmFamily>([
  ["ten_courts", "shadow"], ["homeward_terrace", "shadow"], ["wrongly_dead", "shadow"], ["animal", "shadow"],
  ["hungry_ghosts", "torment"], ["asura", "torment"], ...hells, ...circles, ["jahannam", "torment"],
  ["heaven", "blessed"], ["ancestors", "blessed"], ["pure_land", "blessed"],
  ["paradise", "blessed"], ["jannah", "blessed"], ["valhalla", "blessed"],
  ["purgatory", "shadow"], ["limbo", "shadow"], ["toll_houses", "shadow"], ["barzakh", "shadow"], ["hel", "shadow"],
  ["shadow", "shadow"], ["torment", "torment"], ["blessed", "blessed"],
]);

export function realmFamily(realm?: string): RealmFamily | undefined {
  return realmFamilies.get(realm ?? "");
}

export function soulPalette(realm?: string, translucent = false): Rgba[] {
  const light = realmLight[realmFamily(realm) ?? "shadow"];
  const colours = palette.slice();
  colours[ink.soulShadow] = rgba(light.ground);
  colours[ink.soulMiddle] = rgba(light.horizon);
  colours[ink.soulLight] = rgba(light.highlight);
  return translucent ? colours.map(([r, g, b, a]) => [r, g, b, a ? 144 : 0]) : colours;
}

export const tones = {
  sky: farFigure + 1, horizon: farFigure + 2, ridge: farFigure + 3, terrain: farFigure + 4,
  ground: farFigure + 5, highlight: farFigure + 6,
};

function nightShade(day: number, night: number): number {
  const [r, g, b] = rgba(day);
  const [nr, ng, nb] = rgba(night);
  return ((r + nr * 3) >> 2) * 65536 + ((g + ng * 3) >> 2) * 256 + ((b + nb * 3) >> 2);
}

export function scenePalette(realm: string | undefined, ghostly: boolean, time?: string, season?: string): Rgba[] {
  const family = realmFamily(realm);
  const seasonTone = season && Object.hasOwn(terrainBySeason, season) ? terrainBySeason[season] : undefined;
  const base = time === "night" ? moonlight : daylight;
  const [terrain, ground] = seasonTone ?? [base.terrain, base.ground];
  const mortalLight = time === "night" && seasonTone
    ? { ...base, terrain: nightShade(terrain, base.terrain), ground: nightShade(ground, base.ground) }
    : { ...base, terrain, ground };
  const light = ghostly ? ghostlight : family ? realmLight[family] : mortalLight;
  const colours = ghostly ? soulPalette(realm).map(([r, g, b, a]): Rgba => [
    (r + 124) >> 1, (g + 160) >> 1, (b + 204) >> 1, a,
  ]) : soulPalette(realm);
  colours[farFigure] = rgba(0x252525);
  for (const name of Object.keys(tones) as (keyof typeof tones)[]) colours[tones[name]] = rgba(light[name]);
  return colours;
}

const bridge = sprite(
  "                cccccccccccc",
  "           cccccccccccccccccccccc",
  "        cccccccccccccccccccccccccccc",
  "     ddccccccccccccccccccccccccccccccdd",
  "  dddddddd                       dddddddd",
  " cccdd                             ddcccc",
  "cdddd                                 ddddc",
);
const pavilion = sprite(
  "                  fff",
  "                 fffff",
  "               fffffffff",
  "            fffffffffffffff",
  "   ftffffffffffffffffffftfffffff",
  "    rrrrrrrrrrrrrrrrrrrrrrrrrrr",
  "       ff    ff   ff    ff",
  "       ff    ff   ff    ff",
  "       ff    ff   ff    ff",
  "      ffffffffffffffffffff",
  "    ffffffffffffffffffffffff",
);
const ember = sprite("        t", "       tt", "   r  tttr   t", "  rtt ttrrr rt", "  rrrrrrrrtttr", "   rrrrrrrrrr");

export const realmScenery = {
  shadow: [[83, 103, bridge], [204, 100, bridge]],
  blessed: [[48, 90, pavilion], [141, 81, pavilion], [250, 98, pavilion]],
  torment: [[35, 110, ember], [103, 99, ember], [202, 112, ember], [263, 96, ember]],
} as const;
