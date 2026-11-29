import { lookup, palette, paletteIndex, sprite, type Sprite } from "./pixels";

export type AgeBand = "child" | "teen" | "adult" | "elder";

const child = [
  "     #sss#", "    #sssss#", "    #sssss#", "    #sssss#", "    kssssk",
  "     #sss#", "     #sss#", "     #s#s#", "     #s#s#", "    #1# #1#",
];
const teen = [
  "    #sssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#",
  "   #sssssss#", "   kssssssk#", "    #sssss#", "    #sssss#", "    #sssss#",
  "    #s# #s#", "    #s# #s#", "    #s# #s#", "    #s# #s#", "   #10# #01#",
];
const adult = [
  "    #sssss#", "   #sssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#",
  "  #sssssssss#", "  #sssssssss#", "  #sssssssss#", "  ksssssssssk", "  #ksssssssk#",
  "   #sssssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#", "   #sssssss#",
  "   #ss# #ss#", "   #ss# #ss#", "   #ss# #ss#", "   #ss# #ss#", "   #ss# #ss#",
  "   #ss# #ss#", "  #100# #001#",
];
const elder = [
  "    #sssss#", "   #sssssss#", "  #sssssssss#", "  #sssssssss#", "  #sssssssss#",
  "  #sssssssss#", "  #sssssssss#", "  #sssssssss#", "  ksssssssssk", "   #sssssss#",
  "   #sssssss#", "   #sssssss#", "    #sssss#", "    #sssss#", "    #sssss#",
  "    #s# #s#", "    #s# #s#", "    #s# #s#", "    #s# #s#", "   #22# #22#",
];
export const bodies = { child: sprite(...child), teen: sprite(...teen), adult: sprite(...adult), elder: sprite(...elder) };

const shortHair = sprite(
  "    hh##h", "   hhhjhhhh", "   hjhhshh", "   hh4ss0h", "   h#0ss0kh",
  "    #s4sk#", "    #k5kk#", "     #sk#", "     #sk#",
);
const longHair = sprite(
  "    hhh##", "   hjjhhhhh", "  hjhh4shhhh", "  hhh4sshjhh", "  hh0ss0kjhh",
  "  hjhs4skhh", "   hhks5khh", "   hj#sk#hh", "    h#sk#h",
);
const greyHair = sprite(
  "    9uuud", "   u9uuuud", "   u9ksskdu", "   uk4sskdu", "   d#0ss0kd",
  "    #k4kdd", "    #02d2#", "     #kk#", "     #sk#",
);
const greyBun = sprite(
  "     9uu", "    ud9ud", "   u9uddd", "  ud44suddu", "  ud0ss0kddu",
  "   udkskdu", "    #k5kk#", "     #kk#", "     #sk#",
);
export const faces = { shortHair, longHair, greyHair, greyBun };

const garmentShapes = {
  child: { body: child, sleeve: 4, hem: 6 },
  teen: { body: teen, sleeve: 6, hem: 9 },
  adult: { body: adult, sleeve: 8, hem: 14 },
  elder: { body: elder, sleeve: 8, hem: 14 },
};
type Cut = "robe" | "jacket" | "wrap";
type Costume = readonly [fabric: string, shade: string, trim: string, trousers: string, cut: Cut];
export type GarmentLayers = Readonly<Record<AgeBand, Sprite>>;
const defaultPattern: Costume = ["g", "d", "u", "e", "jacket"];
const patterns: Readonly<Record<string, Costume>> = {
  viet_old: ["c", "g", "f", "e", "robe"],
  viet_modern: ["d", "v", "w", "g", "jacket"],
  qing: ["a", "b", "f", "h", "robe"],
  china_modern: ["6", "g", "u", "e", "jacket"],
  indian: ["r", "a", "t", "j", "wrap"],
  russian: ["j", "n", "b", "e", "jacket"],
  western_old: ["m", "h", "w", "h", "jacket"],
};

const costumeDetails: Readonly<Record<string, readonly string[]>> = {
  viet_old: [
    "f   f", " ff  ", "  gf ", "  gc ", "   c ", "   f ", "   c ", "   f ", "fffff",
  ],
  viet_modern: [
    "w   w", " wdw ", "  g  ", "  uww", "  gvd", "  u  ", "  g  ", " d gv",
  ],
  qing: [
    " fff ", "  f  ", "  bff", "  b  ", "  bff", "  b  ", "  bff", "  b  ", "ffbff",
  ],
  china_modern: [
    " uuu ", "  g  ", " uu  ", "  g  ", "  guu", "  g  ", "uuguu", "  g  ",
  ],
  indian: [
    "   ft", "  ft ", " ft  ", "ft   ", "f r  ", "f  r ", "f   r", "ftttt",
  ],
  russian: [
    " bbb ", " fb  ", " br  ", " fb  ", " br  ", " fb  ", "nnnnn", "  b  ",
  ],
  western_old: [
    "w w w", " wkw ", "  k  ", " mfm ", "  h  ", "  f  ", "h m h",
  ],
  western_modern: [
    "u   u", " u u ", "  d  ", "  ug ", "  d  ", "  u  ", " g d ",
  ],
};

