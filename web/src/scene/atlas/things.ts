import { hash, Layer, type Paint } from "../paint";
import { crow } from "./figures";
import { smoke } from "./ornament";

/** Props (content/scene_vocab.yml `prop`), the larger focal versions an event centres on (`focal`), the overlays of a
 *  disaster (`overlay`) and the weather. A prop stands on the ground with its base at `y`, centred on `x`. */

type Draw = (p: Paint, x: number, y: number, t: number) => void;

const desk: Draw = (p, x, y) => {
  p.rect(x - 12, y - 9, 24, 2, "wood", "box");
  p.rect(x - 11, y - 7, 2, 7, "wood", 1);
  p.rect(x + 9, y - 7, 2, 7, "wood", 0);
  p.rect(x - 8, y - 12, 9, 3, "cloth3", 2);
  p.rect(x - 8, y - 11, 9, 1, "cloth3", 3);
  p.rect(x + 3, y - 11, 3, 2, "hair", 1);
  p.rect(x + 7, y - 16, 2, 7, "silver", 1);
  p.ell(x + 8, y - 17, 2.5, 1.5, "lamp", "sph");
  p.light(x + 8, y - 16, 16, "lamp", 0.5);
};
const marketStall: Draw = (p, x, y) => {
  p.rect(x - 14, y - 24, 2, 24, "wood", 1);
  p.rect(x + 12, y - 24, 2, 24, "wood", 0);
  for (let k = 0; k < 7; k++) p.poly([[x - 18 + k * 5, y - 22], [x - 13 + k * 5, y - 22], [x - 14 + k * 5, y - 28], [x - 18 + k * 5, y - 28]], k % 2 ? "red" : "cloth3", 1);
  p.rect(x - 14, y - 10, 28, 2, "wood", 2);
  for (let k = 0; k < 3; k++) {
    p.ell(x - 9 + k * 9, y - 12, 4, 2.5, "thatch", "sph", "bottom");
    for (let j = 0; j < 4; j++) p.ell(x - 11 + k * 9 + j * 1.4, y - 13 - (j % 2), 1.3, 1.3, (["red", "gold", "leaf2"] as const)[k]!, "sph");
  }
};
const rifles: Draw = (p, x, y) => {
  for (const [dx, lean] of [[-4, 0.25], [0, 0], [4, -0.25]] as const) {
    p.line(x + dx, y, x + dx + lean * 22, y - 22, "wood", 1);
    p.line(x + dx + lean * 14, y - 14, x + dx + lean * 24, y - 24, "silver", 2);
  }
  p.ell(x, y - 2, 6, 2, "green", "sph", "top");
};
const gamblingTable: Draw = (p, x, y) => {
  p.rect(x - 14, y - 6, 28, 2, "red", "box");
  p.rect(x - 13, y - 4, 2, 4, "red", 1);
  p.rect(x + 11, y - 4, 2, 4, "red", 0);
  p.ell(x - 4, y - 8, 4, 2, "cloth3", "sph");
  p.ell(x - 4, y - 9, 3, 1.4, "stone", 2);
  for (let k = 0; k < 5; k++) p.ell(x + 4 + (k % 3) * 2, y - 7 - Math.floor(k / 3), 1, 1, "gold", 2);
  p.rect(x + 8, y - 8, 3, 2, "cloth3", 2);
};
const altar: Draw = (p, x, y, t) => {
  p.rect(x - 14, y - 14, 28, 3, "red", "box");
  p.rect(x - 13, y - 11, 26, 11, "wood", "box");
  for (let k = x - 11; k < x + 11; k += 4) p.dot(k, y - 7, "gold", 2);
  p.rect(x - 4, y - 24, 8, 10, "gold", "box");
  p.rect(x - 2, y - 22, 4, 6, "hair", 1);
  p.ell(x + 8, y - 16, 3, 2, "gold", "sph");
  for (let k = -1; k <= 1; k++) p.line(x + 8 + k, y - 18, x + 8 + k, y - 23, "red", 1);
  p.ell(x - 9, y - 16, 3, 2, "cloth3", "sph", "bottom");
  for (let k = 0; k < 3; k++) p.ell(x - 10 + k, y - 18 - (k % 2), 1.3, 1.3, (["red", "gold", "leaf2"] as const)[k]!, "sph");
  p.rect(x + 12, y - 22, 1, 8, "cloth3", 2);
  p.dot(x + 12, y - 23, "fire", 2);
  p.light(x + 12, y - 23, 14, "fire", 0.6);
  p.with({ layer: Layer.weather }, () => smoke(p, x + 8, y - 24, 4, t, 20));
};
const hearth: Draw = (p, x, y, t) => {
  p.shadow(x, y, 10, 2);
  for (let k = 0; k < 6; k++) {
    const fh = 3 + hash(k + Math.floor(t * 9) * 5) * 4;
    p.line(x - 5 + k * 2, y - 1, x - 5 + k * 2, y - 1 - fh, "fire", k % 2 ? 1 : 2);
  }
  p.ell(x - 7, y - 2, 3, 2, "stone", "sph");
  p.ell(x + 7, y - 2, 3, 2, "stone", "sph");
  p.ell(x, y - 11, 7, 5, "hair", "sph");
  p.rect(x - 7, y - 15, 15, 2, "hair", 2);
  p.light(x, y - 6, 30, "fire", 0.8);
  p.with({ layer: Layer.weather }, () => smoke(p, x, y - 16, 6, t + 0.3, 30));
};
const envelope: Draw = (p, x, y) => {
  p.rect(x - 8, y - 4, 16, 2, "wood", "box");
  p.rect(x - 6, y - 9, 12, 6, "cloth3", "box");
  p.line(x - 6, y - 9, x, y - 6, "cloth3", 3);
  p.line(x + 5, y - 9, x, y - 6, "cloth3", 3);
  p.dot(x, y - 6, "red", 2);
};
const chair: Draw = (p, x, y) => {
  p.rect(x - 8, y - 26, 16, 16, "red", "box");
  p.poly([[x - 10, y - 25], [x + 10, y - 25], [x + 7, y - 30], [x - 7, y - 30]], "gold", "cyl");
  p.rect(x - 9, y - 12, 18, 3, "red", 2);
  p.rect(x - 9, y - 9, 2, 9, "red", 1);
  p.rect(x + 7, y - 9, 2, 9, "red", 0);
};
const books: Draw = (p, x, y) => {
  for (let k = 0; k < 3; k++) p.rect(x - 7 + k, y - 4 - k * 3, 14, 3, (["cloth2", "red", "thatch"] as const)[k]!, "box");
  p.rect(x - 6, y - 13, 10, 2, "cloth3", 2);
};

