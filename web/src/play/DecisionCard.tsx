import { RiskMark } from "../ui/RiskMark";
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import type { ChoiceOption, Decision, JobOffer, LifeView, MortalView } from "../gen/cestlavie/v1/life_pb";
import { ContextHint } from "../ContextHint";
import { HelpBox } from "../safety";
import { label, vi } from "../i18n";
import { stageOf } from "../useLifeRun";
import { chooseWithKey, decisionKey } from "../decisionKeys";
import { decisionStrings as s } from "./decisionStrings";
import { compactMoney, nominalMoney } from "../money";
import { effectHint } from "./effects";
import "./decision.css";
import { prefersReducedMotion } from "../readingPreferences";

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

/** The detail of a job board offer (as on 1in8b's board): the starting rank, the yearly pay with its change against
 *  the current pay (none while unemployed), then the one reason the job is offered. */
function OfferLines({ offer, unit }: { offer: JobOffer; unit: string }) {
  const change = !offer.compared ? "" : offer.payChange === 0 ? s.job.samePay
    : `${offer.payChange > 0 ? "+" : "−"}${Math.abs(offer.payChange)}%`;
  const pay = offer.pay ? `${compactMoney(offer.pay.nominal, unit)}${s.job.perYear}` : "";
  const facts = [offer.rankName, pay, change].filter(Boolean).join(" · ");
  return (
    <>
      {facts && <span className="decision-effects" title={offer.pay ? nominalMoney(offer.pay.nominal, unit) : undefined}>{facts}</span>}
      {offer.reason && <span className="decision-effects">{offer.reason}</span>}
    </>
  );
}

/** One numbered option: number badge, label, effect hint, risk chip. The chosen one presses before the modal leaves. */
function Option({ choice, index, busy, auto, picked, previous, extra, prefix, unit, onChoose }: {
  choice: ChoiceOption; index: number; busy: boolean; auto: boolean; picked?: boolean; previous?: boolean; extra?: string; prefix?: string; unit?: string;
  onChoose: (id: string) => void;
}) {
  const [pressed, setPressed] = useState(false);
  const hint = effectHint(choice.effects);
  const key = decisionKey(index);
  const note = [hint, extra].filter(Boolean).join(" · ");
  const price = choice.price && choice.price.nominal > 0 ? compactMoney(choice.price.nominal, unit ?? "") : "";
  return (
    <button
      type="button"
      disabled={busy}
      data-pressed={pressed}
      data-auto-pick={picked ? "true" : undefined}
      aria-keyshortcuts={auto ? undefined : key}
      style={{ "--i": index } as React.CSSProperties}
      className="btn btn-ghost decision-option"
      onClick={() => {
        setPressed(true);
        onChoose(choice.id);
      }}
    >
      {!auto && key && <kbd aria-hidden="true" className="decision-badge">{key}</kbd>}
      <span className="decision-option-body">
        {picked && <span className="decision-auto-pick">{s.autoPick}</span>}
        {previous && !picked && <span className="decision-auto-pick">{s.lastTime}</span>}
        <span className="decision-option-label">{prefix}{choice.label}{price && <b className="ml-2 font-mono text-sm tabular-nums" title={choice.price ? nominalMoney(choice.price.nominal, unit ?? "") : undefined}>{price}</b>}</span>
        {choice.detail && <span className="decision-effects">{choice.detail}</span>}
        {choice.offer && <OfferLines offer={choice.offer} unit={unit ?? ""} />}
        {choice.prospect && (
          <span className="decision-effects">
            {[choice.prospect.name, `${choice.prospect.age} ${vi.figures.age}`, choice.prospect.work].filter(Boolean).join(" · ")}
          </span>
        )}
        {note && <span className="decision-effects">{note}</span>}
        {/* The risk sits under the words, so they keep the card's full width; a low risk is the norm and goes unsaid. */}
        {choice.risk && choice.risk !== "low" && (
          <RiskMark level={choice.risk} className="decision-risk">{label(vi.risk, choice.risk)}</RiskMark>
        )}
      </span>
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
      {text && <p role="status" className="mt-2 text-sm text-hoe">{vi.controls.autoChoosing}</p>}
    </div>
  );
}

const FOCUSABLE = "button:not([disabled]), [href], input, select, textarea, [tabindex]:not([tabindex='-1'])";

