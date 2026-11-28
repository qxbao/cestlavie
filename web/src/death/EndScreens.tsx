import { vi } from "../i18n";
import type { LifeRun } from "../useLifeRun";
import { StartSoulForm } from "../landing/Landing";

/** The end of a Soul: Dissolution or Abiding. Phase 9c restyles these (docs/ui-design.md §7). */
export function EndScreen({ run, onChronicle }: { run: LifeRun; onChronicle: () => void }) {
  const dissolved = !run.abided;
  return (
    <main className="mx-auto max-w-xl p-8 text-center" aria-label={dissolved ? vi.afterlife.dissolvedTitle : vi.afterlife.abidedTitle}>
      <h1 className="text-3xl font-semibold">{dissolved ? vi.afterlife.dissolvedTitle : vi.afterlife.abidedTitle}</h1>
      <p className="mt-4 text-page-ink">{dissolved ? run.life?.judgment?.text : vi.afterlife.abidedText}</p>
      <div className="mt-8 flex flex-wrap justify-center gap-2">
        <StartSoulForm title={vi.afterlife.newSoul} busy={run.busy} onStart={run.start} />
        <button className="rounded border border-page-border px-4 py-2" onClick={onChronicle}>
          {vi.chronicle.title}
        </button>
        <button className="rounded border border-page-border px-4 py-2" onClick={run.leave}>
          {vi.cycle.toList}
        </button>
      </div>
    </main>
  );
}
