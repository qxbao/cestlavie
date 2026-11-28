import { useEffect, useRef } from "react";
import type { Decision, LifeView, MortalView } from "../gen/cestlavie/v1/life_pb";
import { ContextHint } from "../ContextHint";
import { label, vi } from "../i18n";
import { stageOf } from "../useLifeRun";
import { chooseWithKey, decisionKey } from "../decisionKeys";

const RISK_STYLE: Record<string, string> = {
  low: "bg-emerald-900 text-emerald-200",
  medium: "bg-yellow-900 text-yellow-200",
  high: "bg-orange-900 text-orange-200",
  reckless: "bg-red-900 text-red-200",
};

/** Where and when a crossing happens: the mortal world on the mortal clock, apart from the Realm. */
function MortalPlace({ m }: { m: MortalView }) {
  return (
    <p className="text-sm text-page-sky">
      {vi.afterlife.crossingYear} {m.year} · {m.territoryName} · {m.polityName}
      {m.figure && (
        <span className="ml-2 text-page-sky">
          {m.figure.name} ({label(vi.roles, m.figure.role)}, {m.figure.age} {vi.figures.age})
        </span>
      )}
    </p>
  );
}

/** An event card, a quest step or a crossing: a crossing is drawn apart from the Realm scenes. */
export function DecisionCard({ decision, busy, onChoose, showText, auto = false }: {
  decision: Decision; busy: boolean; onChoose: (id: string) => void; showText?: boolean; auto?: boolean;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, [decision.eventId]);
  const crossing = decision.scene === "crossing";
  const quest = decision.scene === "quest";
  const frame = crossing
    ? "border-sky-400 bg-page-sky-panel"
    : quest
      ? "border-violet-400 bg-page-panel"
      : "border-amber-500 bg-page-panel";
  const button = crossing ? "bg-sky-300" : quest ? "bg-violet-300" : "bg-amber-500";
  const aria = crossing ? vi.afterlife.crossingScene : quest ? vi.afterlife.questScene : "Thẻ quyết định";
  return (
    <section aria-label={aria} className={`rounded border p-4 ${frame}`}
      onKeyDown={(event) => chooseWithKey(event, decision.choices, busy || auto, onChoose)}>
      {(crossing || quest) && (
        <p className="text-xs uppercase tracking-wide text-page-muted">{aria}</p>
      )}
      <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold text-page-ink">{decision.title}</h2>
      {decision.mortal && <MortalPlace m={decision.mortal} />}
      {showText && decision.text && <p className="mt-2 text-page-ink">{decision.text}</p>}
      <div className="mt-3 flex flex-wrap gap-2">
        {decision.choices.map((c, i) => (
          <button
            key={c.id}
            disabled={busy}
            aria-keyshortcuts={auto ? undefined : decisionKey(i)}
            className={`rounded px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50 ${button}`}
            onClick={() => onChoose(c.id)}
          >
            {!auto && decisionKey(i) && <kbd aria-hidden="true" className="mr-2 font-sans">{decisionKey(i)}.</kbd>}
            {c.label}
            {c.risk && (
              <span className={`ml-2 rounded px-2 py-0.5 text-xs font-normal ${RISK_STYLE[c.risk] ?? ""}`}>
                {label(vi.risk, c.risk)}
              </span>
            )}
          </button>
        ))}
      </div>
    </section>
  );
}

/** The scene between two stages: the Judgment, the Rebirth Gate's options with their costs, the Imprint to
 *  drop. The clock is stopped; the answer goes through Choose. */
export function Scene({ scene, life, busy, auto, onChoose }: {
  scene: Decision; life: LifeView; busy: boolean; auto: boolean; onChoose: (id: string) => void;
}) {
  const stage = stageOf(life);
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, [stage, scene.eventId]);
  const cost = (id: string) => life.gate?.options.find((o) => o.id === id)?.costText;
  const arriving = life.arrivingImprint;
  return (
    <section aria-label={scene.title} className="rounded border border-violet-400 bg-page-panel p-4"
      onKeyDown={(event) => chooseWithKey(event, scene.choices, busy || auto, onChoose)}>
      <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold">{scene.title}</h2>
      {stage === "judgment" && <ContextHint topic="judgment" />}
      {stage === "judgment" && life.judgment && !life.judgment.dissolution && (
        <p className="mt-2 text-page-violet">
          {vi.afterlife.judgmentRealm}: {life.judgment.realmName}
        </p>
      )}
      {stage === "gate" && life.gate?.forced && <p className="mt-2 text-sm text-page-muted">{vi.afterlife.forcedGate}</p>}
      {stage === "imprint" && arriving && (
        <p className="mt-2 text-sm text-page-muted">
          {vi.afterlife.imprintNew}: <span className="font-medium text-page-ink">{arriving.name}</span>. {arriving.text}
        </p>
      )}
      <div className="mt-3 flex flex-col gap-2">
        {scene.choices.map((c, i) => (
          <button
            key={c.id}
            disabled={busy}
            aria-keyshortcuts={auto ? undefined : decisionKey(i)}
            className="rounded bg-violet-300 px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50"
            onClick={() => onChoose(c.id)}
          >
            {!auto && decisionKey(i) && <kbd aria-hidden="true" className="mr-2 font-sans">{decisionKey(i)}.</kbd>}
            {stage === "imprint" ? `${vi.afterlife.drop} ${c.label}` : c.label}
            {stage === "gate" && cost(c.id) && (
              <span className="block text-sm font-normal text-stone-700">{cost(c.id)}</span>
            )}
          </button>
        ))}
      </div>
    </section>
  );
}
