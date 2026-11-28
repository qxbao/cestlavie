import { LifeIdentity } from "../Identity";
import { vi } from "../i18n";
import { LegacyPanel, StatBars } from "../play/bars";
import { portraitCostume } from "../portrait";
import type { LifeRun } from "../useLifeRun";

/** A Life has ended; before Judgment. Phase 9c turns this into the death sequence (docs/ui-design.md §7). */
export function DeathScreen({ run }: { run: LifeRun }) {
  const last = run.life!;
  return (
      <main className="mx-auto max-w-xl p-8 text-center" aria-label="Màn hình chết">
        <h1 className="text-3xl font-semibold">Kiếp đã kết thúc</h1>
        {last.deathLine && <p className="mt-2">{last.deathLine}</p>}
        <p className="mt-2 text-page-muted">
          {last.birthYear} – {last.year}, thọ {last.age} tuổi
        </p>
        <p className="mt-1 text-sm text-page-muted">
          {last.territoryName} · {last.polityName}
        </p>
        {last.identity && (
          <div className="mt-4 text-left">
            <LifeIdentity identity={last.identity} portrait={{
              age: last.age,
              work: run.shown?.work ?? last.work,
              ...portraitCostume(run.shown?.picture,
                run.shown?.residence?.territory ?? last.residence?.territory ?? run.snapshot?.residence?.territory ?? last.territory,
                last.year, run.shown?.pictureTerritory),
            }} />
          </div>
        )}
        {last.legacy && <LegacyPanel legacy={last.legacy} />}
        <div className="mt-6 text-left">
          <StatBars stats={last.stats} />
        </div>
        <button className="mt-8 rounded bg-amber-500 px-6 py-2 font-medium text-stone-900" onClick={run.acknowledgeDeath}>
          {vi.afterlife.toJudgment}
        </button>
      </main>
  );
}
