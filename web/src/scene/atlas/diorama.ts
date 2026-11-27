import { sprite, type Sprite } from "./pixels";

const cottage = sprite(
  "          bb",
  "        bbbb",
  "      bbbbbbbb",
  "    bbbbbbbbbbbb",
  "  bbbbbbbbbbbbbbbb",
  "  ################",
  "   nnnnnnnnnnnnnn",
  "   nnwwnnn##nnnnn",
  "   nnwwnnn#annnnn",
  "   nnnnnnn#annnnn",
  "   nnnnnnn#annnnn",
  "   ##############",
);
const shop = sprite(
  "    ######################",
  "    #nkkkkkkkkkkkkkkkkkkn#",
  "    #nnnwwnnnnnnnwwnnnnnn#",
  "    #nnnwwnnnnnnnwwnnnnnn#",
  "   bbbbbbbbbbbbbbbbbbbbbbbb",
  "  bbbwbbbwb bbwb bbwb bbbwb",
  "  nnnnnnnnnnnnnnnnnnnnnnnn",
  "   #n#ww#nn##nn#ww#nnnn#",
  "   #n#ww#nn#ann#ww#nnnn#",
  "   #nnnnnnn#annnnnnnnnn#",
  "   ######################",
);
const tower = sprite(
  "         ##",
  "      #######",
  "  ##############",
  "  #000000000000#",
  "  #0w00c00w00c0#",
  "  #0w00c00w00c0#",
  "  #000000000000#",
  "  #0c00w00c00w0#",
  "  #0c00w00c00w0#",
  "  #000000000000#",
  "  #0w00c00w00c0#",
  "  #0w00c00w00c0#",
  "  #000000##0000#",
  "  #000000#a0000#",
  "  ##############",
);
const stilt = sprite(
  "          ww",
  "        wwnnww",
  "      wwnnnnnnww",
  "    wwnnnnnnnnnnww",
  "  wwnnnnnnnnnnnnnnww",
  " ####################",
  "   jjjkkkkjjkkkkjjj",
  "   jjjkaakjjkaakjjj",
  "   jjjjjjjjjjjjjjjj",
  "   ################",
  "    #   #    #   #",
  "    #   #    #   #",
  "    #   #    #   #",
);
const rowhouse = sprite(
  "   ########",
  "   #bbbbbbb#########",
  "   #bwbbwb#bbbbbbbb#",
  "   #bwbbwb#bwbbbwb#",
  "   #bbbbbb#bwbbbwb#",
  "   #bwbbwb#bbbbbbbb#",
  "   #bwbbwb#bwbbbwb#",
  "   #bbbbbb#bwbbbwb#",
  "   #bb##bb#bbb##bbb#",
  "   #bb#abb#bbb#abbb#",
  "   #################",
);
const stall = sprite(
  "     rrwwrrwwrrwwrr",
  "    rrwwrrwwrrwwrrww",
  "   rrwwrrwwrrwwrrwwrr",
  "     #            #",
  "     # dd dd ff   #",
  "    ###############",
  "    #nnnnnnnnnnnnn#",
  "    ###############",
);
const tree = sprite(
  "           pp",
  "        ppppopp",
  "      ppoppoppppp",
  "    pppooppoppppooo",
  "   oooopppppooppoooo",
  "  oooopppooooppoooooo",
  "   oooooooopooooo",
  "      oooo#ooo",
  "          #n",
  "          #n",
  "         ##nn",
);
const reeds = sprite(
  "  p      p      p",
  "   p    p  p   p",
  "   op   o po   o   p",
  "    op  o o    o  o",
  "     o  o o    o o",
  "    ooooooooooooo",
);

type Scenery = readonly (readonly [x: number, y: number, art: Sprite])[];
type Setting = { old: Scenery; modern: Scenery; water?: boolean };

export const settings: Readonly<Record<string, Setting>> & { village: Setting } = {
  village: {
    old: [[17, 73, tree], [53, 92, cottage], [102, 99, cottage], [201, 86, tree], [253, 94, cottage]],
    modern: [[17, 73, tree], [51, 90, shop], [107, 91, cottage], [198, 83, tree], [254, 88, tower]],
  },
  city: {
    old: [[23, 86, shop], [53, 87, rowhouse], [78, 90, rowhouse], [142, 87, shop], [234, 90, rowhouse], [260, 91, shop]],
    modern: [[18, 72, tower], [49, 76, tower], [72, 90, shop], [130, 77, tower], [201, 73, tower], [250, 90, shop]],
  },
  stilt_house: {
    water: true,
    old: [[19, 78, reeds], [44, 83, stilt], [134, 82, stilt], [200, 80, tree], [247, 84, stilt]],
    modern: [[19, 78, reeds], [44, 83, stilt], [134, 82, shop], [199, 80, tower], [247, 84, stilt]],
  },
  western_street: {
    old: [[21, 88, rowhouse], [60, 87, rowhouse], [98, 83, rowhouse], [184, 84, rowhouse], [224, 87, rowhouse]],
    modern: [[21, 76, tower], [57, 82, rowhouse], [102, 87, shop], [188, 81, tower], [224, 80, rowhouse]],
  },
  market: {
    old: [[14, 88, cottage], [49, 100, stall], [100, 96, stall], [195, 92, stall], [260, 98, stall]],
    modern: [[14, 80, tower], [49, 100, stall], [100, 91, shop], [195, 89, shop], [260, 98, stall]],
  },
};

