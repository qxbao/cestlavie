import { sprite, type Sprite } from "./pixels";

export type AgeBand = "child" | "teen" | "adult" | "elder";

const child = [
  "     #sss#", "    #sssss#", "    #sssss#", "    #sssss#", "    #sssss#",
  "     #sss#", "     #sss#", "     #s#s#", "     #s#s#", "     ## ##",
];
const teen = [
  "    #sssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#",
  "   #sssssss#", "   #sssssss#", "    #sssss#", "    #sssss#", "    #sssss#",
  "    #s# #s#", "    #s# #s#", "    #s# #s#", "    #s# #s#", "    ### ###",
];
const adult = [
  "    #sssss#", "   #sssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#",
  "  #sssssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#",
  "   #sssssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#",
  "   #ss# #ss#", "   #ss# #ss#", "   #ss# #ss#", "   #ss# #ss#", "   #ss# #ss#",
  "   #ss# #ss#", "   #### ####",
];
const elder = [
  "    #sssss#", "   #sssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#",
  "  #sssssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#", "   #sssssss#",
  "   #sssssss#", "   #sssssss#", "    #sssss#", "    #sssss#", "    #sssss#",
  "    #s# #s#", "    #s# #s#", "    #s# #s#", "    #s# #s#", "    ### ###",
];
export const bodies = { child: sprite(...child), teen: sprite(...teen), adult: sprite(...adult), elder: sprite(...elder) };

const shortHair = sprite(
  "    hhhhh", "   hh###hh", "   hhhsshh", "   hsws ssh", "   hssssk#", "   #skssk#",
  "    #sss#", "     #s#", "     #s#",
);
const longHair = sprite(
  "    hhhhh", "   hh###hh", "  hhhhsshhh", "  hhhws ssh", "  hhssskshh", "  hhsksskhh",
  "   h#sss#h", "   hh#s#hh", "    h#s#h",
);
const greyHair = sprite(
  "    ddddd", "   dd###dd", "   dddssdd", "   dsws ssd", "   dskkskd", "   d#sskkd",
  "    #ssk#", "     #s#", "     #s#",
);
const greyBun = sprite(
  "     ddd", "    ddddd", "   dddssdd", "  dhsws sshd", "   dskkskd", "   d#sskkd",
  "    #ssk#", "     #s#", "     #s#",
);
export const faces = { shortHair, longHair, greyHair, greyBun };

const garmentShapes = {
  child: { body: child, sleeve: 4, hem: 6 },
  teen: { body: teen, sleeve: 6, hem: 9 },
  adult: { body: adult, sleeve: 8, hem: 14 },
  elder: { body: elder, sleeve: 8, hem: 14 },
};
type Costume = readonly [fabric: string, shade: string, trim: string, trousers: string, cut: "robe" | "jacket" | "wrap"];
const patterns: Readonly<Record<string, Costume>> = {
  viet_old: ["c", "g", "f", "e", "robe"],
  viet_modern: ["d", "c", "w", "g", "jacket"],
  qing: ["a", "b", "f", "h", "robe"],
  china_modern: ["6", "g", "w", "e", "jacket"],
  indian: ["r", "a", "t", "j", "wrap"],
  russian: ["j", "n", "b", "e", "jacket"],
  western_old: ["m", "h", "w", "h", "jacket"],
};

function garment(band: AgeBand, [fabric, shade, trim, trousers, cut]: Costume): Sprite {
  const { body, sleeve, hem } = garmentShapes[band];
  return sprite(...body.map((row, y) => [...row].map((pixel, x) => {
    if (pixel !== "s") return " ";
    if (y === sleeve && (x <= 3 || x >= 11)) return " ";
    if (y >= hem + 2 || (cut === "jacket" && y > sleeve)) return trousers;
    if (y <= 2 && (x === 6 || x === 8) || cut === "wrap" && x === 9 - y % 6) return trim;
    if (cut === "robe" && y === sleeve) return trim;
    return x < 7 ? fabric : shade;
  }).join("")));
}

function costumeLayers(pattern: Costume): Readonly<Record<AgeBand, Sprite>> {
  return { child: garment("child", pattern), teen: garment("teen", pattern), adult: garment("adult", pattern), elder: garment("elder", pattern) };
}

export const defaultOutfit = costumeLayers(["g", "y", "d", "e", "jacket"]);
export const outfits: Readonly<Record<string, Readonly<Record<AgeBand, Sprite>>>> = Object.fromEntries(
  [...Object.entries(patterns).map(([name, pattern]) => [name, costumeLayers(pattern)]), ["western_modern", defaultOutfit]],
);

const spirit = sprite(
  "      xxxx", "    xxzzzzxx", "   xyzzzzzzzx", "   xyxyzyxyyx", "   xyxzzzxxyx",
  "   xyzzzzzzyx", "   xyyyyyyyyx", "   xyyyyyyyyx", "   xyyyyyyyxx", "   xyyyyyx x",
  "   xyyyxx", "    xxx",
);
const mantle = sprite(
  "      xxxxx", "    xxzzzzzxx", "   xyzzzzzzzyx", "   xyzzxzxzyx", "   xyzzzzzyyx",
  "    xyyyyyyx", "   xxyyyyyyxx", "  xyyyyyyyyyyx", "  xyyyyyyyyyyx", "  xyyyyyyyyyyx",
  "   xyyyyyyyyx", "   xyyyyyyyyx", "   xyyyyyyyyx", "   xyyyyyyyyx", "   xyyyyyyyyx",
  "   xyyyyyyyyx", "   xxxxxxxxxx",
);

interface RoleArt { body: Sprite; badge?: Sprite }
export const wanderingSpirit: RoleArt = { body: spirit };
export const roleSprites: Readonly<Record<string, RoleArt>> = {
  underworld_service: { body: mantle, badge: sprite("  777", "  7w7", "  7w7", "  777") },
  folk_deities: { body: mantle, badge: sprite("   o", "  oyo", " oyyyo", "   o") },
  heavenly_court: { body: mantle, badge: sprite(" f f f", " fffff", "  fwf", "   f") },
  heaven_host: { body: mantle, badge: sprite("0    0", "00  00", " 0000", "  00") },
  purgatory_penance: { body: mantle, badge: sprite("  1 1", " 1 1 1", "  1 1", " 1 1") },
  hell_hierarchy: { body: mantle, badge: sprite("r   r", " r r", "  r", " r r") },
  jannah_garden: { body: mantle, badge: sprite(" pp pp", "pppppp", " pppp", "  pp") },
  jahannam_cleansing: { body: mantle, badge: sprite("  t", "  rr", " rtrr", "  rr") },
  valkyrie_path: { body: mantle, badge: sprite("  w  f", " ww f", "  wf", "  r", " r") },
  draugr_barrow: { body: mantle, badge: sprite(" 6  6", " 6666", " 6h66", " 6666") },
};
export const rankMarkers = {
  middle: sprite("   xxxxxx", "  xyyyyyyx", "  xyyyyyyx", "  xxxxxxxx"),
  high: sprite("   xxxxxx", "  xyyyyyyx", "  xyyyyyyx", "  ffffffff"),
  reigning: sprite("   ffffff", " ff      ff", "   ffffff"),
};

export const figureSex: Readonly<Record<string, string>> = {
  mother: "female", spouse: "female", grandmother: "female", daughter: "female",
};