/** Keeps Tab inside the modal; the heading (focused on open) counts as before the first control. */
function trapTab(event: KeyboardEvent<HTMLElement>) {
  if (event.key !== "Tab") return;
  const items = Array.from(event.currentTarget.querySelectorAll<HTMLElement>(FOCUSABLE));
  const first = items[0];
  const last = items[items.length - 1];
  if (!first || !last) return;
  const active = document.activeElement;
  if (event.shiftKey && (active === first || !items.includes(active as HTMLElement))) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && active === last) {
    event.preventDefault();
    first.focus();
  }
}

/** The column a desktop modal covers: the closest `[data-decision-host]`, else the element that holds the
 *  card (PlayScreen's centre column). */
const DESKTOP = "(min-width: 1024px)";

/** A modal portalled into the closest `.game-shell` (so the skin tokens apply), dimmed backdrop, pop-in card.
 *  From 1024px it covers only the centre column (side columns stay readable, as in 1in8b); below, the page. Escape does not close it: a choice is required. On unmount a faded clone
 *  of the backdrop plays the exit, so the caller's state change is never delayed. */
function Modal({ label: name, title, lacquer, onKeyDown, children }: {
  label: string; title: string; lacquer?: boolean; onKeyDown: (event: KeyboardEvent<HTMLElement>) => void; children: ReactNode;
}) {
  // "Để sau" (1in8b's set aside): the card folds into a bar in the page so the player can read the ledger and
  // panels; the clock stays stopped because the card is still unanswered. "Mở lại" brings the modal back.
  const [aside, setAside] = useState(false);
  if (aside) {
    return (
      <div role="status" className="decision-aside panel">
        <div className="min-w-0">
          <p className="text-sm font-semibold">{s.aside.waiting}</p>
          <p className="truncate text-sm text-fg-2">{title}</p>
        </div>
        <button type="button" className="btn btn-primary shrink-0" onClick={() => setAside(false)}>{s.aside.reopen}</button>
      </div>
    );
  }
  return <ModalBody label={name} lacquer={lacquer} onKeyDown={onKeyDown} onAside={() => setAside(true)}>{children}</ModalBody>;
}

function ModalBody({ label: name, lacquer, onKeyDown, onAside, children }: {
  label: string; lacquer?: boolean; onKeyDown: (event: KeyboardEvent<HTMLElement>) => void; onAside: () => void; children: ReactNode;
}) {
  const marker = useRef<HTMLSpanElement>(null);
  const backdrop = useRef<HTMLDivElement>(null);
  const [host, setHost] = useState<Element | null>(null);
  useLayoutEffect(() => {
    setHost(marker.current?.closest(".game-shell") ?? document.body);
  }, []);
  // The number keys answer the card even after a click elsewhere (a speed button) took the focus away from it.
  const keys = useRef(onKeyDown);
  useEffect(() => {
    keys.current = onKeyDown;
  }, [onKeyDown]);
  useEffect(() => {
    const away = (event: globalThis.KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (backdrop.current?.contains(target) || target?.closest("input, textarea, select, [contenteditable=true], dialog")) return;
      keys.current({
        key: event.key, repeat: event.repeat, altKey: event.altKey, ctrlKey: event.ctrlKey, metaKey: event.metaKey,
        shiftKey: event.shiftKey, defaultPrevented: event.defaultPrevented, nativeEvent: event,
        preventDefault: () => event.preventDefault(),
      } as unknown as KeyboardEvent<HTMLElement>);
    };
    window.addEventListener("keydown", away);
    return () => window.removeEventListener("keydown", away);
  }, []);
  useEffect(() => {
    const node = backdrop.current;
    if (!node || !host) return;
    node.querySelector<HTMLElement>("h2")?.focus();
    const column = marker.current?.closest<HTMLElement>("[data-decision-host]") ?? marker.current?.parentElement;
    const fit = () => {
      const box = column?.getBoundingClientRect();
      if (column && box && box.width > 0 && window.matchMedia?.(DESKTOP).matches) {
        node.dataset.column = "true";
        node.style.setProperty("--col-left", `${box.left}px`);
        node.style.setProperty("--col-width", `${box.width}px`);
        // Start below the sticky HUD, which stays lit like the side columns.
        const hud = document.querySelector<HTMLElement>("header.hud")?.getBoundingClientRect();
        node.style.setProperty("--col-top", `${Math.max(0, hud?.bottom ?? 0)}px`);
      } else {
        delete node.dataset.column;
      }
    };
    fit();
    const observer = typeof ResizeObserver === "undefined" || !column ? undefined : new ResizeObserver(fit);
    if (column) observer?.observe(column);
    window.addEventListener("resize", fit);
    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", fit);
      if (prefersReducedMotion()) return;
      const ghost = node.cloneNode(true) as HTMLElement;
      ghost.classList.add("modal-leaving");
      ghost.setAttribute("aria-hidden", "true");
      ghost.setAttribute("inert", "");
      ghost.querySelectorAll("[role]").forEach((el) => el.removeAttribute("role"));
      ghost.querySelectorAll("[id]").forEach((el) => el.removeAttribute("id"));
      host.appendChild(ghost);
      setTimeout(() => ghost.remove(), 240);
    };
  }, [host]);
  return (
    <>
      <span ref={marker} hidden />
      {host && createPortal(
        <div ref={backdrop} className={`modal-backdrop${lacquer ? " decision-lacquer" : ""}`}>
          <section role="dialog" aria-modal="true" aria-label={name}
            className={`modal-card panel decision-card${lacquer ? " decision-scene" : ""}`}
            onKeyDown={(event) => {
              trapTab(event);
              onKeyDown(event);
            }}>
            <button type="button" className="decision-aside-btn btn btn-ghost" onClick={onAside}>{s.aside.button}</button>
            {children}
          </section>
        </div>,
        host,
      )}
    </>
  );
}

