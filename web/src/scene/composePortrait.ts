import { mortal, soul, workGarb, type SoulLook } from "./atlas/figures";
import { realmFamily } from "./atlas/realms";
import { finishFigure, looks } from "./lacquer";
import { Layer, Paint } from "./paint";
import type { IndexedFrame } from "./raster";

/** The 48×48 portraits (identity card, Soul card, the Continue list, Kệ Kiếp): the same sơn mài figures as the
 *  scenes, standing on a transparent board. */

export interface LifePortraitAppearance {
  age: number;
  costume?: string;
  era?: string;
  work?: { occupation: string; outfit: string; retired: boolean };
}

type PortraitAppearance =
  | (LifePortraitAppearance & { kind: "life"; sex: string })
  | (SoulLook & { kind: "soul"; realm?: string; translucent?: boolean });

const size = 48;

export function composePortrait(portrait: PortraitAppearance): IndexedFrame {
  const p = new Paint(size, size);
  p.layer = Layer.actors;
  if (portrait.kind === "life") {
    const { work, era, costume, age, sex } = portrait;
    const dress = work?.occupation && !work.retired ? workGarb(work.outfit, era, costume) : undefined;
    mortal(p, 24, 46, { age, sex, costume, face: 1 }, dress);
    return finishFigure(p, looks.day.light, looks.night.rim);
  }
  soul(p, 24, 44, portrait, false, 34);
  const light = looks[realmFamily(portrait.realm) ?? "shadow"];
  return finishFigure(p, light.light, light.rim, portrait.translucent);
}