function garment(band: AgeBand, [fabric, shade, trim, trousers, cut]: Costume, detail?: readonly string[]): Sprite {
  const { body, sleeve, hem } = garmentShapes[band];
  return sprite(...body.map((row, y) => [...row].map((pixel, x) => {
    if (pixel !== "s") return " ";
    if (y === sleeve && (x <= 3 || x >= 11)) return " ";
    const stitch = detail?.[y]?.[x - 5];
    if (stitch && stitch !== " ") return stitch;
    if (y >= hem + 2 || (cut === "jacket" && y > sleeve)) return trousers;
    if (y <= 2 && (x === 6 || x === 8) || cut === "wrap" && x === 9 - y % 6) return trim;
    if (cut === "robe" && y === sleeve) return trim;
    return x < 7 ? fabric : shade;
  }).join("")));
}

function costumeLayers(pattern: Costume, detail?: readonly string[]): GarmentLayers {
  return {
    child: garment("child", pattern, detail),
    teen: garment("teen", pattern, detail),
    adult: garment("adult", pattern, detail),
    elder: garment("elder", pattern, detail),
  };
}

export const defaultOutfit = costumeLayers(defaultPattern, costumeDetails.western_modern);
export const outfits: Readonly<Record<string, GarmentLayers>> = Object.fromEntries(
  [
    ...Object.entries(patterns).map(([name, pattern]) => [name, costumeLayers(pattern, costumeDetails[name])]),
    ["western_modern", defaultOutfit],
  ],
);

type WorkCut = readonly [cut: Cut, ...detail: string[]];

// These four palette slots are recoloured on work portraits. Faces and bodies use other slots.
const workInks = ["a", "b", "c", "e"] as const;
const workSlots = workInks.map(paletteIndex);
const workPatterns: Readonly<Record<string, { old: WorkCut; modern: WorkCut }>> = {
  farmer: {
    old: ["wrap", "    c", "   cb", "  cb ", " cb  ", "cb   ", "b c  ", "ccccc", "  b  "],
    modern: ["jacket", "c   c", "cb bc", "ccccc", "caaac", "caeac", "caaac", "bbbbb"],
  },
  worker: {
    old: ["jacket", " aaa ", " eee ", "eaaae", "eabab", "eaaae", "eeeee", "b   b"],
    modern: ["jacket", "b c b", "  c  ", "bc  b", " cccc", "c c c", "c c c", "bbbbb"],
  },
  office: {
    old: ["robe", "cc cc", "  c  ", "  b  ", "  c  ", "  b  ", "  c  ", "b   b", "ccbcc"],
    modern: ["jacket", "cc cc", " cbc ", "  e  ", "  eac", "  ecc", "  b  ", "a   a"],
  },
  trader: {
    old: ["wrap", "c   c", " c c ", "  c  ", " cbc ", "cbbbc", " ebb ", "aaaaa", " c c "],
    modern: ["jacket", " cca ", "cbbbc", "ccccc", "c   c", "ccec ", "cabcc", "cbbbc"],
  },
  soldier: {
    old: ["robe", "ccccc", "a  cb", "a cb ", "acb a", "cbaba", "eecee", "  b  ", "bbbbb"],
    modern: ["jacket", "eebee", "c c c", "b c b", "ccbcc", "a c a", "ccc  ", "eebee"],
  },
  clergy: {
    old: ["robe", "c   c", "c b c", "c b c", "c   c", "ccccc", "b   b", "c   c", "c   c"],
    modern: ["robe", " ccc ", "  c  ", " bcb ", "  c  ", "  c  ", "eecee", "  c  ", "  c  "],
  },
  healer: {
    old: ["wrap", "  c  ", "  c  ", " ccc ", "  c  ", "bbbbb", "eaeae", "eaeae", "bbbbb"],
    modern: ["jacket", "c   c", " c c ", "  c  ", "cc cc", "  cec", "  cbc", " bcb "],
  },
  student: {
    old: ["robe", "ccccc", " c c ", "  c  ", "ee ee", "eb be", "ee ee", "  c  ", "bbbbb"],
    modern: ["jacket", "ccccc", " ccc ", "  e  ", "  ebc", "  ec ", "  e  ", "ccccc"],
  },
  underworld: {
    old: ["wrap", "ccccc", "eebee", "ebbec", "ebec ", "eec  ", "ec   ", "bbbbb"],
    modern: ["jacket", "e   e", " e e ", "  b  ", "e b e", "e b e", "ebbbe", "  b  "],
  },
  artist: {
    old: ["robe", "c   c", " cbc ", "  c  ", " c c ", "c b c", " b b ", "c   c", "ccbcc"],
    modern: ["wrap", "abcba", " bcba", "  cba", "e  ba", "ee  a", "ee c ", "bc  b", "b   c"],
  },
};

