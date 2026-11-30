import type { Legacy } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { composePortrait, type LifePortraitAppearance } from "../scene/composePortrait";
import { blit } from "../scene/blit";

/**
 * The epitaph card (roadmap proposal 2026-11-29, settled 2026-11-30): one 1080×1350 image of a finished Life to save
 * and share. Sơn mài ground with a gold rim, the pixel portrait drained of colour, the name and years, the place, the
 * Legacy radar, one kept Moment, the daily lot when the Soul drew one, and the share link when there is one. Drawn on a
 * canvas from what the client already holds: nothing is sent anywhere.
 */
export interface EpitaphData {
  name: string;
  sex: string;
  birthYear: number;
  deathYear: number;
  age: number;
  place: string;
  legacy?: Legacy;
  moment?: { year: number; line: string };
  lotDay?: string;
  url?: string;
  portrait?: LifePortraitAppearance;
}

const W = 1080;
const H = 1350;
const INK = "#ece3cf";
const MUTED = "#a99a82";
const GOLD = "#c9a24c";
const SON = "#c0412f";

/** Wraps a line to a width, at most maxLines lines (the last one ends in "…" when cut). */
function wrap(ctx: CanvasRenderingContext2D, text: string, width: number, maxLines: number): string[] {
  const words = text.split(/\s+/);
  const lines: string[] = [];
  let line = "";
  for (const word of words) {
    const next = line ? `${line} ${word}` : word;
    if (ctx.measureText(next).width <= width || !line) {
      line = next;
      continue;
    }
    lines.push(line);
    line = word;
    if (lines.length === maxLines) break;
  }
  if (lines.length < maxLines && line) lines.push(line);
  if (lines.length === maxLines && lines.join(" ").length < text.length) lines[maxLines - 1] = `${lines[maxLines - 1]!.replace(/\s*\S*$/, "")}…`;
  return lines;
}

function radar(ctx: CanvasRenderingContext2D, legacy: Legacy, cx: number, cy: number, r: number) {
  const values = [legacy.wealth, legacy.power, legacy.longevity, legacy.happiness, legacy.lineage, legacy.historicalMark];
  const names = [vi.legacy.wealth, vi.legacy.power, vi.legacy.longevity, vi.legacy.happiness, vi.legacy.lineage, vi.legacy.historicalMark];
  const at = (i: number, ratio: number) => {
    const a = ((-90 + i * 60) * Math.PI) / 180;
    return [cx + Math.cos(a) * r * ratio, cy + Math.sin(a) * r * ratio] as const;
  };
  ctx.lineWidth = 2;
  ctx.strokeStyle = "rgba(169,154,130,0.45)";
  for (const ring of [0.25, 0.5, 0.75, 1]) {
    ctx.beginPath();
    for (let i = 0; i < 6; i++) ctx[i ? "lineTo" : "moveTo"](...at(i, ring));
    ctx.closePath();
    ctx.stroke();
  }
  ctx.beginPath();
  values.forEach((v, i) => ctx[i ? "lineTo" : "moveTo"](...at(i, Math.max(0, Math.min(100, v)) / 100)));
  ctx.closePath();
  ctx.fillStyle = "rgba(201,162,76,0.4)";
  ctx.fill();
  ctx.strokeStyle = SON;
  ctx.lineWidth = 4;
  ctx.stroke();
  ctx.fillStyle = MUTED;
  ctx.font = '26px "Be Vietnam Pro", sans-serif';
  names.forEach((name, i) => {
    const [x, y] = at(i, 1.22);
    ctx.textAlign = x < cx - 6 ? "right" : x > cx + 6 ? "left" : "center";
    ctx.fillText(`${name} ${values[i]}`, x, y + 9);
  });
  ctx.textAlign = "left";
}

/** Draws the card on a canvas of its own and returns it as a PNG blob. */
export async function drawEpitaph(data: EpitaphData): Promise<Blob | null> {
  if (typeof document === "undefined") return null;
  await document.fonts?.ready;
  const canvas = document.createElement("canvas");
  canvas.width = W;
  canvas.height = H;
  const ctx = canvas.getContext("2d");
  if (!ctx) return null;

  const ground = ctx.createRadialGradient(W * 0.3, 0, 40, W * 0.5, H * 0.4, H);
  ground.addColorStop(0, "#2a1e15");
  ground.addColorStop(1, "#130e0b");
  ctx.fillStyle = ground;
  ctx.fillRect(0, 0, W, H);
  ctx.strokeStyle = GOLD;
  ctx.lineWidth = 6;
  ctx.strokeRect(36, 36, W - 72, H - 72);
  ctx.lineWidth = 2;
  ctx.strokeRect(52, 52, W - 104, H - 104);

  ctx.fillStyle = GOLD;
  ctx.font = 'italic 34px "Alegreya", serif';
  ctx.textAlign = "center";
  ctx.fillText("c'est la vie", W / 2, 120);

  if (data.portrait) {
    const frame = composePortrait({ kind: "life", sex: data.sex, ...data.portrait });
    const small = document.createElement("canvas");
    small.width = frame.width;
    small.height = frame.height;
    if (blit(small, frame)) {
      ctx.imageSmoothingEnabled = false;
      ctx.filter = "grayscale(0.55) sepia(0.2)";
      ctx.drawImage(small, W / 2 - 120, 160, 240, 240);
      ctx.filter = "none";
      ctx.strokeStyle = GOLD;
      ctx.lineWidth = 3;
      ctx.strokeRect(W / 2 - 120, 160, 240, 240);
    }
  }

  ctx.fillStyle = INK;
  ctx.font = 'bold 76px "Alegreya", serif';
  for (const [i, line] of wrap(ctx, data.name, W - 200, 2).entries()) ctx.fillText(line, W / 2, 500 + i * 80);
  ctx.fillStyle = SON;
  ctx.font = '44px "Alegreya", serif';
  ctx.fillText(`${data.birthYear} – ${data.deathYear}`, W / 2, 600);
  ctx.fillStyle = MUTED;
  ctx.font = '32px "Be Vietnam Pro", sans-serif';
  ctx.fillText(`${data.place} · ${data.age} ${vi.figures.age}`, W / 2, 650);
  ctx.textAlign = "left";

  if (data.legacy) radar(ctx, data.legacy, W / 2, 905, 150);

  let y = 1150;
  if (data.moment) {
    ctx.fillStyle = INK;
    ctx.font = 'italic 34px "Alegreya", serif';
    ctx.textAlign = "center";
    for (const line of wrap(ctx, `★ ${data.moment.year}: ${data.moment.line}`, W - 220, 3)) {
      ctx.fillText(line, W / 2, y);
      y += 44;
    }
  }
  ctx.textAlign = "center";
  ctx.fillStyle = GOLD;
  ctx.font = '28px "Be Vietnam Pro", sans-serif';
  const footer = [data.lotDay && vi.epitaph.lot(data.lotDay), data.url?.replace(/^https?:\/\//, "")].filter(Boolean).join("  ·  ");
  if (footer) ctx.fillText(footer, W / 2, H - 90);
  return new Promise((resolve) => canvas.toBlob(resolve, "image/png"));
}
