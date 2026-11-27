import { bodies, defaultOutfit, faces, outfits, rankMarkers, roleSprites, wanderingSpirit, type AgeBand, type GarmentLayers } from "./atlas/people";
import { lookup } from "./atlas/pixels";
import { stamp, type IndexedFrame } from "./raster";

function ageBand(age: number): AgeBand {
  if (age < 13) return "child";
  if (age < 18) return "teen";
  if (age < 65) return "adult";
  return "elder";
}

export function drawHuman(target: IndexedFrame, x: number, feet: number, {
  age, sex, costume, garment,
}: { age: number; sex?: string; costume?: string; garment?: GarmentLayers }, solid?: number) {
  const band = ageBand(age);
  const body = bodies[band];
  const top = feet - body.pixels.length / body.width;
  const clothes = (garment ?? lookup(outfits, costume) ?? defaultOutfit)[band];
  const face = sex === "female"
    ? band === "elder" ? faces.greyBun : faces.longHair
    : band === "elder" ? faces.greyHair : faces.shortHair;
  stamp(target, body, x - 7, top, solid);
  stamp(target, clothes, x - 7, top, solid);
  stamp(target, face, x - 7, top - 8, solid);
}

export interface SoulAppearance {
  role?: string;
  rank?: string;
  rankNo?: number;
  ranks?: number;
  reigning?: boolean;
}

export function drawSoul(target: IndexedFrame, x: number, feet: number, soul: SoulAppearance, translucent = false) {
  const role = lookup(roleSprites, soul.role);
  const { body, badge } = role ?? wanderingSpirit;
  const top = feet - body.pixels.length / body.width;
  const left = x - 8;
  stamp(target, body, left, top, undefined, translucent);
  if (!badge) return;
  stamp(target, badge, left + 5, top + 8, undefined, translucent);

  const rank = soul.rankNo ?? 0;
  const total = soul.ranks ?? 0;
  if (!total || !rank) return;
  const ordinaryRanks = Math.max(1, total - 1);
  const marker = (soul.reigning ?? rank === total) ? rankMarkers.reigning
    : rank <= Math.ceil(ordinaryRanks / 3) ? undefined
      : rank <= Math.ceil(ordinaryRanks * 2 / 3) ? rankMarkers.middle : rankMarkers.high;
  if (marker) stamp(target, marker, left + 2, top - 3, undefined, translucent);
}
