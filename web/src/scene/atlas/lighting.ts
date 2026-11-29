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

const daylight = { sky: 0xb2c8c0, horizon: 0xe2d5b4, ridge: 0x7c9b91, terrain: 0x658476, ground: 0x496458, highlight: 0xf2ebcc };
const moonlight = { sky: 0x2a394f, horizon: 0x64788a, ridge: 0x495c73, terrain: 0x424b62, ground: 0x353d54, highlight: 0xc7e0e1 };
const ghostlight = { sky: 0x45566c, horizon: 0x869fb1, ridge: 0x60768c, terrain: 0x4b6074, ground: 0x3c485e, highlight: 0xc6e0e1 };
const realmLight: Record<RealmFamily, Light> = {
  shadow: { sky: 0x354968, horizon: 0x7898b0, ridge: 0x496382, terrain: 0x3d536f, ground: 0x35445d, highlight: 0xc2e1e5 },
  torment: { sky: 0x542c37, horizon: 0xb65f52, ridge: 0x874450, terrain: 0x643b47, ground: 0x472f3e, highlight: 0xf8ab7a },
  blessed: { sky: 0xcc9c64, horizon: 0xf4d49c, ridge: 0xbb936b, terrain: 0xa07b5f, ground: 0x765947, highlight: 0xffedc0 },
};

const terrainBySeason: Readonly<Record<string, readonly [number, number]>> = {
  spring: [0x658476, 0x496458], summer: [0x5f7f58, 0x425a4f],
  autumn: [0x987963, 0x6f5450], winter: [0xa7b4b5, 0x72868e],
};

const circles = Array.from({ length: 9 }, (_, i) => [`circle_${i + 1}`, "torment"] as const);
const hells = Array.from({ length: 18 }, (_, i) => [`hell_${i + 1}`, "torment"] as const);
const realmFamilies = new Map<string, RealmFamily>([
  ["ten_courts", "shadow"], ["homeward_terrace", "shadow"], ["wrongly_dead", "shadow"], ["animal", "shadow"],
  ["hungry_ghosts", "torment"], ["asura", "torment"], ...hells, ...circles, ["jahannam", "torment"],
  ["heaven", "blessed"], ["ancestors", "blessed"], ["pure_land", "blessed"],
  ["paradise", "blessed"], ["jannah", "blessed"], ["valhalla", "blessed"], ["gan_eden", "blessed"],
  ["purgatory", "shadow"], ["limbo", "shadow"], ["toll_houses", "shadow"], ["barzakh", "shadow"], ["hel", "shadow"], ["gehinnom", "shadow"], ["sheol", "shadow"],
  ["yamapuri", "shadow"], ["pretaloka", "shadow"], ["patala", "shadow"], ["naraka", "torment"],
  ["pitrloka", "blessed"], ["svarga", "blessed"], ["brahmaloka", "blessed"],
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
  "                  d   d   d",
  "            d   dvddvddvddvdd   d",
  "        d   ddddvdvdvdvdvdvdddd   d",
  "    d   ddddvcvvcvvcvvcvvcvvcvcvddd   d",
  "   dddddvcccccccccccccccccccccccccvddddd",
  "  dvvcccccccccccccccccccccccccccccccccvvd",
  "  dcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdd",
  "  ddddcccdcdc                  cdcdccddddd",
  "  ddcdccdcc                      dccdcccddd",
  "  dccddc                           dccdccdd",
  "  ddddd                             ddddddd",
  "     cccvc                         dccvcc",
);
const courtGate = sprite(
  "                    v",
  "                   vdv",
  "                ddvvdvvdd",
  "        ddddddddvvdddddvvdddddddd",
  "     ddvvvvcvccdvdcvdcvddcvccvvvvdd",
  "   ddvccccccdddddddddddddddccccccvvdd",
  "    ddddddddddcccccccccccdddddddddd",
  "       #ddv#dvvvvcvcvvvvvd#vdd#",
  "       #ddv#dddddvvvddddd#vdd#",
  "       #dvv##   dvcvd   ##vvd#",
  "       #dvvd#           #dvvd#",
  "       #dvvd#           #dvvd#",
  "       #dvvd#           #dvvd#",
  "       #ddvd#           #dvdd#",
  "      ddddddd           ddddddd",
  "     ddvdddddd         ddddddvdd",
);
const pavilion = sprite(
  "                 f",
  "               ftttf",
  "             ftffffftf",
  "          fftffffffffffftff",
  "  ff  fffttffftffftffftffttfff  ff",
  "   ftffffftffftffftffftffftfffftf",
  "    fffffffffffffffffffffffffff",
  "       frrfrrrfrrrfrrrfrrrfrrf",
  "          fnw  w  fnf  w  wnf",
  "          fnf  w  fnf  w  fnf",
  "          fnfnnnn fnf nnnnfnf",
  "          fnfnfnn fnf nnfnfnf",
  "          fnfnnnn fnf nnnnfnf",
  "         ffffwwwwwfffwwwwwffff",
  "       fffffffnnnnnnnnnffffffff",
  "     ffffffnnnnnnnnnnnnnnnfffffff",
);
const cloudBank = sprite(
  "                  ww",
  "          w   wwww3w",
  "      wwww3www3www3wwww",
  "  wwww3wwww3wwww3wwwwww     ww",
  "  33333wwww33333333ww333  ww333w",
  "    f333333333333333333333333f",
  "        f33333333333333ffff",
);
const basalt = sprite(
  "           b",
  "          bjb",
  "      b  bjb#",
  "     bjb bjb#  b",
  "     bjbbbjr# bjb",
  "     bjjbjjr#bjrb",
  "    bbjjbjjtbjjr#",
  "    bjjjjjjrbjjr#  b",
  "   bjjbjbjrbjjb#  bjb",
  "   bjbjbjtbjjb## bjrb",
  "  bjjbjbjrjjb### bjr#",
  "  bjjbjbjjjjb###bjrb#",
  " bjbjjbjjrjb###bjrb#",
  " bjjbjrjb#####bjr###",
  "bjbjjrjb###  bjb###",
  "bjjjjjb#############b",
  "bbbbbbbbbbbrbbrbbrbbb",
);
const ember = sprite(
  "               t",
  "       r      tr",
  "      rt  r   rtt     t",
  "   r rtt  tr rtrt    tr",
  "   trrttrttrtrrttr  trtr",
  "  brrrtwtrrttwtrrttrrttr",
  " bjbrrtttrrttrrrbrrrrrrb",
  " bjbrrrbbbrrrrbrbrrbrbbb",
  "  bbbbbbbbrrbbrrbbbbbbbb",
  "      bbbbbbbbbbb",
);

export const realmScenery = {
  shadow: [[28, 87, courtGate], [138, 82, courtGate], [248, 86, courtGate], [71, 103, bridge], [202, 103, bridge]],
  blessed: [[24, 74, cloudBank], [258, 76, cloudBank], [48, 90, pavilion], [140, 81, pavilion], [238, 90, pavilion], [95, 102, cloudBank], [190, 104, cloudBank]],
  torment: [[46, 87, basalt], [111, 94, basalt], [199, 86, basalt], [262, 91, basalt], [27, 114, ember], [98, 108, ember], [215, 111, ember], [270, 108, ember]],
} as const;