export const props: Readonly<Record<string, Sprite>> = {
  desk: sprite("      www", "     ww#ww", "  bbbbbbbbbbbbb", "  #nnnnnnnnnnn#", "  #n         n#", "  #n         n#"),
  market_stall: stall,
  rifle: sprite("            11", "         1111", "      1111", "   11nn", "  nnn", " nn"),
  gambling_table: sprite("     w  w  w", "  pooooooooooop", "  #nnnnnnnnnnn#", "  #n         n#", "  #n         n#"),
  altar: sprite("     r    r", "     t    t", "  nnnnnwwnnnnn", "  #bbbbbbbbbb#", "  #nnnnnnnnnn#"),
  hearth: sprite("     t   rt", "    rt  rtrr", "    rrttttrr", "   ##nnnnnn##", "  ############"),
  envelope: sprite(" wwwwwwww", " wtwwwwtw", " wwtwwtww", " wwwttwww", " wwwwwwww"),
  throne: sprite("     bbbbb", "   bbwwwwwbb", "   #brrrrrb#", "   #brrrrrb#", " bbbrrrrrrrbbb", " b#bbbbbbbbb#b", "  ############"),
  ledger: sprite("  nnnn  nnnn", " #wwww##wwww#", " #w00w##w00w#", " #wwww##wwww#", " ############"),
};

export const focals: Readonly<Record<string, Sprite>> = {
  rifle: sprite(
    "          bbbb",
    "         bbbbbbb",
    "         #ssss#",
    "         #sws#",
    "        ##oo###     1",
    "       #ooooooo#  11",
    "      #ooojjjooo11",
    "      #oojjjjj11#",
    "       #ojj111oo#",
    "       #nnnoooo#",
    "       #oo##oo#",
    "       #oo##oo#",
    "       ### ####",
  ),
  envelope: sprite(
    "  ####################",
    "  #wwwwwwwwwwwwwwwwww#",
    "  #wbwwwwwwwwwwwwwwbw#",
    "  #wwwbwwwwwwwwwwbwww#",
    "  #wwwwwbwwwwwwbwwwww#",
    "  #wwwwwwwbrrbwwwwwww#",
    "  #wwwwwwwwrrwwwwwwww#",
    "  #wwwwwwwwwwwwwwwwww#",
    "  ####################",
  ),
  throne: sprite(
    "      bbbbbbbbb",
    "    bbbwwwwwbbbb",
    "    #bbrrrbbbb#",
    "    #bbrrrrrbb#",
    "    #bbrrrrrbb#",
    "    #bbrrrrrbb#",
    "  bbbrrrrrrrrrbbb",
    "  bbbrrrrrrrrrbbb",
    "  #bbbbbbbbbbbbb#",
    "  #b           b#",
    "  ################",
  ),
  ledger: sprite(
    "    wwww      wwww",
    "   wwwwbbw  wbbw w",
    "  wwwbbbbwwwwbbbbw",
    " wwwwbwwwwwbbbbwww",
    " wbbbbbbwwwwwwwwww",
    "  bwwwwwwwwwwwwwb",
    "  nnnnnnnn#nnnnnn",
    "  ###############",
  ),
};

const fire = sprite("     t", "     tr", "  r  tr  t", "  rt ttr rt", "  rtttttrrr", "   rrrrrr");
const flood = sprite("          ccccccc", "   ccccccc     cccccc", " cc        cccccccc", "     ccccccc");
const famine = sprite("      n", "  n   nn     n", "   nn n    nn", "     nn nnn", "       nnn");
export const pixelOverlays: Readonly<Record<string, Scenery>> = {
  fire: [[50, 120, fire], [225, 132, fire], [271, 119, fire]],
  flood: [[9, 119, flood], [77, 129, flood], [192, 115, flood], [234, 127, flood]],
  famine: [[20, 132, famine], [237, 118, famine], [286, 128, famine]],
};
