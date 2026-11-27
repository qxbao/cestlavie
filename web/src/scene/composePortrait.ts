import { soulPalette } from "./atlas/lighting";
import { workOutfit, workOutfitPalette } from "./atlas/people";
import { drawHuman, drawSoul, type SoulAppearance } from "./drawPeople";
import { frame, type IndexedFrame } from "./raster";

export interface LifePortraitAppearance {
  age: number;
  costume?: string;
  era?: string;
  work?: { occupation: string; outfit: string; retired: boolean };
}

type PortraitAppearance =
  | (LifePortraitAppearance & { kind: "life"; sex: string })
  | (SoulAppearance & { kind: "soul"; realm?: string; translucent?: boolean });

export function composePortrait(portrait: PortraitAppearance): IndexedFrame {
  if (portrait.kind === "life") {
    const { work, era, costume } = portrait;
    const garment = work?.occupation && !work.retired ? workOutfit(work.outfit, era) : undefined;
    const target = frame(48, 48, garment ? workOutfitPalette(costume) : undefined);
    drawHuman(target, 24, 39, { ...portrait, garment });
    return target;
  }

  const target = frame(48, 48, soulPalette(portrait.realm, portrait.translucent));
  drawSoul(target, 24, 33, portrait);
  return target;
}