export const props: Readonly<Record<string, Draw>> = {
  desk, market_stall: marketStall, rifle: rifles, gambling_table: gamblingTable, altar, hearth, envelope, throne: chair, ledger: books,
};

/** The focal versions, drawn large where the event happens. */
export const focals: Readonly<Record<string, Draw>> = {
  rifle: (p, x, y) => {
    p.rect(x - 16, y - 10, 32, 10, "thatch", "box");
    for (let k = x - 14; k < x + 16; k += 8) p.rect(k, y - 10, 1, 10, "thatch", 3);
    p.rect(x - 16, y - 5, 32, 1, "thatch", 3);
    p.line(x - 10, y - 10, x + 14, y - 34, "wood", 1);
    p.line(x - 9, y - 10, x + 15, y - 34, "wood", 0);
    p.line(x + 6, y - 26, x + 18, y - 38, "silver", 2);
    p.rect(x - 4, y - 18, 3, 3, "hair", 1);
    p.ell(x - 4, y - 13, 7, 4, "green", "sph", "top");
    p.rect(x - 11, y - 13, 15, 1, "green", 0);
  },
  envelope: (p, x, y) => {
    p.rect(x - 14, y - 6, 28, 3, "wood", "box");
    p.rect(x - 12, y - 22, 24, 15, "cloth3", "box");
    p.line(x - 12, y - 22, x, y - 13, "cloth3", 3);
    p.line(x + 11, y - 22, x, y - 13, "cloth3", 3);
    p.ell(x, y - 13, 3, 3, "red", "sph");
    for (let k = 0; k < 6; k++) p.ell(x - 16 + k * 2, y - 7 - (k % 2), 1.6, 1.2, "gold", "sph");
    p.light(x, y - 14, 26, "gold", 0.5);
  },
  throne: (p, x, y) => {
    p.rect(x - 14, y - 40, 28, 30, "red", "box");
    p.poly([[x - 17, y - 39], [x + 17, y - 39], [x + 12, y - 47], [x, y - 51], [x - 12, y - 47]], "gold", "cyl");
    for (let yy = y - 36; yy < y - 14; yy += 4) for (let xx = x - 10; xx < x + 10; xx += 4) p.dot(xx + ((yy >> 2) & 1) * 2, yy, "gold", 1);
    p.rect(x - 18, y - 22, 5, 22, "red", 2);
    p.rect(x + 13, y - 22, 5, 22, "red", 0);
    p.rect(x - 14, y - 14, 28, 3, "red", 2);
    p.rect(x - 20, y - 4, 40, 4, "stone", "box");
  },
  ledger: (p, x, y) => {
    p.line(x - 8, y, x, y - 14, "wood", 1);
    p.line(x + 8, y, x, y - 14, "wood", 0);
    p.poly([[x - 18, y - 16], [x, y - 13], [x, y - 25], [x - 18, y - 28]], "cloth3", "cyl");
    p.poly([[x, y - 13], [x + 18, y - 16], [x + 18, y - 28], [x, y - 25]], "cloth3", 1);
    for (let k = 0; k < 5; k++) {
      p.line(x - 15, y - 25 + k * 2.2, x - 3, y - 23 + k * 2.2, "hair", 1);
      p.line(x + 3, y - 23 + k * 2.2, x + 15, y - 25 + k * 2.2, "hair", 1);
    }
    p.line(x + 20, y - 14, x + 26, y - 30, "wood", 1);
    p.dot(x + 20, y - 13, "hair", 1);
    p.rect(x - 26, y - 6, 6, 6, "red", "box");
  },
};

