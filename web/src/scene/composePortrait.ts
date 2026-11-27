import { soulPalette } from "./atlas/lighting";
import { drawHuman, drawSoul, type SoulAppearance } from "./drawPeople";
import { frame, type IndexedFrame } from "./raster";

type PortraitAppearance =
  | { kind: "life"; sex: string; age: number; costume?: string }
  | (SoulAppearance & { kind: "soul"; realm?: string; translucent?: boolean });

export function composePortrait(portrait: PortraitAppearance): IndexedFrame {
  if (portrait.kind === "life") {
    const target = frame(48, 48);
    drawHuman(target, 24, 39, portrait);
    return target;
  }

  const target = frame(48, 48, soulPalette(portrait.realm, portrait.translucent));
  drawSoul(target, 24, 33, portrait);
  return target;
}
