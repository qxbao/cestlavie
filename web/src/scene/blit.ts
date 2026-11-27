import type { IndexedFrame } from "./raster";

export function blit(canvas: HTMLCanvasElement, frame: IndexedFrame): boolean {
  if (typeof CanvasRenderingContext2D === "undefined") return false;
  const context = canvas.getContext("2d");
  if (!context) return false;
  const image = context.createImageData(frame.width, frame.height);
  const rgba = new Uint8ClampedArray(frame.palette.length * 4);
  frame.palette.forEach((colour, i) => rgba.set(colour, i * 4));
  const colours = new Uint32Array(rgba.buffer);
  const pixels = new Uint32Array(image.data.buffer, image.data.byteOffset, frame.pixels.length);
  for (let i = 0; i < pixels.length; i++) pixels[i] = colours[frame.pixels[i] ?? 0] ?? 0;
  context.putImageData(image, 0, 0);
  return true;
}
