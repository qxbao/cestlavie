import { useMutation } from "@tanstack/react-query";
import { useCallback, useEffect, useState } from "react";
import type { Api } from "./api";
import type { Decision, Entry, LifeView, Year } from "./gen/cestlavie/v1/life_pb";

export const SPEEDS = [1, 2, 4, 8, 16] as const;
export type Speed = (typeof SPEEDS)[number];

/** One line of the year stream: either a server year or the outcome after a choice. */
export type FeedItem =
  | { kind: "year"; year: Year }
  | { kind: "outcome"; entries: Entry[] };

/**
 * The clock lives on the client (ADR 0001: the server keeps no clock). The server returns the
 * whole stretch of years up to the next decision; this hook plays them one by one at the chosen
 * speed and stops at a decision card or at death.
 */
export function useLifeRun(api: Api) {
  const [life, setLife] = useState<LifeView | null>(null);
  const [queue, setQueue] = useState<Year[]>([]);
  const [feed, setFeed] = useState<FeedItem[]>([]);
  const [decision, setDecision] = useState<Decision | null>(null);
  const [dead, setDead] = useState(false);
  const [paused, setPaused] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);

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

  const head = queue[0];
  const ticking = !paused && !decision && !dead && head !== undefined;
  useEffect(() => {
    if (!ticking) return;
    const timer = setTimeout(() => {
      setQueue((q) => q.slice(1));
      setFeed((f) => [...f, { kind: "year", year: head }]);
      if (head.decision) setDecision(head.decision); // a decision card always stops the clock
      if (head.died) setDead(true);
    }, 1000 / speed);
    return () => clearTimeout(timer);
  }, [ticking, head, speed]);

  return {
    life, feed, decision, dead, paused, speed,
    busy: start.isPending || advance.isPending || choose.isPending,
    error: (start.error ?? advance.error ?? choose.error) as Error | null,
    start: useCallback(() => start.mutate(), [start]),
    choose: (id: string) => choose.mutate(id),
    togglePause: () => setPaused((p) => !p),
    setSpeed,
  };
}
