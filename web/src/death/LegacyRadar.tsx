import type { Legacy } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";

const AXES: (keyof typeof vi.legacy)[] = ["wealth", "power", "longevity", "happiness", "lineage", "historicalMark"];
const CENTER = { x: 130, y: 112 };
const RADIUS = 78;

const point = (axis: number, ratio: number, radius = RADIUS) => {
  const angle = ((-90 + axis * 60) * Math.PI) / 180;
  return { x: CENTER.x + Math.cos(angle) * radius * ratio, y: CENTER.y + Math.sin(angle) * radius * ratio };
};
const polygon = (ratios: number[]) => ratios.map((r, i) => point(i, r)).map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(" ");

/** The six axes of Legacy as a radar, with the same numbers as a list for screen readers and for reading off. */
export function LegacyRadar({ legacy }: { legacy: Legacy }) {
  const values = [legacy.wealth, legacy.power, legacy.longevity, legacy.happiness, legacy.lineage, legacy.historicalMark];
  return (
    <section aria-label={vi.legacyTitle} className="grid items-center gap-4 sm:grid-cols-[minmax(0,304px)_1fr]">
      {/* The viewBox reaches 22 units past each side of the 260-wide chart, so the longest label (Dấu ấn lịch sử) is not cut. */}
      <svg viewBox="-22 0 304 224" className="mx-auto w-full max-w-[304px] text-fg-2" aria-hidden="true">
        {[0.25, 0.5, 0.75, 1].map((ring) => (
          <polygon key={ring} points={polygon(AXES.map(() => ring))} fill="none" stroke="currentColor" strokeOpacity={0.45} />
        ))}
        {AXES.map((key, i) => {
          const end = point(i, 1);
          const text = point(i, 1, RADIUS + 14);
          return (
            <g key={key}>
              <line x1={CENTER.x} y1={CENTER.y} x2={end.x} y2={end.y} stroke="currentColor" strokeOpacity={0.35} />
              <text x={text.x} y={text.y + 3} fontSize={10} fill="currentColor"
                textAnchor={text.x < CENTER.x - 4 ? "end" : text.x > CENTER.x + 4 ? "start" : "middle"}>
                {vi.legacy[key]}
              </text>
            </g>
          );
        })}
        <polygon points={polygon(values.map((v) => Math.max(0, Math.min(100, v)) / 100))}
          className="fill-hoe/40 stroke-son" strokeWidth={2} strokeLinejoin="round" />
        {values.map((v, i) => {
          const p = point(i, Math.max(0, Math.min(100, v)) / 100);
          return <circle key={AXES[i]} cx={p.x} cy={p.y} r={3} className="fill-son" />;
        })}
      </svg>
      <dl className="space-y-2">
        {AXES.map((key, i) => (
          <div key={key} className="grid grid-cols-[7.5rem_1fr_3ch] items-center gap-2 text-sm">
            <dt className="text-fg-2">{vi.legacy[key]}</dt>
            <dd className="contents">
              <span aria-hidden="true" className="h-2 bg-surface-2 outline outline-1 outline-line">
                <span className="block h-full bg-hoe" style={{ width: `${values[i]}%` }} />
              </span>
              <span className="text-right tabular-nums">{values[i]}</span>
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
