// Costume changes from content/scene_vocab.yml for snapshots without a mortal Picture.
type CostumeEras = readonly (readonly [year: number, costume: string])[];
const vietnam: CostumeEras = [[1850, "viet_old"], [1945, "viet_modern"]];
const western: CostumeEras = [[1850, "western_old"], [1910, "western_modern"]];
const territoryCostumes: Readonly<Record<string, CostumeEras>> = {
  vietnam_north: vietnam,
  vietnam_north_central: vietnam,
  vietnam_south_central: vietnam,
  vietnam_south: vietnam,
  china: [[1850, "qing"], [1912, "china_modern"]],
  india: [[1850, "indian"]],
  russia: [[1850, "russian"], [1991, "western_modern"]],
  uk: western,
  usa: western,
};

export function costumeAt(territory: string, year: number): string | undefined {
  if (!Object.hasOwn(territoryCostumes, territory)) return undefined;
  let costume: string | undefined;
  for (const [from, name] of territoryCostumes[territory] ?? []) {
    if (from > year) break;
    costume = name;
  }
  return costume;
}
