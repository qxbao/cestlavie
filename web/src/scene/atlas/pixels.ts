export type Rgba = readonly [red: number, green: number, blue: number, alpha: number];

// The alphabet in a sprite is its palette index, with spaces left transparent.
const symbols = " #hskweabcdnfgjlmoprtuvxyz0123456789";
const colours = [
  0, 0x302b36, 0x51404c, 0xdca17a, 0xa2645b, 0xf8e7bf, 0x252c37, 0xc77869,
  0x884e55, 0x65989a, 0x4a647b, 0x926444, 0xcda468, 0x76565e, 0x51404b,
  0x516b51, 0x7c9765, 0x4f6d55, 0x829c62, 0xc16a53, 0xf4ac73, 0x778b9d,
  0xc4dfd5, 0xead9b3, 0x758b9f, 0x333440, 0x343541, 0x525b65, 0x887a66,
  0xd9bd93, 0xe8bf93, 0xd49972, 0x4d5668, 0x745d68, 0x535866, 0xc1c9c5,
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
