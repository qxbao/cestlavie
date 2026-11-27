import { useMutation } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import type { Api } from "./api";
import type { Decision, Entry, Figure, LifeView, Year } from "./gen/cestlavie/v1/life_pb";

export const SPEEDS = [1, 2, 4, 8, 16] as const;
export type Speed = (typeof SPEEDS)[number];

/** About 15 seconds per year at 1× (design: Life, pacing). */
export const MS_PER_YEAR = 15_000;

/** One line of the year stream: either a server year or the outcome after a choice. */
export type FeedItem =
  | { kind: "year"; year: Year }
  | { kind: "outcome"; entries: Entry[] };

/** The roster as of a year; later years add the time that has passed to the ages. */
export type Roster = { year: number; figures: Figure[] };

/** Where the Soul is in its cycle (LifeView.stage); an older server leaves it empty, which is a Life. */
export type Stage = "life" | "judgment" | "afterlife" | "gate" | "potion" | "imprint" | "end" | "kalpa" | "dissolved" | "abiding";
export const stageOf = (life: LifeView | null | undefined): Stage => (life?.stage || "life") as Stage;

/** The stages whose decision is a scene answered with Choose, outside the year stream. */
const SCENES: Stage[] = ["judgment", "gate", "potion", "imprint", "end", "kalpa"];

/**
 * The clock lives on the client (ADR 0001: the server keeps no clock). The server returns the
 * whole stretch of years up to the next decision; this hook plays them one by one at the chosen
 * speed and stops at a decision card or at the end of a Life. The Afterlife runs on the same clock:
 * its years carry the Realm's stats, and a long stretch without a card is fetched piece by piece.
 * Between stages (Judgment, Rebirth Gate, Imprint drop) the clock stops on a scene. Changing the
 * Pursuit only holds it for the round trip: the server re-simulates the years after the displayed
 * one and the queue is swapped.
 */