const workOutfits = Object.fromEntries(Object.entries(workPatterns).map(([name, cuts]) => {
  const [oldCut, ...oldDetail] = cuts.old;
  const [modernCut, ...modernDetail] = cuts.modern;
  return [name, {
    old: costumeLayers([...workInks, oldCut], oldDetail),
    modern: costumeLayers([...workInks, modernCut], modernDetail),
  }];
}));

export function workOutfit(name: string, era?: string): GarmentLayers | undefined {
  return lookup(workOutfits, name)?.[era === "modern" ? "modern" : "old"];
}

export function workOutfitPalette(costume?: string) {
  const tint = lookup(patterns, costume) ?? defaultPattern;
  return palette.map((colour, index) => {
    const symbol = tint[workSlots.indexOf(index)];
    return symbol === undefined ? colour : palette[paletteIndex(symbol)] ?? colour;
  });
}

const spirit = sprite(
  "       xxx", "     xxzzzxx", "    xzzzyyyxx", "   xzzyyyyyyxx", "   xzyxzzxyyxx",
  "   xzyzzyyyyxx", "   xzzyyyyzyxx", "   xzyyyzzyxx", "   xyzyzzyxxx", "  xzyzyyxx",
  " xzyzyxxx   z", " xyyxx   y", "  xx   x",
);
const mantle = sprite(
  "      xxxxx", "     xzzzyxx", "    xzzzyyyxx", "    xzxyxyyxx", "    xyzzzyyxx",
  "     xyyyyxx", "   xxxzzzyxxx", "  xzzyyyyzyyxx", "  xzyyyyyyyxxx", "  xzyyyyyyxxxx",
  "  xzyyyyyxyyxx", "   xyyyyxyyxx", "   xyyyxyyyxx", "   xyyxyyyzxx", "   xyyyzzzyxx",
  "   xzzzyyxxxx", "   xxxxxxxxxx",
);
const layeredRobe = sprite(
  "      xxxx", "     xzzyxx", "    xzzzyyxx", "    xzxyxyxx", "     xzyyxx",
  "     xyyzzx", "   xxxzzyyxx", "  xzzyyyyzyyxx", "  xzyyyyyyyzxxx", "  xyzyyyyyyyxxx",
  "   xyzzyyyyyxx", "   xyxyzzzyyxx", "  xyyxyyyyzzxx", "  xyxyyzyyyxxx", " xyyxyyzyyyxx",
  " xzyxyyyzyyyxx", " xxxxxxxxxxxxx",
);
const armouredMantle = sprite(
  "      xxxxx", "     xzyyyxx", "     xzzzyxx", "     xyxyyxx", "     xyzyyxx",
  "  xxxxxzyxxxxxx", " xzyyyxxxxyzyxxx", " xzzzyyyyxyzyxxx", " xxyyyyyyyyyxxxx",
  "  xzyyyyyyyxxxx", "  xzyyyyyyxxzxx", "   xzzzyzzzzxx", "   xyyxyxyyxx",
  "   xyyxyxyyxx", "   xzzxyxzzxx", "   xyxxxxxyxx", "   xxxx xxxxx",
);

interface RoleArt { body: Sprite; badge?: Sprite }
export const wanderingSpirit: RoleArt = { body: spirit };
export const roleSprites: Readonly<Record<string, RoleArt>> = {
  underworld_service: { body: mantle, badge: sprite("  cdc", "  cxc", "  cvc", "  cdc", "  xcx") },
  folk_deities: { body: layeredRobe, badge: sprite("  p  p", " op p", "  oyp", " poyp", "   o") },
  heavenly_court: { body: layeredRobe, badge: sprite("   f", "  ftf", " ftwtf", "  ftf", "   f") },
  heaven_host: { body: armouredMantle, badge: sprite("v    v", "vx  xv", " vvvv", "  zv", "  vv") },
  purgatory_penance: { body: layeredRobe, badge: sprite("  u u", " dudu", "  u u", " udud", " u u") },
  hell_hierarchy: { body: armouredMantle, badge: sprite("r    r", " trrt", "  rt", "  br", "  rr") },
  jannah_garden: { body: layeredRobe, badge: sprite(" pp pp", "povoop", " ppvp", "  vp", "  o") },
  jahannam_cleansing: { body: mantle, badge: sprite("   t", "  trr", " rrtr", " rwrb", "  rr") },
  valkyrie_path: { body: armouredMantle, badge: sprite(" v   f", " uv f", "  vf", "  fr", " f") },
  draugr_barrow: { body: armouredMantle, badge: sprite("2    2", " 2662", " 6d26", " 62d6", "  22") },
  yama_service: { body: mantle, badge: sprite("  rrr", " r   r", " r   r", "  rrr", "   d") },
};
export const rankMarkers = {
  middle: sprite("    xzzx", "   xzyyzx", "  xyzyyzyx", "   xxyyxx"),
  high: sprite("  f  tt  f", "  ftfttftf", "  ftxwwxtf", "   ffffff"),
  reigning: sprite("    tfft", "  tf    tf", " ft  ww  tf", "  tf    tf", "    fff"),
};

export const figureSex: Readonly<Record<string, string>> = {
  mother: "female", spouse: "female", grandmother: "female", daughter: "female",
};
