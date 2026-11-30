import type { Rgba } from "./atlas/pixels";

/** A palette-indexed image: what the scene and portrait composers return and `blit` paints. Each frame builds its
 *  own palette (index 0 is transparent), so compare two frames by colour, not by index. */
export interface IndexedFrame {
  width: number;
  height: number;
  pixels: Uint16Array;
  palette: readonly Rgba[];
}
