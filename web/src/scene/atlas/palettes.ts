import type { Palette } from "./types";

/** One palette per light and per Realm: the Underworld in grey-blue, Hell in red-black, the Heavenly Court in
 *  gold-jade. Layers run from the furthest to the nearest. */
export const palettes: Record<string, Palette> = {
  day: { sky: ["#f4e6c6", "#e9c98e"], sun: "#d4472f", layers: ["#cdb88f", "#a98f64", "#6e5a3c", "#2e2418"], accent: "#c8402a", light: "#fff3d6", lamp: "#ffc766" },
  night: { sky: ["#1f2a47", "#37456b"], sun: "#ece6c8", layers: ["#34415f", "#2b3652", "#1f2841", "#111622"], accent: "#e8a53c", light: "#f6e7b0", lamp: "#ffa03a" },
  neutral: { sky: ["#c9c5bd", "#aaa69d"], sun: "#e7e3da", layers: ["#928e86", "#74716a", "#55534e", "#2c2b28"], accent: "#8a867c", light: "#efece4", lamp: "#ffd9a0" },
  blessed: { sky: ["#fcebaa", "#f1cb62"], sun: "#fff6cf", layers: ["#ecd078", "#cba743", "#2f9078", "#13584a"], accent: "#c58a1c", light: "#fffbe6", lamp: "#ffd23f" },
  shadow: { sky: ["#b4bfcb", "#8997a9"], sun: "#e1e8f0", layers: ["#8291a5", "#617288", "#41526a", "#243046"], accent: "#9fb4cc", light: "#e9eff6", lamp: "#7fb8ff" },
  torment: { sky: ["#5d1013", "#2b0709"], sun: "#ff5b36", layers: ["#7e1618", "#500d10", "#2c0608", "#0d0203"], accent: "#ff7a2e", light: "#ffb27a", lamp: "#ff3b1f" },
};
