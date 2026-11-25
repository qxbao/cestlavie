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

/**
 * The clock lives on the client (ADR 0001: the server keeps no clock). The server returns the
 * whole stretch of years up to the next decision; this hook plays them one by one at the chosen
 * speed and stops at a decision card or at death. Changing the Pursuit only holds it for the round
 * trip: the server re-simulates the years after the displayed one and the queue is swapped.
 */
export function useLifeRun(api: Api, msPerYear = MS_PER_YEAR) {
  const [life, setLife] = useState<LifeView | null>(null);
  const [queue, setQueue] = useState<Year[]>([]);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [shown, setShown] = useState<Year | null>(null); // the year the player is looking at
  const [roster, setRoster] = useState<Roster | null>(null);
  const [decision, setDecision] = useState<Decision | null>(null);
  const [dead, setDead] = useState(false);
  const [paused, setPaused] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);
  const shownYear = useRef(0);

  const advance = useMutation({
    mutationFn: (lifeId: string) => api.advance({ lifeId }),
    onSuccess: (res) => {
      setLife(res.life ?? null);
      setQueue(res.years);
    },
  });
  const start = useMutation({
    mutationFn: () => api.startLife({}),
    onSuccess: (res) => {
      setFeed([]);
      setDecision(null);
      setDead(false);
      setPaused(false);
      setShown(null);
      shownYear.current = 0;
      setRoster(res.life ? { year: res.life.birthYear, figures: res.life.figures } : null);
      setLife(res.life ?? null);
      if (res.life) advance.mutate(res.life.lifeId);
    },
  });
  const choose = useMutation({
    mutationFn: (choiceId: string) =>
      api.choose({ lifeId: life!.lifeId, decisionNo: life!.decisionNo, choiceId }),
    onSuccess: (res) => {
      setFeed((f) => [...f, { kind: "outcome", entries: res.outcome }]);
      setDecision(null);
      setLife(res.life ?? null);
      if (res.life) advance.mutate(res.life.lifeId);
    },
  });
  const setPursuit = useMutation({
    mutationFn: (p: { main: string; secondary: string }) =>
      api.setPursuit({
        lifeId: life!.lifeId,
        decisionNo: life!.decisionNo,
        atYear: shownYear.current || life!.birthYear,
        ...p,
      }),
    onSuccess: (res) => {
      setLife(res.life ?? null);
      // The server re-simulated everything after the displayed year; years shown meanwhile stay.
      setQueue(res.years.filter((y) => y.year > shownYear.current));
    },
  });

  const head = queue[0];
  // Hold the clock while a Pursuit change is in flight: otherwise years from the old simulation
  // could be shown after at_year and then silently replaced.
  const ticking = !paused && !decision && !dead && !setPursuit.isPending && head !== undefined;
  useEffect(() => {
    if (!ticking) return;
    const timer = setTimeout(() => {
      shownYear.current = head.year;
      setQueue((q) => q.slice(1));
      setFeed((f) => [...f, { kind: "year", year: head }]);
      setShown(head);
      if ((head.figures?.length ?? 0) > 0) setRoster({ year: head.year, figures: head.figures });
      if (head.decision) setDecision(head.decision); // a decision card always stops the clock
      if (head.died) setDead(true);
    }, msPerYear / speed);
    return () => clearTimeout(timer);
  }, [ticking, head, speed, msPerYear]);

  return {
    life, feed, decision, dead, paused, speed, shown, roster,
    busy: start.isPending || advance.isPending || choose.isPending,
    pursuitBusy: setPursuit.isPending,
    error: (start.error ?? advance.error ?? choose.error ?? setPursuit.error) as Error | null,
    start: useCallback(() => start.mutate(), [start]),
    choose: (id: string) => choose.mutate(id),
    setPursuit: (main: string, secondary: string) => setPursuit.mutate({ main, secondary }),
    togglePause: () => setPaused((p) => !p),
    setSpeed,
  };
}
