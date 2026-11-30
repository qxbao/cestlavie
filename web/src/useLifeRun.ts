import { deviceHasSeen, markDeviceSeen } from "./devicePreferences";
import { vi } from "./i18n";
import { play } from "./play/strings";
import { useMutation } from "@tanstack/react-query";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { isStale, type Api } from "./api";
import { gentleField } from "./safety";
import type { ChoiceTaken, Decision, Entry, Figure, InvestmentView, KeptMoment, LifeFact, LifeView, Residence, WorkView, Year } from "./gen/cestlavie/v1/life_pb";
import { prefersReducedMotion } from "./readingPreferences";

export const SPEEDS = [1, 2, 4, 8, 16] as const;
export type Speed = (typeof SPEEDS)[number];

/** About 15 seconds per year at 1× (design: Life, pacing). */
export const MS_PER_YEAR = 15_000;
const GUIDED_YEARS = 10; // the slowed years of the first Life
const GUIDED_SLOWER = 1.5; // how much longer each of them lasts
const GUIDED_DONE = "cestlavie.guidedDone";

/** One line of the year stream: either a server year or the outcome after a choice. */
export type FeedItem =
  | { kind: "year"; year: Year; lifeNo: number }
  | {
    kind: "outcome"; entries: Entry[];
    /** The card answered and the option taken, with the age (or Realm year) it was answered at. */
    decision?: string; choice?: string; age?: number; afterlife?: boolean;
  };

/** The ledger line for a change of Pursuit: "▸ Đổi hướng đi · Quyết định: <main>, kèm <secondary>". */
function pursuitLine(life: LifeView | null | undefined, main: string, second: string, age?: number, afterlife = false): FeedItem {
  const name = (id: string) => life?.pursuits.find((p) => p.id === id)?.name ?? id;
  const choice = second ? vi.pursuit.alongside(name(main), name(second)) : name(main);
  return { kind: "outcome", entries: [], decision: vi.pursuit.changed, choice, age, afterlife };
}

/** Adds years to the ledger, once each: a year a late server response delivers again is not written a second time
 *  (seen on a slow CI runner after a purchase, where 1901's line appeared twice). */
function withYears(feed: FeedItem[], items: Extract<FeedItem, { kind: "year" }>[]): FeedItem[] {
  const key = (i: Extract<FeedItem, { kind: "year" }>) => `${i.lifeNo}|${i.year.realmId ?? ""}|${i.year.year}`;
  const seen = new Set(feed.flatMap((i) => (i.kind === "year" ? [key(i)] : [])));
  const fresh = items.filter((i) => !seen.has(key(i)) && seen.add(key(i)));
  return fresh.length ? [...feed, ...fresh] : feed;
}

/** The entries of a year that the ledger draws: blank lines are skipped, a conversion counts. */
const countEntries = (year: Year) => year.entries.filter((entry) => entry.text.trim() || entry.conversion).length;

/**
 * The year clock in base time (ms at 1×). `elapsed` is what the year has already played; while running,
 * `resumedAt` is the wall time it last (re)started, so the live position is
 * `elapsed + (now − resumedAt) × speed`. Pausing, a speed change or any menu only commits `elapsed`
 * and reschedules, so the position never moves back; it returns to 0 only when the next year begins.
 */
type ClockState = { elapsed: number; resumedAt: number | null; speed: number };
export type YearClock = {
  /** Position in the current year, 0..1 (stays at 1 between a year's end and the next year's start). */
  progress: () => number;
};

/** The roster as of a year; later years add the time that has passed to the ages. */
export type Roster = { year: number; figures: Figure[] };
type ShownYear = Year & { pictureTerritory?: string };

/** The year a tab last began playing for a Soul, kept per Soul in this browser (a convenience: without it a reopened
 *  Soul only replays from its last answer). */
type ShownMark = { lifeNo: number; decisionNo: number; afterlife: boolean; year: number };
const shownKey = (lifeId: string) => `cestlavie.shown.${lifeId}`;
function rememberShown(lifeId: string, mark: ShownMark) {
  try {
    localStorage.setItem(shownKey(lifeId), JSON.stringify(mark));
  } catch {
    // Blocked storage only loses the convenience.
  }
}
function recallShown(lifeId: string): ShownMark | undefined {
  try {
    const mark = JSON.parse(localStorage.getItem(shownKey(lifeId)) ?? "null") as ShownMark | null;
    return mark && typeof mark.year === "number" && typeof mark.lifeNo === "number" && typeof mark.decisionNo === "number" ? mark : undefined;
  } catch {
    return undefined;
  }
}

/** Where the Soul is in its cycle (LifeView.stage); an older server leaves it empty, which is a Life. */
export type Stage = "life" | "judgment" | "afterlife" | "gate" | "potion" | "imprint" | "end" | "kalpa" | "dissolved" | "abiding";
export const stageOf = (life: LifeView | null | undefined): Stage => (life?.stage || "life") as Stage;