/** Disasters laid over the backdrop: fire on the roofs, a flood over the ground, famine's cracked earth and crows. */
export const overlays: Readonly<Record<string, (p: Paint, t: number) => void>> = {
  fire: (p, t) => {
    p.with({ layer: Layer.back }, () => {
      for (const [x, y] of [[52, 92], [232, 100], [282, 78]] as const) {
        for (let k = 0; k < 12; k++) {
          const fh = 6 + hash(k + x + Math.floor(t * 8) * 7) * 16;
          p.line(x - 12 + k * 2, y, x - 12 + k * 2 + Math.sin(t * 6 + k) * 1.5, y - fh, "fire", k % 3 ? 1 : 2);
        }
        p.light(x, y - 8, 54, "fire", 1);
      }
    });
    p.with({ layer: Layer.weather }, () => {
      smoke(p, 52, 76, 8, t, 60, "stone");
      smoke(p, 232, 84, 8, t + 0.4, 60, "stone");
      smoke(p, 282, 62, 6, t + 0.7, 50, "stone");
    });
  },
  flood: (p, t) => {
    p.with({ layer: Layer.weather, noEdge: true }, () => {
      for (let y = 150; y < 180; y++) {
        p.with({ density: 0.55 }, () => p.rect(0, y, 320, 1, "water", y % 3 ? 1 : 2));
        if (y % 4 === 0) for (let x = (y * 7 + Math.floor(t * 10)) % 23; x < 320; x += 23) p.rect(x, y, 6, 1, "pearl", 1);
      }
    });
    p.with({ layer: Layer.weather }, () => {
      for (const [x, y] of [[30, 158], [212, 166], [290, 154]] as const) {
        const bob = Math.sin(t * 1.5 + x) * 1;
        p.rect(x, y + bob, 12, 3, "wood", "box");
        p.dot(x + 4, y - 1 + bob, "thatch", 2);
      }
    });
  },
  famine: (p, t) => {
    p.with({ layer: Layer.back }, () => {
      for (let k = 0; k < 16; k++) {
        let x = hash(k) * 320;
        let y = 130 + hash(k + 3) * 46;
        for (let s = 0; s < 6; s++) {
          const nx = x + (hash(k * 7 + s) - 0.5) * 10;
          const ny = y + hash(k * 5 + s) * 4;
          p.line(x, y, nx, ny, "ground", 3);
          x = nx;
          y = ny;
        }
      }
      p.line(30, 140, 30, 104, "trunk", 1);
      for (const [dx, dy] of [[-10, -12], [8, -18], [-6, -26], [12, -6]] as const) p.line(30, 120 + dy / 2, 30 + dx, 104 + dy / 2, "trunk", 1);
      for (const x of [60, 270]) {
        p.ell(x, 172, 5, 2.5, "cloth3", "sph", "bottom");
        p.rect(x - 5, 171, 10, 1, "cloth3", 3);
      }
    });
    p.with({ layer: Layer.sky }, () => {
      for (let k = 0; k < 4; k++) crow(p, ((t * 10 + k * 70) % 380) - 30, 66 + (k % 2) * 8, (t * 2 + k * 0.3) % 1);
    });
    p.with({ layer: Layer.back }, () => crow(p, 24, 102, 0.8));
  },
};

