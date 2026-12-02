import { RiskMark } from "./ui/RiskMark";
import { Icon } from "./ui/icons";
import { useEffect, useRef, useState, type ReactNode } from "react";
import type { AfterlifeSpendOption, AutoSpend, Entry, LifestyleGroup, SpendOption } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { compactMoney, moneyNumber, nominalMoney } from "./money";
import { decisionStrings } from "./play/decisionStrings";
import { effectHint } from "./play/effects";
import "./play/decision.css";
import { Notice } from "./ui/Notice";

type Option = SpendOption | AfterlifeSpendOption;
type Group = { key: string; title: string; text: string; options: { option: Option; variant: string }[] };

/** Kinds that are not a purchase: they sit in the closed "Lối sống" disclosure. */
const WAYS_OF_LIVING = new Set(["sell", "sellasset", "quit"]);
/** How many rows "Nên làm lúc này" shows before the rest go under "Xem thêm". */
const FEATURED = 6;
/** Holdings to buy, not a spend or a plan: they never lead the list. */
const HOLDING_KINDS = new Set(["asset", "assetcredit", "business"]);

/** Afterlife quotes carry no group key: "Đi biển (cùng bạn bè)" and "Đi biển – một mình" share the stem before " (" or " – ". */
function stemOf(title: string): { stem: string; variant: string } {
  const cut = title.search(/ \(| – /);
  if (cut < 0) return { stem: title, variant: "" };
  const variant = title.slice(cut).replace(/^ – /, "").replace(/^ \(/, "").replace(/\)$/, "").trim();
  return { stem: title.slice(0, cut), variant };
}

/** Options with the server's group key become one row with a pill per variant, in order of first appearance. */
function groupOptions(options: readonly Option[]): Group[] {
  const groups = new Map<string, Group>();
  for (const option of options) {
    const keyed = "group" in option && option.group ? option : undefined;
    const { stem, variant } = keyed ? { stem: keyed.groupTitle, variant: keyed.variant } : stemOf(option.title);
    const key = keyed ? `group/${keyed.group}` : `${option.kind}/${stem}`;
    const group = groups.get(key) ?? { key, title: stem, text: keyed?.groupText ?? "", options: [] };
    group.options.push({ option, variant });
    groups.set(key, group);
  }
  return [...groups.values()];
}

function priceOf(option: Option, unit: string) {
  if (typeof option.price === "bigint") {
    const free = option.price === 0n;
    return { text: free ? "" : compactMoney(Number(option.price), unit), exact: `${moneyNumber(option.price)} ${unit}`, real: "", free };
  }
  if (!option.price) return { text: "", exact: "", real: "", free: false };
  const free = option.price.nominal === 0;
  return {
    text: free ? "" : compactMoney(option.price.nominal, unit),
    exact: nominalMoney(option.price.nominal, unit),
    real: free ? "" : vi.money.realDollars(moneyNumber(option.price.real)),
    free,
  };
}

/** A sale (a business or an asset), a closure, a move to another Territory or a divorce filing cannot be taken back: the first press asks,
 *  the second does it (the same pattern as the Cơ nghiệp card). Content marks such spend rows with `confirm`. */
const needsSecondTap = (option: Option) =>
  option.kind === "sell" || option.kind === "sellasset" || option.kind === "quit" || ("confirm" in option && option.confirm);

/** What the money lacks for an unaffordable option, in the currency of its price (0 when nothing is missing). */
function shortfallOf(option: Option): number {
  if (typeof option.shortfall === "bigint") return Number(option.shortfall);
  return option.shortfall?.nominal ?? 0;
}

/** The "not enough money" line of a row: the smallest amount missing across its variants. */
function unaffordableLine(group: Group, unit: string): string {
  const missing = group.options.map(({ option }) => shortfallOf(option)).filter((n) => n > 0);
  return missing.length ? vi.money.shortBy(compactMoney(Math.min(...missing), unit)) : vi.money.unaffordable;
}

function isDark(option: Option) {
  return "dark" in option && option.dark;
}

/** The expected direction of an option's effects, summed: the more it helps, the earlier it is listed. */
function usefulness(option: Option) {
  if (!("effects" in option)) return 0;
  return option.effects.reduce((sum, e) => sum + (e.key === "money" ? 0 : e.delta || e.direction), 0);
}

const groupAffordable = (group: Group) => group.options.some(({ option }) => option.affordable);
const groupScore = (group: Group) => Math.max(...group.options.map(({ option }) => usefulness(option)));
/** A free row (look for another job, try the dream job, look for a business): no stat effects to rank it by, so it
 *  always leads the list instead of sinking under "Xem thêm". */
const groupFree = (group: Group) => group.options.every(({ option }) => priceOf(option, "").free);
const isPlan = (option: Option) => "plan" in option && option.plan;
/** A Quan lộ row: a bid for an Office, or what an Office still asks. */
const isOffice = (group: Group) => group.options.every(({ option }) => "kind" in option && option.kind === "office");

/** Exact deltas of an option, then its own hint (a plan row's promise). */
function describe(option: Option): string {
  if (!("effects" in option) && "risk" in option && option.risk) return vi.money.afterlifeLoss;
  return "effects" in option ? effectHint(option.effects) : "";
}

function Marks({ option }: { option: Option }) {
  const riskId = "risk" in option ? option.risk : undefined;
  const risk = riskId && riskId !== "low" ? vi.risk[riskId as keyof typeof vi.risk] : undefined;
  if (!risk && !isDark(option)) return null;
  return (
    <span className="flex flex-wrap items-center gap-x-2 text-xs">
      {risk && riskId && <RiskMark level={riskId}>{risk}</RiskMark>}
      {isDark(option) && <span className="font-medium text-son">{decisionStrings.dark}</span>}
    </span>
  );
}

function Row({ group, unit, busy, asking, working, onSpend }: {
  group: Group;
  unit: string;
  busy: boolean;
  /** The choice id waiting for its second press. */
  asking: string;
  /** The choice id on its way to the server. */
  working: string;
  onSpend: (option: Option) => void;
}) {
  const [head] = group.options;
  if (!head) return null;
  const first = head.option;
  // A row already used this year (the job search, once a year from here or from "Tìm việc") stays in place, disabled.
  const taken = "taken" in first && first.taken;
  // A row that cannot be used now (the business plan row while every business slot is held) stays, locked, with why.
  const locked = "locked" in first ? first.locked : "";
  const affordable = taken || Boolean(locked) || groupAffordable(group);
  const single = group.options.length === 1;
  const hint = taken ? vi.work.searched : locked || ("hint" in first && first.hint ? first.hint : "");
  // What it does and why it cannot be bought yet, each on its own line (never one line led by a stray dot).
  const lines = [single ? describe(first) : "", affordable ? "" : unaffordableLine(group, unit)].filter(Boolean);
  const description = (
    <>
      {(single ? hint : group.text) && <span className="block text-xs text-fg-2">{single ? hint : group.text}</span>}
      {lines.map((line) => <span key={line} className="block text-xs text-fg-2">{line}</span>)}
    </>
  );
  if (single && isNote(head.option)) {
    return (
      <li className="spend-row spend-option" data-dim>
        <span className="min-w-0 space-y-1">
          <span className="block font-semibold spend-row-title">{head.option.title}</span>
          <span className="block text-xs text-fg-2">{noteText(head.option)}</span>
        </span>
      </li>
    );
  }
  if (single) {
    const { option } = head;
    const price = priceOf(option, unit);
    return (
      <li>
        <button
          type="button"
          disabled={busy || !option.affordable || taken || Boolean(locked)}
          data-locked={!option.affordable || taken || Boolean(locked)}
          data-dark={isDark(option)}
          data-plan={isPlan(option)}
          onClick={() => onSpend(option)}
          className="spend-row spend-option"
        >
          <span className="min-w-0 space-y-1">
            <span className="block font-semibold spend-row-title">{option.title}</span>
            {description}
            {asking === option.choiceId && <span className="block text-sm font-semibold text-son">{vi.money.spendConfirm}</span>}
            {working === option.choiceId && <span className="block text-sm font-semibold" aria-live="polite">{vi.money.spendWorking}</span>}
            <Marks option={option} />
          </span>
          {(price.text || price.free) && (
            <span className="spend-price" title={price.exact || undefined}>
              <span className="block font-semibold tabular-nums">{price.free ? vi.money.free : price.text}</span>
              {price.real && <span className="block text-xs text-fg-2">{price.real}</span>}
            </span>
          )}
        </button>
      </li>
    );
  }
  return (
    <li className="spend-row spend-group" data-dark={group.options.some(({ option }) => isDark(option))} data-dim={!affordable}>
      <div className="min-w-0 space-y-1">
        <span className="block font-semibold spend-row-title">{group.title}</span>
        {description}
        <div className="flex flex-wrap gap-2 pt-1">
          {group.options.map(({ option, variant }) => {
            if (isNote(option)) {
              return <span key={option.choiceId} className="basis-full text-xs text-fg-2">{noteText(option)}</span>;
            }
            const price = priceOf(option, unit);
            const label = variant || option.title;
            const priceText = price.free ? vi.money.free : price.text;
            const effects = describe(option);
            // A variant's own line: the odds of an Office bid ("Cơ hội: …") that the one group text cannot carry.
            const own = "hint" in option ? option.hint : "";
            return (
              <span key={option.choiceId} className="flex flex-col items-start gap-1">
                <button
                  type="button"
                  disabled={busy || !option.affordable}
                  data-locked={!option.affordable}
                  aria-label={`${group.title}: ${label}${priceText ? ` ${priceText}` : ""}`}
                  title={[price.exact, effects].filter(Boolean).join(" · ") || undefined}
                  onClick={() => onSpend(option)}
                  className="spend-pill"
                >
                  {working === option.choiceId ? vi.money.spendWorking : asking === option.choiceId ? vi.money.spendConfirm : <><span>{label}</span>{priceText && <span className="spend-pill-price">{priceText}</span>}</>}
                </button>
                {own && <span className="text-xs text-fg-2">{own}</span>}
                {effects && <span className="text-xs text-fg-2">{effects}</span>}
                <Marks option={option} />
              </span>
            );
          })}
        </div>
      </div>
    </li>
  );
}

/** A row that only says what an Office still asks (engine officeRequirements): shown as a line, never pressed. */
function isNote(option: Option): boolean {
  return "kind" in option && option.kind === "office" && option.id.startsWith("require.");
}

function noteText(option: Option): string {
  return "hint" in option ? option.hint : "";
}

/** How often an automatic spend fires. */
function everyLabel(years: number): string {
  return years === 1 ? vi.money.everyYear : years === 2 ? vi.money.everyTwoYears : vi.money.everyYears(years);
}

/** The "Lối sống" settings: one single-choice pill row per group, an explanation under each, then the automatic spends. */
function Lifestyle({ groups, autos, busy, onSpend }: {
  groups: readonly LifestyleGroup[];
  autos: readonly AutoSpend[];
  busy: boolean;
  onSpend: (choiceId: string) => void;
}) {
  return (
    <div className="space-y-4">
      {groups.map((group) => (
        <section key={group.id} aria-label={group.title} className="space-y-2">
          <h4 className="text-sm font-semibold">{group.title}</h4>
          <div className="flex flex-wrap gap-2" role="group" aria-label={group.title}>
            {group.options.map((option) => (
              <button
                key={option.id}
                type="button"
                disabled={busy}
                aria-pressed={option.selected}
                title={option.text}
                onClick={() => !option.selected && onSpend(option.choiceId)}
                className="spend-pill"
              >
                {option.title}
              </button>
            ))}
          </div>
          {/* One line for the choice held (the group's long explanation stays out: the pills carry their own tooltips). */}
          <p className="text-xs text-fg-2">{group.options.find((option) => option.selected)?.text}</p>
          {group.options.some((option) => option.selected && option.effects.length > 0) && (
            <p className="text-xs text-fg-2">
              {vi.money.lifestyleEffects(effectHint(group.options.find((option) => option.selected)?.effects ?? []),
                group.options.find((option) => option.selected)?.every ?? 1)}
            </p>
          )}
        </section>
      ))}
      {autos.length > 0 && (
        <section aria-label={vi.money.auto} className="space-y-2">
          <h4 className="text-sm font-semibold">{vi.money.auto}</h4>
          <div className="flex flex-wrap gap-2" role="group" aria-label={vi.money.auto}>
            {autos.map((auto) => (
              <button
                key={auto.id}
                type="button"
                disabled={busy}
                aria-pressed={auto.on}
                onClick={() => onSpend(auto.choiceId)}
                className="spend-pill"
              >
                {auto.title}{auto.variant ? ` – ${auto.variant}` : ""} · {everyLabel(auto.every)}
              </button>
            ))}
          </div>
          <p className="text-xs text-fg-2">{vi.money.autoText}</p>
        </section>
      )}
    </div>
  );
}

/** The current lifestyle settings as [setting, choice] pairs ("Giữ tiền ở", "Tiền gửi ngân hàng"). */
function settingsOf(groups: readonly LifestyleGroup[]): [string, string][] {
  return groups.flatMap((group) => {
    const held = group.options.find((option) => option.selected);
    return held ? [[group.title, held.title] as [string, string]] : [];
  });
}

export function SpendDialog({
  children, unit, saved, debt = 0, income, options, lifestyle = [], autos = [], outcome, busy, error, onSpend, onClose,
}: {
  /** The embedded financing card; when given it replaces the list. */
  children?: ReactNode;
  unit: string;
  /** The money in hand, in the place's currency. */
  saved: number;
  /** What the Life owes, in the same currency (0: nothing): shown beside the cash, which reads 0 under a debt. */
  debt?: number;
  /** This year's income in the same currency; unknown in the Afterlife. */
  income?: number;
  options: readonly Option[];
  /** The Lối sống settings and the automatic spends (a Life only). */
  lifestyle?: readonly LifestyleGroup[];
  autos?: readonly AutoSpend[];
  outcome: readonly Entry[];
  busy: boolean;
  error?: boolean;
  onSpend: (choiceId: string) => void;
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const [asking, setAsking] = useState("");
  const [editing, setEditing] = useState(false);
  const [placement, setPlacement] = useState<ReadonlyMap<string, { more: boolean; rank: number }>>(new Map());
  // The row just pressed says it is being handled while the purchase is on its way (a few hundred ms on a real network).
  const [sent, setSent] = useState("");
  const working = busy ? sent : "";
  const tap = (option: Option) => {
    if (needsSecondTap(option) && asking !== option.choiceId) {
      setAsking(option.choiceId);
      return;
    }
    setAsking("");
    setSent(option.choiceId);
    onSpend(option.choiceId);
  };
  // An unanswered question lapses, so a press much later is a first press again.
  useEffect(() => {
    if (!asking) return;
    const timer = setTimeout(() => setAsking(""), 6_000);
    return () => clearTimeout(timer);
  }, [asking]);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.showModal) {
      dialog.dataset.inline = "true"; // no top layer: decision.css pins it to the viewport
      dialog.open = true;
      return;
    }
    dialog.showModal();
    // The sheet takes the focus itself: no ring lights up on its close button when it opens by pointer.
    dialog.focus();
    return () => dialog.close();
  }, []);

  // Affordable spends and plans lead, the strongest effects first; holdings, unaffordable rows and the
  // overflow past FEATURED go under "Xem thêm".
  const purchases = groupOptions(options.filter((option) => !WAYS_OF_LIVING.has(option.kind)));
  const ways = groupOptions(options.filter((option) => WAYS_OF_LIVING.has(option.kind)));
  // The Quan lộ rows lead even before they are affordable: they are the road of an official's or a general's Life
  // and showed only under "Xem thêm (29)" (2026-11-30 playtest); their price line says what is missing.
  const leading = purchases.filter((group) => isOffice(group) || (groupAffordable(group) && !HOLDING_KINDS.has(group.options[0]?.option.kind ?? "")));
  const first = (group: Group) => groupFree(group) || isOffice(group);
  const featuredNow = [
    ...leading.filter(first),
    ...leading.filter((group) => !first(group)).sort((a, b) => groupScore(b) - groupScore(a)).slice(0, FEATURED),
  ];
  // The order is fixed while the dialog is open: a purchase changes what the player can afford, and a list that
  // reshuffles under the pointer made players press the wrong row. A row keeps its place and its section (it only
  // dims when it becomes unaffordable); a row that appears later goes to the end of its section.
  const placed = new Map(placement);
  for (const group of [...featuredNow, ...purchases]) {
    if (!placed.has(group.key)) placed.set(group.key, { more: !featuredNow.includes(group), rank: placed.size });
  }
  if (placed.size !== placement.size) setPlacement(placed); // remembered for the next render
  const byPlace = (a: Group, b: Group) => placed.get(a.key)!.rank - placed.get(b.key)!.rank;
  const featured = purchases.filter((group) => !placed.get(group.key)!.more).sort(byPlace);
  const more = purchases.filter((group) => placed.get(group.key)!.more).sort(byPlace);
  const rows = (groups: Group[]) => (
    <ul className="space-y-2">
      {groups.map((group) => <Row key={group.key} group={group} unit={unit} busy={busy} asking={asking} working={working} onSpend={tap} />)}
    </ul>
  );
  const custom = children !== undefined && children !== null;
  const hasLifestyle = lifestyle.length > 0 || autos.length > 0;

  return (
    <dialog
      ref={ref}
      tabIndex={-1}
      aria-label={vi.money.spend}
      aria-modal="true"
      className="spend-dialog modal-card panel m-auto wrap-anywhere"
      data-busy={busy}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="spend-header">
        <p className="decision-kicker font-semibold text-accent">{vi.money.spendKicker}</p>
        <button type="button" onClick={onClose} className="btn btn-ghost dialog-close" aria-label={vi.money.close} title={vi.money.close}><Icon name="close" /></button>
      </header>
      <div className="spend-body">
        <h2 className="decision-title spend-title" title={nominalMoney(saved, unit)}>
          {vi.money.savedTitle(compactMoney(saved, unit))}
          {debt > 0 && <span className="text-son"> · {vi.money.savedDebt(compactMoney(debt, unit))}</span>}
        </h2>
        {/* One line under the title: what came in this year (or where Afterlife money comes from). */}
        <p className="mt-1 text-sm text-fg-2">
          {income === undefined ? vi.money.spendIntroAfterlife : vi.money.spendIncome(compactMoney(income, unit))}
        </p>
        {error && <div className="mt-3"><Notice>{vi.money.spendError}</Notice></div>}
        {outcome.length > 0 && (
          <div role="status" className="mt-3 space-y-1 rounded-xl bg-la/15 p-3 text-sm">
            {outcome.map((entry, i) => <p key={i}>{entry.text}</p>)}
          </div>
        )}
        {custom ? children : (
          <>
            {options.length === 0 && !hasLifestyle && <p className="mt-4 text-sm text-fg-2">{income === undefined ? vi.money.noOptionsAfterlife : vi.money.noOptions}</p>}
            {featured.length > 0 && (
              <>
                <h3 className="mt-4 mb-2 text-xs font-semibold text-fg-2">{vi.money.worthIt}</h3>
                {rows(featured)}
              </>
            )}
            {more.length > 0 && (
              <details className="spend-more mt-3">
                <summary>{vi.money.seeMore(more.length)}</summary>
                <div className="mt-2">{rows(more)}</div>
              </details>
            )}
            {(ways.length > 0 || hasLifestyle) && (
              // Lối sống: the current settings as a short ledger; "Điều chỉnh" opens the choices in place.
              <section aria-label={vi.money.waysOfLiving} className="spend-lifestyle">
                <header className="spend-lifestyle-head">
                  <h3 className="spend-section-title">{vi.money.waysOfLiving}</h3>
                  {hasLifestyle && (
                    <button type="button" className="btn btn-ghost spend-lifestyle-edit" aria-expanded={editing}
                      onClick={() => setEditing((on) => !on)}>
                      {editing ? vi.money.lifestyleDone : vi.money.lifestyleEdit}
                    </button>
                  )}
                </header>
                {hasLifestyle && !editing && (
                  <dl className="spend-settings">
                    {settingsOf(lifestyle).map(([name, value]) => (
                      <div key={name}><dt>{name}</dt><dd>{value}</dd></div>
                    ))}
                  </dl>
                )}
                {(editing || !hasLifestyle) && (
                  <div className="mt-2 space-y-4">
                    {editing && <Lifestyle groups={lifestyle} autos={autos} busy={busy} onSpend={onSpend} />}
                    {ways.length > 0 && rows(ways)}
                  </div>
                )}
              </section>
            )}
          </>
        )}
      </div>
    </dialog>
  );
}