export function useLifeRun(api: Api, msPerYear = MS_PER_YEAR, handoffStartedLife?: (id: string) => boolean) {
  const [life, setLife] = useState<LifeView | null>(null);
  const [snapshot, setSnapshot] = useState<LifeView | null>(null);
  const [queue, setQueue] = useState<Year[]>([]);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [shown, setShown] = useState<Year | null>(null); // the year the player is looking at
  const [roster, setRoster] = useState<Roster | null>(null);
  const [living, setLiving] = useState<Figure[]>([]); // the descendants and old enemies the Afterlife watches
  const [decision, setDecision] = useState<Decision | null>(null);
  const [dead, setDead] = useState(false);
  const [paused, setPaused] = useState(false);
  const [spendingOpen, setSpendingOpen] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);
  const shownYear = useRef(0);

  // Advance may return the displayed year again when a dated action leaves a decision there.
  const replaceYears = (years: Year[]) => {
    const current = shownYear.current;
    const refreshed = current > 0 ? years.find((year) => year.year === current) : undefined;
    if (refreshed) {
      setShown(refreshed);
      setDecision(refreshed.decision ?? null);
    }
    setQueue(current > 0 ? years.filter((year) => year.year > current) : years);
  };

  const advance = useMutation({
    mutationFn: (lifeId: string) => api.advance({ lifeId }),
    onSuccess: (res) => {
      setLife(res.life ?? null);
      replaceYears(res.years);
    },
  });
  /** Begins playing a Soul that the server has just made or that the player picks from the list. */
  const open = (res: { life?: LifeView }) => {
      setFeed([]);
    setQueue([]);
      setDecision(null);
      setDead(false);
      setPaused(false);
    setSpendingOpen(false);
      setShown(null);
      shownYear.current = 0;
      setRoster(res.life ? { year: res.life.year, figures: res.life.figures } : null);
      setLiving(res.life?.living ?? []);
      setLife(res.life ?? null);
    setSnapshot(res.life ?? null);
      if (res.life) advance.mutate(res.life.lifeId);
  };
  const start = useMutation({
    mutationFn: (name: string) => api.startLife({ name }),
    onSuccess: (res) => {
      if (res.life && handoffStartedLife?.(res.life.lifeId)) return;
      open(res);
    },
  });
  const resume = useMutation({ mutationFn: (lifeId: string) => api.getLife({ lifeId }), onSuccess: open });
  const choose = useMutation({
    mutationFn: ({ choiceId }: { choiceId: string; spend?: boolean }) =>
      api.choose({ lifeId: life!.lifeId, decisionNo: life!.decisionNo, choiceId }),
    onSuccess: (res, { spend }) => {
      const next = res.life ?? null;
      const displayedStage = scene ? stage : shown ? (shown.realmId ? "afterlife" : "life") : stageOf(snapshot);
      const sameStage = next && stageOf(next) === displayedStage && life?.birthYear === next.birthYear;
      if (res.outcome.length) setFeed((f) => [...f, { kind: "outcome", entries: res.outcome }]);
      setSnapshot(next);
      setLife(next);
      setQueue([]);
      setDead(false);
      const investmentCard = next?.investments?.pending ?? null;
      setDecision(sameStage ? investmentCard : null);
      if (!sameStage) {
        shownYear.current = 0;
        setShown(null);
        setRoster(next ? { year: next.year, figures: next.figures } : null);
        setLiving(next?.living ?? []);
        setSpendingOpen(false);
      } else if (shown && (spend || next.money?.year === shown.year)) {
        setShown({
          ...shown,
          residence: next.residence ?? shown.residence,
          money: next.money,
          work: next.work,
          investments: next.investments,
          afterlifeMoney: next.afterlifeMoney?.balance ?? shown.afterlifeMoney,
          afterlifeSpending: next.afterlifeSpending ?? [],
        });
      }
      if (next && stageOf(next) !== "dissolved" && !(sameStage && (next.pending || investmentCard))) {
        advance.mutate(next.lifeId);
      }
    },
  });
  const setPursuit = useMutation({
    mutationFn: (p: { main: string; secondary: string }) =>
      api.setPursuit({
        lifeId: life!.lifeId,
        decisionNo: life!.decisionNo,
        atYear: shownYear.current || (snapshot?.realm ? snapshot.year : snapshot?.money?.year ?? life!.birthYear),
        ...p,
      }),
    onSuccess: (res) => {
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
    onSuccess: (res, { action, target }) => {
      if (res.outcome.length) setFeed((f) => [...f, { kind: "outcome", entries: res.outcome }]);
      setLife(res.life ?? null);
      if (action === "accept") {
        setShown((year) => year?.work ? { ...year, work: { ...year.work, offers: [] } } : year);
        setSnapshot((view) => view?.work ? { ...view, work: { ...view.work, offers: [] } } : view);
      }
      replaceYears(res.years);
      if (action === "focus" && target) {
        setShown((year) => year?.work ? { ...year, work: { ...year.work, focus: target } } : year);
        setSnapshot((view) => view?.work ? { ...view, work: { ...view.work, focus: target } } : view);
      }
    },
  });

  const stage = stageOf(life);
  const head = queue[0];
  // The death screen of a Life stands between its last year and the Judgment scene.
  const deathScreen = dead && stage === "judgment";
  // Hold the clock while a Pursuit change is in flight: otherwise years from the old simulation
  // could be shown after at_year and then silently replaced.
  const controlBusy = choose.isPending || setPursuit.isPending || actOnWork.isPending || advance.isPending;
  const ticking = !paused && !spendingOpen && !decision && !deathScreen && !controlBusy && head !== undefined;
  const lifeId = life?.lifeId;
  const askMore = advance.mutate;
  useEffect(() => {
    if (!ticking) return;
    const timer = setTimeout(() => {
      shownYear.current = head.year;
      setQueue((q) => q.slice(1));
      setFeed((f) => [...f, { kind: "year", year: head }]);
      setShown(head);
      if ((head.figures?.length ?? 0) > 0) setRoster({ year: head.year, figures: head.figures });
      if ((head.living?.length ?? 0) > 0) setLiving(head.living);
      if (head.decision) setDecision(head.decision); // a decision card always stops the clock
      if (head.died) setDead(true);
      // An Afterlife stretch ended without a card, the Gate or the second death: ask for the next one.
      if (queue.length === 1 && stage === "afterlife" && !head.decision && !head.died && lifeId) askMore(lifeId);
    }, msPerYear / speed);
    return () => clearTimeout(timer);
  }, [ticking, head, queue.length, stage, lifeId, askMore, speed, msPerYear]);

  // The scene of the stage the Soul is in, once the years before it have been played.
  // An Abiding Soul has left the Cycle: its last years are played, then the Soul rests.
  const abided = stage === "abiding" && queue.length === 0 && !advance.isPending;

  const scene = life && SCENES.includes(stage) && queue.length === 0 && !deathScreen && !advance.isPending ? life.pending ?? null : null;

  return {
    life, snapshot, living, feed, decision, dead: deathScreen, abided, stage, scene, paused, speed, shown, roster,
    spendingOpen,
    openSpending: () => {
      if (choose.variables?.spend) choose.reset();
      setSpendingOpen(true);
    },
    closeSpending: () => setSpendingOpen(false),
    spendingError: choose.variables?.spend && choose.isError,
    /** What the last purchase did, shown in the dialog until it is reopened. */
    spendOutcome: (choose.variables?.spend && choose.data?.outcome) || [],
    workError: actOnWork.isError,
    busy: start.isPending || resume.isPending || controlBusy,
    pursuitBusy: controlBusy,
    error: start.error ?? resume.error ?? advance.error ?? (choose.variables?.spend ? null : choose.error) ?? setPursuit.error,
    start: useCallback((name: string) => start.mutate(name), [start]),
    /** Continues an unfinished Soul of the account. */
    resume: (lifeId: string) => resume.mutate(lifeId),
    /** Back to the list of Souls (the Soul stays where it is on the server). */
    leave: () => {
      setLife(null);
      setSnapshot(null);
      setQueue([]);
      setFeed([]);
      setDecision(null);
    },
    choose: (choiceId: string) => choose.mutate({ choiceId }),
    spend: (choiceId: string) => choose.mutate({ choiceId, spend: true }),
    acceptJob: (target: string) => actOnWork.mutate({ action: "accept", target }),
    searchForWork: () => actOnWork.mutate({ action: "search" }),
    setFocus: (target: string) => actOnWork.mutate({ action: "focus", target }),
    /** Leave the death screen for the Judgment scene. */
    acknowledgeDeath: () => setDead(false),
    setPursuit: (main: string, secondary: string) => setPursuit.mutate({ main, secondary }),
    togglePause: () => setPaused((p) => !p),
    setSpeed,
  };
}
