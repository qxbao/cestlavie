import { box } from "./shapes";
import type { Atlas } from "./types";

/** Props by Pursuit tag, in local units with the base at the origin (about 30 wide). */
export const props: Atlas["props"] = {
  desk: [
    { d: box(-14, -14, 28, 3) + box(-12, -11, 3, 11) + box(9, -11, 3, 11), fill: "ink" },
    { d: box(-6, -19, 9, 5), fill: "accent" }, // an open book
  ],
  market_stall: [
    { d: box(-15, -12, 30, 12) + "M-17 -26h34l-3 8h-28Z", fill: "ink" },
    { d: box(-12, -16, 6, 4) + box(-3, -17, 6, 5) + box(6, -16, 6, 4), fill: "accent" },
  ],
  rifle: [
    { d: "M-16 -6L14 -22l1.5 3L-14 -3Z M-18 -7l5 -2l2 5l-5 2Z", fill: "ink" },
    { d: box(-2, -2, 2, 2), fill: "accent" },
  ],
  gambling_table: [
    { d: "M-14 -12a14 4 0 1 0 28 0a14 4 0 1 0 -28 0Z" + box(-2, -11, 4, 11), fill: "ink" },
    { d: box(-6, -16, 4, 4) + box(2, -16, 4, 4), fill: "light" },
  ],
  altar: [
    { d: box(-12, -14, 24, 3) + box(-10, -11, 20, 11), fill: "ink" },
    { d: box(-1, -30, 1.2, 16) + box(-5, -26, 1.2, 12) + box(4, -27, 1.2, 13), fill: "accent" }, // incense
  ],
  hearth: [
    { d: box(-10, -12, 20, 12) + "M-7 -12a7 5 0 0 1 14 0Z", fill: "ink" },
    { d: "M-1 -17c3 -4 -3 -7 1 -11c1 4 5 5 3 11Z", fill: "light", opacity: 0.8 }, // steam
  ],
};
