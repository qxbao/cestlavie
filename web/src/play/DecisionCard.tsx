import { useEffect, useRef, useState } from "react";
import type { ChoiceOption, Decision, LifeView, MortalView } from "../gen/cestlavie/v1/life_pb";
import { ContextHint } from "../ContextHint";
import { label, vi } from "../i18n";
import { stageOf } from "../useLifeRun";
import { chooseWithKey, decisionKey } from "../decisionKeys";
import { decisionStrings as s } from "./decisionStrings";
import { effectHint } from "./effects";
import "./decision.css";

/** Where and when a crossing happens: the mortal world on the mortal clock, apart from the Realm. */
function MortalPlace({ m }: { m: MortalView }) {
  return (
    <p className="mt-1 text-sm text-cham">
      {vi.afterlife.crossingYear} {m.year} · {m.territoryName} · {m.polityName}
      {m.figure && (
        <span className="ml-2">
          {m.figure.name} ({label(vi.roles, m.figure.role)}, {m.figure.age} {vi.figures.age})
        </span>
      )}
    </p>
  );
}

/** One numbered option: label, optional effect hint, risk chip. The chosen one presses before the card drops. */
function Option({ choice, index, busy, auto, extra, prefix, onChoose }: {
  choice: ChoiceOption; index: number; busy: boolean; auto: boolean; extra?: string; prefix?: string; onChoose: (id: string) => void;
}) {
  const [pressed, setPressed] = useState(false);
  const hint = effectHint(choice.effects);
  const key = decisionKey(index);
  return (
    <button
      type="button"
      disabled={busy}
      data-pressed={pressed}
      aria-keyshortcuts={auto ? undefined : key}
      style={{ "--i": index } as React.CSSProperties}
      className="decision-option"
      onClick={() => {
        setPressed(true);
        onChoose(choice.id);
      }}
    >
      {!auto && key && <kbd aria-hidden="true" className="mr-2 font-pixel text-lg text-accent">{key}.</kbd>}
      <span className="font-medium">{prefix}{choice.label}</span>
      {choice.risk && (
        <span className="risk-chip" data-risk={choice.risk}>{label(vi.risk, choice.risk)}</span>
      )}
      {hint && <span className="decision-effects">{hint}</span>}
      {extra && <span className="decision-effects">{extra}</span>}
    </button>
  );
}

/** The countdown bar shows while auto is on. The "Tự động chọn…" text shows only when the caller passes
 *  `autoChoosing` (PlayScreen then drops its own status), so the status is never announced twice. */
function AutoStatus({ bar, text }: { bar: boolean; text: boolean }) {
  if (!bar && !text) return null;
  return (
    <div>
      {bar && <div className="decision-auto-bar" aria-hidden="true" />}
      {text && <p role="status" className="mt-1 text-sm text-hoe">{vi.controls.autoChoosing}</p>}
    </div>
  );
}

/** An event card, a quest step or a crossing: a bottom sheet on a phone, a raised card on a desktop.
 *  `inline` renders it in the page flow at any width (inside a dialog). `autoChoosing` shows the countdown. */
export function DecisionCard({ decision, busy, onChoose, showText, auto = false, autoChoosing, inline = false, age, year }: {
  decision: Decision; busy: boolean; onChoose: (id: string) => void; showText?: boolean; auto?: boolean;
  autoChoosing?: boolean; inline?: boolean; age?: number; year?: number;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, [decision.eventId]);
  const embedded = inline || !!showText;
  const crossing = decision.scene === "crossing";
  const quest = decision.scene === "quest";
  const aria = crossing ? vi.afterlife.crossingScene : quest ? vi.afterlife.questScene : "Thẻ quyết định";
  const kicker = crossing ? s.kicker.crossing : quest ? s.kicker.quest : s.kicker.event;
  return (
    <section aria-label={aria} className={`decision-card ${embedded ? "decision-inline" : "decision-sheet"}`}
      onKeyDown={(event) => chooseWithKey(event, decision.choices, busy || auto, onChoose)}>
      {!embedded && <div className="decision-handle" aria-hidden="true" />}
      <p className="text-sm text-fg-2">
        {kicker}
        {age !== undefined && year !== undefined && <span> · {s.ageYear(age, year)}</span>}
      </p>
      <h2 ref={heading} tabIndex={-1} className="font-display text-xl font-bold">{decision.title}</h2>
      {decision.mortal && <MortalPlace m={decision.mortal} />}
      {showText && decision.text && <p className="mt-2">{decision.text}</p>}
      {/* The fact box (cham, with source) has no slot yet: Decision carries no brief, fact or source field. */}
      <div className="mt-3 flex flex-col gap-2">
        {decision.choices.map((c, i) => (
          <Option key={c.id} choice={c} index={i} busy={busy} auto={auto} onChoose={onChoose} />
        ))}
      </div>
      <AutoStatus bar={auto && !busy} text={!!autoChoosing} />
    </section>
  );
}

/** The scene between two stages: the Judgment, the Rebirth Gate's options with their costs, the Imprint to
 *  drop. The clock is stopped; the answer goes through Choose. Same card language in the lacquer skin. */
export function Scene({ scene, life, busy, auto, onChoose, autoChoosing }: {
  scene: Decision; life: LifeView; busy: boolean; auto: boolean; onChoose: (id: string) => void; autoChoosing?: boolean;
}) {
  const stage = stageOf(life);
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, [stage, scene.eventId]);
  const cost = (id: string) => life.gate?.options.find((o) => o.id === id)?.costText;
  const arriving = life.arrivingImprint;
  return (
    <section aria-label={scene.title} data-skin="afterlife" className="decision-card decision-scene"
      onKeyDown={(event) => chooseWithKey(event, scene.choices, busy || auto, onChoose)}>
      <h2 ref={heading} tabIndex={-1} className="font-display text-2xl font-bold text-gold">{scene.title}</h2>
      {stage === "judgment" && <ContextHint topic="judgment" />}
      {stage === "judgment" && life.judgment && !life.judgment.dissolution && (
        <p className="mt-2 text-gold">
          {vi.afterlife.judgmentRealm}: {life.judgment.realmName}
        </p>
      )}
      {stage === "gate" && life.gate?.forced && <p className="mt-2 text-sm text-fg-2">{vi.afterlife.forcedGate}</p>}
      {stage === "imprint" && arriving && (
        <p className="mt-2 text-sm text-fg-2">
          {vi.afterlife.imprintNew}: <span className="font-medium text-fg">{arriving.name}</span>. {arriving.text}
        </p>
      )}
      <div className="mt-3 flex flex-col gap-2 text-left">
        {scene.choices.map((c, i) => (
          <Option key={c.id} choice={c} index={i} busy={busy} auto={auto} onChoose={onChoose}
            extra={stage === "gate" ? cost(c.id) : undefined}
            prefix={stage === "imprint" ? `${vi.afterlife.drop} ` : undefined} />
        ))}
      </div>
      <AutoStatus bar={auto && !busy} text={!!autoChoosing} />
    </section>
  );
}