/** A ledger line the player stars (Kỷ niệm); the server keeps at most this many per Life. */
export type MomentTarget = { lifeNo: number; year: number; age: number; afterlife: boolean; text: string };
export const MAX_KEPT_MOMENTS = 12;
export const momentKey = (m: Pick<MomentTarget, "lifeNo" | "year" | "afterlife" | "text">) => `${m.lifeNo}|${m.year}|${m.afterlife ? 1 : 0}|${m.text.trim()}`;

/** A short notice over the play screen: the run stopped on (sticky) or paused at (a toast) a big event of the Life;
 *  or, with `text`, a message that stays until the player closes it. */
export type RunNotice = { kind: string; sticky: boolean; text?: string };
/** Clears a passing notice but keeps one that waits to be closed. */
const passing = (notice: RunNotice | null) => (notice?.text ? notice : null);

/** How long a run at 4× or faster rests on a big event, in real milliseconds. */
const MAJOR_PAUSE_MS = 1_400;
const reducedMotion = () => typeof window !== "undefined" && prefersReducedMotion();

/** A uniform random index, drawn once per card (kept out of the hook body so renders stay pure). */
const randomIndex = (n: number) => Math.floor(Math.random() * n);

/** The stages whose decision is a scene answered with Choose, outside the year stream. */
const SCENES: Stage[] = ["judgment", "gate", "potion", "imprint", "end", "kalpa"];

function withEarlierHistoryNotes(residence: Residence, earlier: Residence | undefined): Residence {
  if (!earlier?.historyNotes?.length) return residence;
  const notes = new Map(earlier.historyNotes.map((note) => [note.id, note]));
  for (const note of residence.historyNotes ?? []) notes.set(note.id, note);
  return { ...residence, historyNotes: [...notes.values()] };
}

/**
 * The clock lives on the client (ADR 0001: the server keeps no clock). The server returns the
 * whole stretch of years up to the next decision; this hook plays them one by one at the chosen
 * speed and stops at a decision card or at the end of a Life. The Afterlife runs on the same clock:
 * its years carry the Realm's stats, and a long stretch without a card is fetched piece by piece.
 * Between stages (Judgment, Rebirth Gate, Imprint drop) the clock stops on a scene. Changing the
 * Pursuit only holds it for the round trip: the server re-simulates the years after the displayed
 * one and the queue is swapped.
 */
/** The shortest gap between two automatic reopenings of a Soul another tab moved on. */
const reloadGapMs = 10_000;