/** Rain, fog and snow over everything. */
export function weather(p: Paint, kind: string | undefined, t: number) {
  p.layer = Layer.weather;
  if (kind === "rain") {
    p.with({ density: 0.75, noEdge: true }, () => {
      for (let k = 0; k < 150; k++) {
        const y = ((hash(k * 7) * 200 + t * 210) % 200) - 12;
        const x = hash(k) * 380 - 30;
        const len = hash(k * 3) < 0.5 ? 4 : 6;
        p.line(x + y * 0.22, y, x + (y + len) * 0.22, y + len, "cloud", 2);
      }
    });
    p.with({ noEdge: true }, () => {
      for (let k = 0; k < 36; k++) {
        const ph = (t * 2.2 + hash(k * 5)) % 1;
        if (ph >= 0.3) continue;
        const x = hash(k * 9) * 320;
        const y = 150 + hash(k * 13) * 28;
        p.dot(x - 1, y - 1, "cloud", 2);
        p.dot(x + 1, y - 1, "cloud", 2);
        if (ph < 0.15) p.dot(x, y - 2, "cloud", 2);
      }
    });
  } else if (kind === "snow") {
    p.with({ noEdge: true }, () => {
      for (let k = 0; k < 120; k++) {
        const y = ((hash(k * 7) * 200 + t * 14) % 196) - 8;
        p.dot(hash(k) * 320 + Math.sin(t + k) * 3, y, "cloud", hash(k * 3) < 0.5 ? 2 : 1);
      }
      p.with({ density: 0.5 }, () => {
        for (let k = 0; k < 9; k++) p.ell(hash(k * 11) * 320, 150 + hash(k * 3) * 28, 18, 3, "cloud", 2);
      });
    });
  } else if (kind === "fog") {
    p.with({ density: 0.22, noEdge: true }, () => {
      for (let i = 0; i < 6; i++) p.ell(((i * 90 + t * 5) % 480) - 80, 92 + i * 10, 90, 2.2, "cloud", 1);
    });
  }
}

/** Night insects and seasonal drift: spring petals, autumn leaves, summer fireflies. */
export function seasonal(p: Paint, season: string | undefined, night: boolean, t: number) {
  p.layer = Layer.weather;
  p.with({ noEdge: true }, () => {
    if (season === "spring") for (let k = 0; k < 18; k++) p.dot(((hash(k) * 340 + t * 9) % 340) - 10, ((hash(k * 3) * 180 + t * 7) % 180), "pink", 2);
    if (season === "autumn") for (let k = 0; k < 14; k++) p.rect(((hash(k) * 340 + t * 11) % 340) - 10, ((hash(k * 3) * 180 + t * 9) % 180), 2, 1, "thatch", 2);
    if (season === "summer" && night) {
      for (let k = 0; k < 16; k++) {
        if (Math.sin(t * 3 + k * 1.7) < 0.2) continue;
        const x = hash(k) * 320 + Math.sin(t + k) * 4;
        const y = 110 + hash(k * 3) * 40;
        p.dot(x, y, "lamp", 2);
        p.light(x, y, 5, "lamp", 0.5);
      }
    }
  });
}
