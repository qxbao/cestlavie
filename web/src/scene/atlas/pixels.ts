export type Rgba = readonly [red: number, green: number, blue: number, alpha: number];

// The alphabet in a sprite is its palette index, with spaces left transparent.
const symbols = " #hskweabcdnfgjlmoprtuvxyz0123456789";
const colours = [
  0, 0x342639, 0x493049, 0xd49670, 0x9e635b, 0xffd49b, 0x201c2a, 0xd96b64,
  0x874757, 0x557e87, 0x3b576f, 0xdbad63, 0x99714d, 0x764956, 0x56404f,
  0x486652, 0x678663, 0x929698, 0xedb578, 0xff8767, 0x808aa8, 0x34485c,
  0xc4e7e5, 0xf1e7cd, 0x71859e, 0x202024, 0x9ba6ad, 0x48414c, 0x787060,
  0xb99474, 0xe4ba8f, 0xce936a, 0xae6e63, 0x6a5f68, 0x4a4a58, 0xb2bac4,
];

export const ink = {
  water: symbols.indexOf("c"),
  ember: symbols.indexOf("r"),
  soulShadow: symbols.indexOf("x"),
  soulMiddle: symbols.indexOf("y"),
  soulLight: symbols.indexOf("z"),
};

export function rgba(hex: number, alpha = 255): Rgba {
  return [hex >>> 16, (hex >>> 8) & 255, hex & 255, alpha];
}

export const palette: readonly Rgba[] = colours.map((colour, index) => rgba(colour, index === 0 ? 0 : 255));
export const farFigure = palette.length;

export function paletteIndex(symbol: string): number {
  return symbols.indexOf(symbol);
}

export interface Sprite {
  width: number;
  pixels: Uint8Array;
}

export function sprite(...rows: string[]): Sprite {
  const width = Math.max(...rows.map((row) => row.length));
  const pixels = new Uint8Array(width * rows.length);
  rows.forEach((row, y) => {
    for (let x = 0; x < row.length; x++) pixels[y * width + x] = Math.max(0, symbols.indexOf(row.charAt(x)));
  });
  return { width, pixels };
}

export function lookup<T>(entries: Readonly<Record<string, T>>, name?: string): T | undefined {
  return name && Object.hasOwn(entries, name) ? entries[name] : undefined;
}
