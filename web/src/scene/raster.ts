import { palette, type Rgba, type Sprite } from "./atlas/pixels";

export interface IndexedFrame {
  width: number;
  height: number;
  pixels: Uint16Array;
  palette: readonly Rgba[];
}

export function frame(width: number, height: number, colours = palette): IndexedFrame {
  return { width, height, pixels: new Uint16Array(width * height), palette: colours };
}

export function rect(target: IndexedFrame, x: number, y: number, w: number, h: number, colour: number) {
  const left = Math.max(0, x);
  const right = Math.min(target.width, x + w);
  if (right <= left) return;
  for (let row = Math.max(0, y); row < Math.min(target.height, y + h); row++) {
    const offset = row * target.width;
    target.pixels.fill(colour, offset + left, offset + right);
  }
}

export function stamp(target: IndexedFrame, art: Sprite, x: number, y: number, solid?: number, translucent = false) {
  const height = art.pixels.length / art.width;
  const left = Math.max(-x, 0);
  const right = Math.min(art.width, target.width - x);
  for (let row = Math.max(-y, 0); row < Math.min(height, target.height - y); row++) {
    const offset = (row + y) * target.width + x;
    const source = row * art.width;
    for (let col = left; col < right; col++) {
      const pixel = art.pixels[source + col];
      // Ordered dithering lets the world show through the Soul on the same indexed grid.
      if (pixel && (!translucent || ((row + y + col + x) & 1) === 0)) target.pixels[offset + col] = solid ?? pixel;
    }
  }
}