export function useLifeRun(api: Api, msPerYear = MS_PER_YEAR, handoffStartedLife?: (id: string) => boolean, online = true) {
  const [life, setLife] = useState<LifeView | null>(null);
  const [snapshot, setSnapshot] = useState<LifeView | null>(null);
  const [queue, setQueue] = useState<Year[]>([]);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [shown, setShown] = useState<ShownYear | null>(null); // the year the player is looking at
  // The guided first Life (docs/ui-design.md "Guided first Life"): the first ten years of the first Life on this device
  // run slower, so a new player can read along; once a first Life passes ten, no later Life is slowed.
  const guided = life?.livesLived === 1 && (shown?.age ?? 0) < GUIDED_YEARS && !deviceHasSeen(GUIDED_DONE);
  useEffect(() => {
    if (life && (life.livesLived > 1 || (shown?.age ?? 0) >= GUIDED_YEARS)) markDeviceSeen(GUIDED_DONE);
  }, [life, shown?.age]);
  const yearMs = guided ? msPerYear * GUIDED_SLOWER : msPerYear;
  const [roster, setRoster] = useState<Roster | null>(null);
  const [facts, setFacts] = useState<LifeFact[]>([]);
  const [living, setLiving] = useState<Figure[]>([]); // the descendants and old enemies the Afterlife watches
  const [decision, setDecision] = useState<Decision | null>(null);
  const [dead, setDead] = useState(false);
  const [paused, setPaused] = useState(false);
  const [skipping, setSkipping] = useState(false);
  const [auto, setAuto] = useState(false);
  const [kept, setKept] = useState<KeptMoment[]>([]);
  const [notice, setNotice] = useState<RunNotice | null>(null);
  const [spendingOpen, setSpendingOpen] = useState(false);
  // The Cơ nghiệp manager holds the clock like the Spend dialog.
  const [businessOpen, setBusinessOpen] = useState(false);
  const dialogOpen = spendingOpen || businessOpen;
  // The menu holds the year clock and auto mode while it is open, so no card opens over it mid-click.
  const [menuOpen, setMenuOpen] = useState(false);
  // The Pursuit picker ("Đổi hướng đi") holds them the same way: the player reads and weighs paths at their own pace.
  const [pursuitOpen, setPursuitOpen] = useState(false);
  // A Focus the player picked while a request was in flight: sent as soon as nothing else is (an Advance still in
  // flight would bring years simulated with the old Focus), and shown as chosen meanwhile.
  const [wantedFocus, setWantedFocus] = useState<{ lifeId: string; target: string } | null>(null);
  const sentFocus = useRef<{ lifeId: string; target: string } | null>(null);
  const [speed, setSpeed] = useState<Speed>(1);
  // The shown year is in progress: begun, its lines being revealed one by one, not yet at its end.
  const [yearOpen, setYearOpenState] = useState(false);
  const [revealed, setRevealed] = useState(0); // entries of the open year already in the ledger
  const openRef = useRef(false);
  const setYearOpen = (open: boolean) => {
    openRef.current = open;
    setYearOpenState(open);
  };
  const clockState = useRef<ClockState>({ elapsed: 0, resumedAt: null, speed: 1 });
  const yearClock = useMemo<YearClock>(() => ({
    progress: () => {
      const c = clockState.current;
      const elapsed = c.resumedAt === null ? c.elapsed : c.elapsed + (Date.now() - c.resumedAt) * c.speed;
      return Math.min(1, Math.max(0, elapsed / yearMs));
    },
  }), [yearMs]);
  const shownYear = useRef(0);
  // The year this tab last showed of a reopened Soul: the server replays only to the last answer, so the years the
  // player already watched after it are put in the ledger at once instead of being played again from that answer.
  const resumeTo = useRef<ShownMark | undefined>(undefined);
  const bufferedYears = useRef<Year[]>([]);
  const reopenedLife = useRef<LifeView | undefined>(undefined);
  // The Soul on screen. An answer that comes back after the player has left it (or opened another) is dropped, so a
  // late Advance cannot overwrite the Soul now shown.
  const openLifeId = useRef<string | undefined>(undefined);
  const gone = (id?: string) => id !== undefined && id !== openLifeId.current;
  // A choice on its way to the server: a second one (a key press racing auto mode) is not sent before it answers.
  const choosing = useRef(false);
  // When the last stale answer reopened the Soul: a second one within reloadGapMs shows the error instead of looping.
  const reloadedAt = useRef(0);

  const updateFeedResidence = (year: number, residence?: Residence) => {
    if (!residence) return;
    setFeed((items) => {
      for (let i = items.length - 1; i >= 0; i--) {
        const item = items[i];
        if (item?.kind !== "year" || item.year.realmId) continue;
        if (item.year.year !== year || item.year.residence?.territory === residence.territory) break;
        const updated = items.slice();
        // Moving can replace the first year that carried the old Territory's notes.
        updated[i] = { ...item, year: { ...item.year, residence: withEarlierHistoryNotes(residence, item.year.residence) } };
        return updated;
      }
      return items;
    });
  };

  // Advance may return the displayed year again when a dated action leaves a decision there.
  const replaceYears = (years: Year[]) => {
    const current = shownYear.current;
    const refreshed = current > 0 ? years.find((year) => year.year === current) : undefined;
    if (refreshed) {
      setShown(refreshed);
      // A year still being played shows its card at its end (the clock does that), not before.
      if (!openRef.current) setDecision(refreshed.decision ?? null);
      updateFeedResidence(current, refreshed.residence);
    }
    const remaining = current > 0 ? years.filter((year) => year.year > current) : years;
    const mark = resumeTo.current;
    resumeTo.current = undefined;
    // Only the years before the one the player was watching, and never past a card or a death.
    const watched = mark ? remaining.findIndex((year) => year.year >= mark.year || !!year.realmId !== mark.afterlife ||
      !!year.decision || year.died) : 0;
    const seen = mark ? remaining.slice(0, watched < 0 ? remaining.length : watched) : [];
    if (mark && seen.length) revealAtOnce(seen, mark.lifeNo);
    setQueue(remaining.slice(seen.length));
  };

  /** Years put in the ledger without playing them (a reopened Soul's years the player has already watched). */
  const revealAtOnce = (years: Year[], lifeNo: number) => {
    const last = years.at(-1);
    if (!last) return;
    setFeed((f) => withYears(f, years.map((year) => ({ kind: "year" as const, year, lifeNo }))));
    for (const year of years) {
      if (year.figures?.length) setRoster({ year: year.year, figures: year.figures });
      if (year.factsChanged) setFacts(year.facts ?? []);
      if (year.living?.length) setLiving(year.living);
    }
    shownYear.current = last.year;
    clockState.current.elapsed = yearMs;
    setShown(last);
  };

  const advance = useMutation({
    mutationFn: (cursor: Pick<LifeView, "lifeId" | "decisionNo">) => api.advance(cursor),
    onError: (error, cursor) => {
      if (!gone(cursor.lifeId)) reopenIfStale(error, () => advance.reset());
    },
    onSuccess: (res, cursor) => {
      if (gone(cursor.lifeId)) return;
      setLife(res.life ?? null);
      const reopened = reopenedLife.current;
      const first = res.years[0];
      if (reopened && first) {
        reopenedLife.current = undefined;
        const residence = first.residence;
        const context = reopened.residence;
        const displayYear = reopened.investments?.pending ? reopened.money?.year : reopened.year;
        if (residence && context?.historyNotes.length && first.year === displayYear &&
          residence.territory === context.territory) {
          replaceYears([{ ...first, residence: withEarlierHistoryNotes(residence, context) }, ...res.years.slice(1)]);
          return;
        }
      }
      replaceYears(res.years);
    },
  });
  /** Begins playing a Soul that the server has just made or that the player picks from the list. */
  const open = (res: { life?: LifeView; years?: Year[]; choices?: ChoiceTaken[] }) => {
    // A resumed Soul brings the years already played and the answers given in them, so the ledger
    // (Sổ đời) is whole after a reload: each answer follows the years that came before it.
    const lifeNo = res.life?.livesLived ?? 0;
    const years = res.years ?? [];
    const rebuilt: FeedItem[] = [];
    let next = 0;
    const flush = (upTo: number) => {
      for (; next < upTo && next < years.length; next++) rebuilt.push({ kind: "year", year: years[next]!, lifeNo });
    };
    for (const c of res.choices ?? []) {
      flush(c.afterYears);
      if (c.kind === "pursuit") {
        const [main = "", second = ""] = c.choiceLabel.split("|");
        rebuilt.push(pursuitLine(res.life, main, second, c.age, c.afterlife));
        continue;
      }
      rebuilt.push({
        kind: "outcome", entries: c.outcome, decision: c.decisionTitle || undefined, choice: c.choiceLabel || undefined,
        age: c.age, afterlife: c.afterlife,
      });
    }
    flush(years.length);
    openLifeId.current = res.life?.lifeId;
    setFeed(rebuilt);
    setQueue([]);
    setYearOpen(false);
    clockState.current = { elapsed: 0, resumedAt: null, speed: 1 };
      setDecision(null);
      setDead(false);
      setPaused(false);
      setSkipping(false);
      bufferedYears.current = [];
      reopenedLife.current = res.life?.residence?.historyNotes?.length ? res.life : undefined;
      const mark = res.life ? recallShown(res.life.lifeId) : undefined;
      resumeTo.current = mark && mark.lifeNo === lifeNo && mark.decisionNo === res.life?.decisionNo ? mark : undefined;
      setAuto(false);
    setKept(res.life?.keptMoments ?? []);
    // A Soul moved to new content whose world changed says so once (ADR 0018).
    const changedYear = res.life?.worldChangedYear ?? 0;
    setNotice(changedYear ? { kind: "world", sticky: true, text: play.notice.worldChanged(changedYear) } : null);
    setSpendingOpen(false);
    setBusinessOpen(false);
      setShown(null);
      shownYear.current = 0;
      setRoster(res.life ? { year: res.life.year, figures: res.life.figures } : null);
      setFacts(res.life?.facts ?? []);
      setLiving(res.life?.living ?? []);
      setLife(res.life ?? null);
    setSnapshot(res.life ?? null);
      if (res.life) advance.mutate({ lifeId: res.life.lifeId, decisionNo: res.life.decisionNo });
  };
  const start = useMutation({
    mutationFn: (name: string) => api.startLife({ name, ...(gentleField().gentle ? { gentle: true } : {}) }),
    onSuccess: (res) => {
      // A Soul now open makes an earlier failed resume moot: its error must not linger on the play screen.
      resume.reset();
      if (res.life && handoffStartedLife?.(res.life.lifeId)) return;
      open(res);
    },
  });
  const resume = useMutation({
    mutationFn: (lifeId: string) => api.getLife({ lifeId }),
    onSuccess: (res) => {
      start.reset();
      open(res);
    },
  });
  /** Another tab moved the Soul on: read it again from the server instead of asking for a reload. True when it did. */
  const reopenIfStale = (error: Error, reset: () => void): boolean => {
    const id = openLifeId.current;
    if (!id || !isStale(error) || Date.now() - reloadedAt.current < reloadGapMs) return false;
    reloadedAt.current = Date.now();
    reset();
    setAuto(false);
    resume.mutate(id);
    return true;
  };
  const choose = useMutation({
    mutationFn: ({ choiceId }: { choiceId: string; spend?: boolean }) =>
      api.choose({ lifeId: life!.lifeId, decisionNo: life!.decisionNo, choiceId, ...gentleField() }),
    onSettled: () => { choosing.current = false; },
    onSuccess: (res, { choiceId, spend }) => {
      if (gone(res.life?.lifeId)) return;
      const next = res.life ?? null;
      const displayedStage = scene ? stage : shown ? (shown.realmId ? "afterlife" : "life") : stageOf(snapshot);
      const sameStage = next && stageOf(next) === displayedStage && life?.birthYear === next.birthYear;
      const card = scene ?? decision;
      const taken = card?.choices.find((c) => c.id === choiceId);
      // A card that changes the Pursuit adds the same ledger line as a change the player made.
      const pursuitLines = res.outcome.flatMap((e) => {
        if (!e.pursuit) return [];
        const [main = "", second = ""] = e.pursuit.split("|");
        return [pursuitLine(res.life, main, second, shown?.age, !!shown?.realmId)];
      });
      setFeed((f) => res.outcome.length || card ? [...f, {
        kind: "outcome", entries: res.outcome,
        decision: card?.title, choice: taken?.label, age: shown?.age, afterlife: !!shown?.realmId,
      }, ...pursuitLines] : f);
      setSnapshot(next);
      setLife(next);
      if (next) setFacts(next.facts ?? []);
      setQueue([]);
      setSkipping(false);
      setDead(false);
      const investmentCard = next?.investments?.pending ?? null;
      if (investmentCard) setAuto(false);
      setDecision(sameStage ? investmentCard : null);
      if (!sameStage) {
        setYearOpen(false);
        clockState.current = { elapsed: 0, resumedAt: null, speed: 1 };
        shownYear.current = 0;
        setShown(null);
        setRoster(next ? { year: next.year, figures: next.figures } : null);
        setLiving(next?.living ?? []);
        setSpendingOpen(false);
        setBusinessOpen(false);
      } else if (shown && (spend || next.money?.year === shown.year)) {
        updateFeedResidence(shown.year, next.residence);
        setShown({
          ...shown,
          // Choose may move the Life before Advance supplies a Picture for the destination.
          pictureTerritory: shown.pictureTerritory ?? shown.residence?.territory ?? next.territory,
          stats: spend && next.money?.year === shown.year ? next.stats ?? shown.stats : shown.stats,
          residence: next.residence ?? shown.residence,
          money: next.money,
          work: next.work,
          investments: next.investments,
          afterlifeMoney: next.afterlifeMoney?.balance ?? shown.afterlifeMoney,
          afterlifeSpending: next.afterlifeSpending ?? [],
        });
      }
      if (next && stageOf(next) !== "dissolved" && !(sameStage && (next.pending || investmentCard))) {
        advance.mutate({ lifeId: next.lifeId, decisionNo: next.decisionNo });
      }
    },
    onError: (error) => {
      if (!reopenIfStale(error, () => choose.reset())) setAuto(false);
    },
  });
  const starMoment = useMutation({
    mutationFn: (moment: MomentTarget) => api.starMoment({ lifeId: life!.lifeId, moment }),
    onSuccess: (res) => setKept(res.keptMoments),
  });
  const setPursuit = useMutation({
    mutationFn: (p: { main: string; secondary: string }) =>
      api.setPursuit({
        lifeId: life!.lifeId,
        decisionNo: life!.decisionNo,
        atYear: shownYear.current || (snapshot?.realm ? snapshot.year : snapshot?.money?.year ?? life!.birthYear),
        ...p,
      }),
    onError: (error) => { reopenIfStale(error, () => setPursuit.reset()); },
    onSuccess: (res, p) => {
      if (gone(res.life?.lifeId)) return;
      // A change of Pursuit is the player's decision: it goes into the ledger like an answered card.
      setFeed((f) => [...f, pursuitLine(res.life ?? life, p.main, p.secondary, shown?.age, !!shown?.realmId)]);
      setLife(res.life ?? null);
      // The server re-simulated everything after the displayed year; years shown meanwhile stay.
      setQueue(res.years.filter((y) => y.year > shownYear.current));
    },
  });
  const actOnWork = useMutation({
    mutationFn: ({ action, target }: { action: "focus" | "search" | "accept"; target?: string }) =>
      api.actOnWork({
        lifeId: life!.lifeId,
        decisionNo: life!.decisionNo,
        atYear: shownYear.current || snapshot?.money?.year || life!.birthYear,
        action,
        target,
      }),
    // Once the server has answered a Focus, the chips show its view again (the pick, or the old Focus on an error).
    onSettled: (_res, _err, { action, target }) => {
      if (action === "focus") setWantedFocus((w) => (w?.target === target ? null : w));
    },
    onError: (error) => { reopenIfStale(error, () => actOnWork.reset()); },
    onSuccess: (res, { action, target }) => {
      if (gone(res.life?.lifeId)) return;
      if (res.outcome.length) setFeed((f) => [...f, { kind: "outcome", entries: res.outcome }]);
      setLife(res.life ?? null);
      if (action === "accept") {
        // Taking a job from the board answers the year's job board card on the server, so the year still playing
        // must not open that card at its end (choosing it again would hit a decision the server has closed).
        const answered = (year: Year): Year => ({
          ...year,
          decision: year.decision?.eventId === "job_offer" ? undefined : year.decision,
          work: year.work && { ...year.work, offers: [] },
        });
        setShown((year) => (year ? answered(year) : year));
        setDecision((d) => (d?.eventId === "job_offer" ? null : d));
        setSnapshot((view) => view?.work ? { ...view, work: { ...view.work, offers: [] } } : view);
      }
      if (action === "search") {
        // The search runs once a year: the button and the spend row "Tìm việc khác" both show it as taken.
        const searched = <T extends { work?: WorkView; investments?: InvestmentView }>(view: T): T => ({
          ...view,
          work: view.work && { ...view.work, searched: true },
          investments: view.investments && {
            ...view.investments,
            options: view.investments.options.map((o) => (o.jobSearch ? { ...o, taken: true, affordable: false } : o)),
          },
        });
        setShown((year) => (year ? searched(year) : year));
        setSnapshot((view) => (view ? searched(view) : view));
      }
      replaceYears(res.years);
      if (action === "focus" && target) {
        setShown((year) => year?.work ? { ...year, work: { ...year.work, focus: target } } : year);
        setSnapshot((view) => view?.work ? { ...view, work: { ...view.work, focus: target } } : view);
      }
    },
  });

  const stage = stageOf(life);
  // The death screen of a Life stands between its last year and the Judgment scene.
  const deathScreen = dead && stage === "judgment";
  // Hold the clock while a Pursuit change is in flight: otherwise years from the old simulation
  // could be shown after at_year and then silently replaced.
  const controlBusy = choose.isPending || setPursuit.isPending || actOnWork.isPending || advance.isPending;
  const lifeId = life?.lifeId;
  const sendFocus = actOnWork.mutate;
  const wanted = wantedFocus?.lifeId === lifeId ? wantedFocus : null;
  useEffect(() => {
    if (!wanted || controlBusy || sentFocus.current === wanted) return;
    sentFocus.current = wanted;
    sendFocus({ action: "focus", target: wanted.target });
  }, [wanted, controlBusy, sendFocus]);
  const lifeNo = life?.livesLived ?? 0;
  const decisionNo = life?.decisionNo;
  const failedAdvance = advance.isError ? advance.variables : undefined;
  const retryAdvance = failedAdvance?.lifeId === lifeId && failedAdvance?.decisionNo === decisionNo ? failedAdvance : undefined;
  // A failed Advance must not reveal a partial skip or discard years already fetched.
  const ticking = online && !(skipping && retryAdvance) && (skipping || !paused) && !dialogOpen && !menuOpen && !pursuitOpen && !decision
    && !deathScreen && !controlBusy && (queue.length > 0 || skipping || yearOpen);
  const hasPendingScene = life?.pending !== undefined;
  const askMore = advance.mutate;
  // The year machine. It chains its own timers (begin → reveal line 1 … n → end) on local copies of the
  // queue and the open year, so it does not wait for a render between two steps; React state is only
  // for display. Any dependency change (pause, speed, a menu, a swapped queue) clears the pending timer,
  // commits the elapsed base time and restarts from the state, so the year's position is never lost.
  useEffect(() => {
    if (!ticking) return;
    const clock = clockState.current;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let point = yearMs; // the base-time moment the pending reveal/end timer is set for
    let q = queue;
    let cur = shown;
    let open = yearOpen;
    let rev = revealed;

    /** A year has been played to its end: its card opens, or the death sequence starts. */
    const settle = (year: Year, skipped: boolean) => {
      if (year.decision) setDecision(year.decision);
      if (year.died && !(skipped && stage === "judgment" && hasPendingScene)) setDead(true);
      if (skipped && year.major && !year.decision && !year.died) setNotice({ kind: year.majorKind, sticky: true });
    };
    const canAskMore = stage === "afterlife" && !!lifeId && decisionNo !== undefined;

    /** The year at the head of the queue begins: the HUD shows it and its clock starts from 0. */
    const begin = () => {
      const year = q[0];
      if (!year) return;
      q = q.slice(1);
      cur = year;
      open = true;
      rev = 0;
      clock.elapsed = 0;
      clock.resumedAt = null;
      shownYear.current = year.year;
      if (lifeId && decisionNo !== undefined) rememberShown(lifeId, { lifeNo, decisionNo, afterlife: !!year.realmId, year: year.year });
      setQueue(q);
      setFeed((f) => withYears(f, [{ kind: "year", year, lifeNo }]));
      setNotice(passing);
      setShown(year);
      if (year.figures?.length) setRoster({ year: year.year, figures: year.figures });
      if (year.factsChanged) setFacts(year.facts ?? []);
      if (year.living?.length) setLiving(year.living);
      setRevealed(0);
      setYearOpen(true);
      next();
    };

    /** The open year ends; the next one follows unless a card, a death or a fetch stops the clock. */
    const endYear = () => {
      const year = cur;
      clock.elapsed = yearMs;
      open = false;
      setYearOpen(false);
      setRevealed(year ? countEntries(year) : 0);
      if (!year) return;
      settle(year, false);
      if (year.decision || year.died) return;
      // A fast run rests a moment on a big event, with a one-line toast.
      if (year.major && speed >= 4 && !reducedMotion() && q.length > 0) {
        setNotice({ kind: year.majorKind, sticky: false });
        timer = setTimeout(next, MAJOR_PAUSE_MS);
        return;
      }
      // An Afterlife stretch ends at the server's simulation cap: ask for more.
      if (q.length === 0) {
        if (canAskMore) askMore({ lifeId: lifeId!, decisionNo: decisionNo! });
        return;
      }
      next();
    };

    /** "Next decision": finish the open year at once, then reveal the queue up to the next card or death. */
    const skipStep = () => {
      if (open) {
        clock.elapsed = yearMs;
        open = false;
        setYearOpen(false);
        if (!cur) return;
        setRevealed(countEntries(cur));
        if (cur.decision || cur.died) {
          settle(cur, true);
          setSkipping(false);
        } else if (q.length === 0) {
          if (canAskMore) askMore({ lifeId: lifeId!, decisionNo: decisionNo! });
          else setSkipping(false);
        } else {
          next();
        }
        return;
      }
      const stopAt = q.findIndex((year) => year.decision || year.died || year.major);
      const years = stopAt < 0 ? q : q.slice(0, stopAt + 1);
      const tail = years.at(-1);
      // An Afterlife response may end at the server's simulation cap. Hold these years until the
      // next decision arrives, so a skip reveals the whole stretch as one feed update.
      if (tail && years.length === q.length && canAskMore && !tail.decision && !tail.died) {
        bufferedYears.current.push(...years);
        askMore({ lifeId: lifeId!, decisionNo: decisionNo! });
        setQueue([]);
        return;
      }
      const all = [...bufferedYears.current, ...years];
      bufferedYears.current = [];
      setSkipping(false);
      const last = all.at(-1);
      if (!last) return;
      let nextRoster: Roster | undefined;
      let nextLiving: Figure[] | undefined;
      let nextFacts: LifeFact[] | undefined;
      const shownItems: Extract<FeedItem, { kind: "year" }>[] = [];
      for (const year of all) {
        shownItems.push({ kind: "year", year, lifeNo });
        if (year.figures?.length) nextRoster = { year: year.year, figures: year.figures };
        if (year.factsChanged) nextFacts = year.facts ?? [];
        if (year.living?.length) nextLiving = year.living;
      }
      clock.elapsed = yearMs;
      shownYear.current = last.year;
      setQueue(q.slice(years.length));
      setFeed((f) => withYears(f, shownItems));
      setShown(last);
      if (nextRoster) setRoster(nextRoster);
      if (nextFacts) setFacts(nextFacts);
      if (nextLiving) setLiving(nextLiving);
      settle(last, true);
    };

    /** Schedules the next step. */
    function next() {
      if (skipping) {
        timer = setTimeout(skipStep, 0);
      } else if (!open) {
        if (q[0]) timer = setTimeout(begin, 0);
      } else {
        // The next reveal point (line i of n at (i+1)/(n+1) of the year) or the year's end.
        const n = cur ? countEntries(cur) : 0;
        point = rev < n ? ((rev + 1) / (n + 1)) * yearMs : yearMs;
        clock.speed = speed;
        clock.resumedAt = Date.now();
        timer = setTimeout(() => {
          clock.resumedAt = null;
          clock.elapsed = point;
          if (rev < n) {
            rev += 1;
            setRevealed(rev);
            next();
          } else {
            endYear();
          }
        }, Math.max(0, (point - clock.elapsed) / speed));
      }
    }

    next();
    return () => {
      clearTimeout(timer);
      // Interrupted (pause, speed change, a menu): keep what has played, never reset.
      if (clock.resumedAt !== null) {
        clock.elapsed = Math.min(point, clock.elapsed + (Date.now() - clock.resumedAt) * clock.speed);
        clock.resumedAt = null;
      }
    };
  }, [ticking, skipping, queue, shown, yearOpen, revealed, stage, lifeId, lifeNo, decisionNo, hasPendingScene, askMore, speed, yearMs]);

  // The scene of the stage the Soul is in, once the years before it have been played.
  // An Abiding Soul has left the Cycle: its last years are played, then the Soul rests.
  const abided = stage === "abiding" && queue.length === 0 && !skipping && !advance.isPending;

  const scene = life && SCENES.includes(stage) && queue.length === 0 && !skipping && !deathScreen && !advance.isPending
    ? life.pending ?? null : null;
  const autoDecision = scene ?? (life?.investments?.pending ? null : decision);
  // Picked once auto mode is on for this card (so the card can highlight it), uniformly at random as before.
  // Auto mode never takes an option that closes the Soul (Abiding): that is the player's own choice.
  const pickable = useMemo(() => autoDecision?.choices?.filter((c) => !c.endsSoul), [autoDecision?.choices]);
  const pickedId = useMemo(
    () => (auto && pickable?.length
      ? (autoDecision?.previous && pickable.some((c) => c.id === autoDecision.previous) ? autoDecision.previous : pickable[randomIndex(pickable.length)]?.id)
      : undefined),
    [pickable, auto, autoDecision?.previous],
  );
  const autoChoices = online && auto && !controlBusy && !dialogOpen && !menuOpen && !pursuitOpen && pickable?.length ? pickable : undefined;
  // Auto mode stops at the death screen (it never acknowledges it): the looking-back page is for the player to read.
  const mutateChoice = choose.mutate; // stable across renders, so auto mode's timer is not restarted by every render
  const submitChoice = useCallback((v: { choiceId: string; spend?: boolean }) => {
    if (choosing.current) return;
    choosing.current = true;
    mutateChoice(v);
  }, [mutateChoice]);
  useEffect(() => {
    if (!auto) return;
    const timer = autoChoices?.length ? setTimeout(() => {
      if (autoChoices?.length) {
        const option = autoChoices.find((c) => c.id === pickedId) ?? autoChoices[0];
        if (option) submitChoice({ choiceId: option.id });
      }
    }, 2_000) : undefined;
    const stop = () => {
      clearTimeout(timer);
      setAuto(false);
    };
    window.addEventListener("keydown", stop, true);
    window.addEventListener("pointerdown", stop, true);
    window.addEventListener("click", stop, true);
    return () => {
      window.removeEventListener("keydown", stop, true);
      window.removeEventListener("pointerdown", stop, true);
      window.removeEventListener("click", stop, true);
      clearTimeout(timer);
    };
  }, [auto, autoChoices, pickedId, submitChoice]);

  return {
    life, snapshot, living, feed, decision, dead: deathScreen, abided, stage, scene, paused, speed, shown, roster, facts,
    /** The year clock is running; the HUD bar follows `yearClock.progress()`, which never goes back within a year. */
    ticking, yearClock,
    /** Entries of the year in progress that the ledger shows (undefined: the last year is fully shown). */
    revealed: yearOpen ? revealed : undefined,
    spendingOpen, skipping,
    notice, dismissNotice: () => setNotice(null),
    /** The Moments (Kỷ niệm) starred in this Soul, with the star toggle and whether the Life has room for one more. */
    kept, toggleMoment: (m: MomentTarget) => starMoment.mutate(m), momentBusy: starMoment.isPending,
    auto,
    autoChoosing: !!autoChoices?.length,
    /** The option auto mode will choose when its countdown ends (chosen when the card appears). */
    autoPick: autoChoices?.length ? pickedId : undefined,
    canStartAuto: !dialogOpen && !life?.investments?.pending && !(choose.isPending && choose.variables?.spend),
    startAuto: () => {
      setPaused(false);
      setAuto(true);
    },
    stopAuto: () => setAuto(false),
    canSkip: !dialogOpen && !decision && !scene && !deathScreen && !abided
      && (!!retryAdvance || (!skipping && (advance.isPending || (!controlBusy && (queue.length > 0 || yearOpen))))),
    skipToDecision: () => {
      setNotice(passing);
      if (retryAdvance) askMore(retryAdvance);
      setSkipping(true);
    },
    openSpending: () => {
      if (auto || skipping) return;
      if (choose.variables?.spend) choose.reset();
      setSpendingOpen(true);
    },
    closeSpending: () => setSpendingOpen(false),
    businessOpen,
    openBusiness: () => {
      if (auto || skipping) return;
      if (choose.variables?.spend) choose.reset();
      setBusinessOpen(true);
    },
    closeBusiness: () => setBusinessOpen(false),
    holdForMenu: setMenuOpen,
    holdForPursuit: setPursuitOpen,
    spendingError: choose.variables?.spend && choose.isError,
    /** What the last purchase did, shown in the dialog until it is reopened. */
    spendOutcome: (choose.variables?.spend && choose.data?.outcome) || [],
    workError: actOnWork.isError,
    /** The Focus on its way to the server (picked, or sent and not yet answered): the chips show it as chosen. */
    pendingFocus: wanted?.target ?? (actOnWork.isPending && actOnWork.variables?.action === "focus" ? actOnWork.variables.target : undefined),
    busy: start.isPending || resume.isPending || controlBusy,
    pursuitBusy: controlBusy || skipping,
    error: start.error ?? resume.error ?? advance.error ?? (choose.variables?.spend ? null : choose.error) ?? setPursuit.error,
    start: useCallback((name: string) => start.mutate(name), [start]),
    /** Continues an unfinished Soul of the account. */
    resume: (lifeId: string) => resume.mutate(lifeId),
    /** Back to the list of Souls (the Soul stays where it is on the server). */
    leave: () => {
      openLifeId.current = undefined;
      setLife(null);
      setSnapshot(null);
      setQueue([]);
      setFeed([]);
      setYearOpen(false);
      setDecision(null);
      setSkipping(false);
      bufferedYears.current = [];
      setAuto(false);
    },
    choose: (choiceId: string) => submitChoice({ choiceId }),
    spend: (choiceId: string) => submitChoice({ choiceId, spend: true }),
    acceptJob: (target: string) => actOnWork.mutate({ action: "accept", target }),
    searchForWork: () => actOnWork.mutate({ action: "search" }),
    setFocus: (target: string) => { if (lifeId) setWantedFocus({ lifeId, target }); },
    /** Leave the death screen for the Judgment scene. */
    acknowledgeDeath: () => setDead(false),
    setPursuit: (main: string, secondary: string) => setPursuit.mutate({ main, secondary }),
    togglePause: () => setPaused((p) => !p),
    /** Stops the clock (idempotent): the birth page holds it for as long as it shows. */
    hold: () => setPaused(true),
    setSpeed,
  };
}

/** Everything the screens read from and do to the running Life. */
export type LifeRun = ReturnType<typeof useLifeRun>;