/** An event card, a quest step or a crossing, as a modal. `inline` (or `showText`) renders it in the page flow
 *  (inside a dialog). `autoChoosing` shows the countdown. */
export function DecisionCard({ decision, busy, onChoose, showText, auto = false, autoChoosing, autoPick, inline = false, age, year, realmYear, unit }: {
  decision: Decision; busy: boolean; onChoose: (id: string) => void; showText?: boolean; auto?: boolean;
  autoChoosing?: boolean; autoPick?: string; inline?: boolean; age?: number; year?: number; unit?: string;
  /** In an Afterlife the kicker names the year in the Realm instead of an age and a calendar year. */
  realmYear?: number;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  const embedded = inline || !!showText;
  useEffect(() => {
    if (embedded) heading.current?.focus();
  }, [decision.eventId, embedded]);
  const crossing = decision.scene === "crossing";
  const quest = decision.scene === "quest";
  const aria = crossing ? vi.afterlife.crossingScene : quest ? vi.afterlife.questScene : "Thẻ quyết định";
  // A card that remembers offers the answer given last time first.
  const choices = decision.previous
    ? [...decision.choices].sort((a, b) => Number(b.id === decision.previous) - Number(a.id === decision.previous))
    : decision.choices;
  const kicker = crossing ? s.kicker.crossing : quest ? s.kicker.quest : s.kicker.event;
  const body = (
    <>
      <p className="decision-kicker">
        {kicker}
        {realmYear !== undefined ? <span> · {vi.afterlife.yearInRealm} {realmYear}</span>
          : age !== undefined && year !== undefined && <span> · {s.ageYear(age, year)}</span>}
      </p>
      <h2 ref={heading} tabIndex={-1} className="decision-title">{decision.title}</h2>
      {decision.mortal && <MortalPlace m={decision.mortal} />}
      {decision.text && <p className="decision-text">{decision.text}</p>}
      <HelpBox tags={decision.heavy} />
      {(decision.figures ?? []).length > 0 && (
        <dl className="mt-2 grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 text-sm">
          {(decision.figures ?? []).map((figure) => (
            <div key={figure.label} className="contents">
              <dt className="text-fg-2">{figure.label}</dt>
              <dd className="text-right font-mono tabular-nums" title={figure.amount ? nominalMoney(figure.amount.nominal, unit ?? "") : undefined}>
                {figure.amount ? compactMoney(figure.amount.nominal, unit ?? "") : ""}
              </dd>
            </div>
          ))}
        </dl>
      )}
      {/* The fact box (cham, with source) has no slot yet: Decision carries no brief, fact or source field. */}
      {!auto && choices.some((c) => c.risk) && <ContextHint topic="risk" />}
      <div className="decision-options">
        {choices.map((c, i) => (
          <Option key={c.id} choice={c} index={i} busy={busy} auto={auto} picked={auto && autoPick === c.id} previous={c.id === decision.previous} unit={unit} onChoose={onChoose} />
        ))}
      </div>
      <AutoStatus bar={auto && !busy} text={!!autoChoosing} />
    </>
  );
  const onKeyDown = (event: KeyboardEvent<HTMLElement>) => chooseWithKey(event, choices, busy || auto, onChoose);
  if (embedded) {
    return (
      <section aria-label={aria} className="decision-card decision-inline panel" onKeyDown={onKeyDown}>{body}</section>
    );
  }
  return <Modal key={decision.eventId} label={aria} title={decision.title} onKeyDown={onKeyDown}>{body}</Modal>;
}

/** "Vì …": the deeds the Faith weighed, most frequent first, so the verdict is never a bare Realm name. The rule that
 *  matched is not sent (only its text), so this lists what was on the scale, not which of it tipped it. */
function JudgmentBecause({ deeds }: { deeds: readonly { kind: string }[] }) {
  const counts = new Map<string, number>();
  for (const d of deeds) counts.set(d.kind, (counts.get(d.kind) ?? 0) + 1);
  const top = [...counts].sort((a, b) => b[1] - a[1]).slice(0, 4).map(([kind, n]) => `${vi.deeds[kind] ?? kind} × ${n}`);
  return <p className="mt-2 text-sm text-fg-2">{top.length ? vi.afterlife.judgmentBecause(top.join(", ")) : vi.afterlife.judgmentNoDeeds}</p>;
}

/** The scene between two stages: the Judgment, the Rebirth Gate's options with their costs, the Imprint to
 *  drop. The clock is stopped; the answer goes through Choose. Same modal in the lacquer + gold look. */
export function Scene({ scene, life, busy, auto, onChoose, autoChoosing, autoPick }: {
  scene: Decision; life: LifeView; busy: boolean; auto: boolean; onChoose: (id: string) => void; autoChoosing?: boolean;
  autoPick?: string;
}) {
  const stage = stageOf(life);
  const cost = (id: string) => life.gate?.options.find((o) => o.id === id)?.costText;
  const arriving = life.arrivingImprint;
  return (
    <Modal key={`${stage}/${scene.eventId}`} label={scene.title} title={scene.title} lacquer
      onKeyDown={(event) => chooseWithKey(event, scene.choices, busy || auto, onChoose)}>
      <h2 tabIndex={-1} className="decision-title text-gold">{scene.title}</h2>
      {stage === "judgment" && <ContextHint topic="judgment" />}
      {stage === "judgment" && life.judgment && !life.judgment.dissolution && (
        <p className="mt-2 text-gold">
          {vi.afterlife.judgmentRealm}: {life.judgment.realmName}
        </p>
      )}
      {scene.text && <p className="decision-text">{scene.text}</p>}
      {stage === "judgment" && <JudgmentBecause deeds={life.deeds ?? []} />}
      {stage === "gate" && life.gate?.forced && <p className="mt-2 text-sm text-fg-2">{vi.afterlife.forcedGate}</p>}
      {stage === "gate" && !life.gate?.forced && life.gate?.grade && (
        <p className="mt-2 text-sm text-gold">
          {vi.afterlife.record}: {vi.afterlife.recordGrades[life.gate.grade] ?? life.gate.grade}
        </p>
      )}
      {stage === "imprint" && arriving && (
        <p className="mt-2 text-sm text-fg-2">
          {vi.afterlife.imprintNew}: <span className="font-medium text-fg">{arriving.name}</span>. {arriving.text}
        </p>
      )}
      <div className="decision-options">
        {scene.choices.map((c, i) => (
          <Option key={c.id} choice={c} index={i} busy={busy} auto={auto} picked={auto && autoPick === c.id} onChoose={onChoose}
            extra={stage === "gate" ? cost(c.id) : undefined}
            prefix={stage === "imprint" ? `${vi.afterlife.drop} ` : undefined} />
        ))}
      </div>
      <AutoStatus bar={auto && !busy} text={!!autoChoosing} />
    </Modal>
  );
}
