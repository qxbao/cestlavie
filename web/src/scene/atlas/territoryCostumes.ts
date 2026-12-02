import { lookup } from "./pixels";

// The era and costume from content/scene_vocab.yml for snapshots without a mortal Picture.
type CostumeEras = readonly (readonly [year: number, costume: string, era: "old" | "modern"])[];
const vietnam: CostumeEras = [[1850, "viet_old", "old"], [1945, "viet_modern", "old"], [1955, "viet_modern", "modern"]];
const western: CostumeEras = [[1850, "western_old", "old"], [1910, "western_modern", "old"], [1945, "western_modern", "modern"]];
const territoryCostumes: Readonly<Record<string, CostumeEras>> = {
  vietnam_north: vietnam,
  vietnam_north_central: vietnam,
  vietnam_south_central: vietnam,
  vietnam_south: vietnam,
  china: [[1850, "qing", "old"], [1912, "china_modern", "old"], [1949, "china_modern", "modern"]],
  india: [[1850, "indian", "old"], [1947, "indian", "modern"]],
  russia: [[1850, "russian", "old"], [1917, "russian", "modern"], [1991, "western_modern", "modern"]],
  uk: western,
  usa: western,
  france: western,
  japan: [[1850, "japan_old", "old"], [1945, "western_modern", "old"], [1955, "western_modern", "modern"]],
  korea_north: [[1850, "hanbok", "old"], [1960, "korean_modern", "modern"]],
  korea_south: [[1850, "hanbok", "old"], [1970, "korean_modern", "modern"]],
  indonesia: [[1850, "indonesian_batik", "old"], [1970, "indonesian_batik", "modern"]],
  norway: western,
  germany_east: [[1850, "western_old", "old"], [1910, "western_modern", "old"], [1960, "western_modern", "modern"]],
  germany_west: [[1850, "western_old", "old"], [1910, "western_modern", "old"], [1949, "western_modern", "modern"]],
};

export function costumeAt(territory: string, year: number): { costume?: string; era?: string } {
  let costume: string | undefined;
  let era: string | undefined;
  for (const [from, name, cut] of lookup(territoryCostumes, territory) ?? []) {
    if (from > year) break;
    costume = name;
    era = cut;
  }
  return { costume, era };
}
