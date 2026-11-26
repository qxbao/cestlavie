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
export function useLifeRun(api: Api, msPerYear = MS_PER_YEAR) {
  const [life, setLife] = useState<LifeView | null>(null);
  const [queue, setQueue] = useState<Year[]>([]);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [shown, setShown] = useState<Year | null>(null); // the year the player is looking at
  const [roster, setRoster] = useState<Roster | null>(null);
  const [living, setLiving] = useState<Figure[]>([]); // the descendants and old enemies the Afterlife watches
  const [decision, setDecision] = useState<Decision | null>(null);
  const [dead, setDead] = useState(false);
  const [paused, setPaused] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);
  const shownYear = useRef(0);

  /** A new stage starts its own count of years and its own roster. */
  const enter = (prev: LifeView | null, next: LifeView | undefined) => {
    if (!next) return;
    if (stageOf(prev) !== stageOf(next) || prev?.birthYear !== next.birthYear) {
      shownYear.current = 0;
      setShown(null);
      setRoster({ year: next.year, figures: next.figures });
      setLiving(next.living ?? []);
    }
  };

  const advance = useMutation({
    mutationFn: (lifeId: string) => api.advance({ lifeId }),
    onSuccess: (res) => {
      setLife(res.life ?? null);
      setQueue(res.years);
    },
  });
  /** Begins playing a Soul that the server has just made or that the player picks from the list. */
  const open = (res: { life?: LifeView }) => {
      setFeed([]);
      setDecision(null);
      setDead(false);
      setPaused(false);
      setShown(null);
      shownYear.current = 0;
      setRoster(res.life ? { year: res.life.year, figures: res.life.figures } : null);
      setLiving(res.life?.living ?? []);
      setLife(res.life ?? null);
      if (res.life) advance.mutate(res.life.lifeId);
  };
  const start = useMutation({ mutationFn: (name: string) => api.startLife({ name }), onSuccess: open });
  const resume = useMutation({ mutationFn: (lifeId: string) => api.getLife({ lifeId }), onSuccess: open });
  const choose = useMutation({
    mutationFn: (choiceId: string) =>
      api.choose({ lifeId: life!.lifeId, decisionNo: life!.decisionNo, choiceId }),
    onSuccess: (res) => {
      setFeed((f) => [...f, { kind: "outcome", entries: res.outcome }]);
      setDecision(null);
      setDead(false);
      enter(life, res.life);
      setLife(res.life ?? null);
      if (res.life && stageOf(res.life) !== "dissolved") advance.mutate(res.life.lifeId);
    },
  });
  const setPursuit = useMutation({
    mutationFn: (p: { main: string; secondary: string }) =>
      api.setPursuit({
        lifeId: life!.lifeId,
        decisionNo: life!.decisionNo,
        // Before the first year is shown the Afterlife is at its year 0, a Life at its birth year.
        atYear: shownYear.current || (stageOf(life) === "afterlife" ? 0 : life!.birthYear),
        ...p,
      }),
    onSuccess: (res) => {
      setLife(res.life ?? null);
      // The server re-simulated everything after the displayed year; years shown meanwhile stay.
      setQueue(res.years.filter((y) => y.year > shownYear.current));
    },
  });

  const stage = stageOf(life);
  const head = queue[0];
  // The death screen of a Life stands between its last year and the Judgment scene.
  const deathScreen = dead && stage === "judgment";
  // Hold the clock while a Pursuit change is in flight: otherwise years from the old simulation
  // could be shown after at_year and then silently replaced.
  const ticking = !paused && !decision && !deathScreen && !setPursuit.isPending && head !== undefined;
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
    life, living, feed, decision, dead: deathScreen, abided, stage, scene, paused, speed, shown, roster,
    busy: start.isPending || resume.isPending || advance.isPending || choose.isPending,
    pursuitBusy: setPursuit.isPending,
    error: (start.error ?? resume.error ?? advance.error ?? choose.error ?? setPursuit.error) as Error | null,
    start: useCallback((name: string) => start.mutate(name), [start]),
    /** Continues an unfinished Soul of the account. */
    resume: (lifeId: string) => resume.mutate(lifeId),
    /** Back to the list of Souls (the Soul stays where it is on the server). */
    leave: () => {
      setLife(null);
      setQueue([]);
      setFeed([]);
      setDecision(null);
    },
    choose: (id: string) => choose.mutate(id),
    /** Leave the death screen for the Judgment scene. */
    acknowledgeDeath: () => setDead(false),
    setPursuit: (main: string, secondary: string) => setPursuit.mutate({ main, secondary }),
    togglePause: () => setPaused((p) => !p),
    setSpeed,
  };
}
