import { useEffect, useMemo, useRef, useState } from "react";
import type { Api, GameApi } from "./api";
import { BirthSequence } from "./birth/BirthSequence";
import { Chronicle } from "./Chronicle";
import { DeathScreen } from "./death/DeathScreen";
import { EndScreen } from "./death/EndScreens";
import { Landing } from "./landing/Landing";
import { msPerYearFor, savedLifeMinutes, type LifeMinutes, type StartOptions } from "./landing/startOptions";
import { PlayScreen } from "./play/PlayScreen";
import { rememberPlaying } from "./playingTab";
import { stageOf, useLifeRun } from "./useLifeRun";

/** Picks the screen for where the Soul is: the landing, the birth of a Life, play, the death sequence, the end of a
 *  Soul or the Chronicle. The screens live in landing/, birth/, play/, death/ (docs/ui-design.md §7). */
export function App({ api, msPerYear, features, initialLifeId, handoffStartedLife, online = true }: {
  api: Api; msPerYear?: number; features?: GameApi; initialLifeId?: string;
  handoffStartedLife?: (id: string) => boolean;
  online?: boolean;
}) {
  // The landing's options ride on the next StartLife request: birth year and Territory.
  const startOptions = useRef<StartOptions>({});
  const startingApi = useMemo<Api>(() => ({
    ...api,
    startLife: (request, options) => {
      const chosen = startOptions.current;
      startOptions.current = {};
      return api.startLife({ ...request, ...chosen }, options);
    },
  }), [api]);
  const [lifeMinutes, setLifeMinutes] = useState<LifeMinutes>(savedLifeMinutes);
  const run = useLifeRun(startingApi, msPerYear ?? msPerYearFor(lifeMinutes), handoffStartedLife, online);
  const { resume } = run;
  const openedLife = useRef<string | undefined>(undefined);
  const [page, setPage] = useState<"play" | "chronicle">("play");
  // A Life gets its birth sequence once, as it begins (a new Soul or a rebirth); opening a Soul that is already
  // under way skips it.
  const [greeted, setGreeted] = useState<ReadonlySet<string>>(new Set()); // Lives whose birth is done or skipped
  const [resuming, setResuming] = useState(false);
  const [linkOpened, setLinkOpened] = useState(false);
  const [tracked, setTracked] = useState("");
  useEffect(() => {
    if (initialLifeId && initialLifeId !== openedLife.current) {
      openedLife.current = initialLifeId;
      resume(initialLifeId);
    }
  }, [initialLifeId, resume]);

  const life = run.life;
  // Remember the open Soul for this tab so a reload comes back to it; leaving to the landing forgets it.
  const openId = life?.lifeId;
  const hadLife = useRef(false);
  useEffect(() => {
    if (openId) {
      hadLife.current = true;
      rememberPlaying(openId);
    } else if (hadLife.current) {
      rememberPlaying(undefined);
    }
  }, [openId]);
  // A remembered Soul that can no longer be opened (deleted, another account) must not trap the tab.
  useEffect(() => {
    if (run.error && !openId && initialLifeId) rememberPlaying(undefined);
  }, [run.error, openId, initialLifeId]);
  const birthKey = life ? `${life.lifeId}:${life.livesLived}:${life.birthYear}` : "";
  if (birthKey !== tracked) {
    // A new Life came into view: one opened from the list or a link has already begun.
    setTracked(birthKey);
    if (life && (resuming || (life.lifeId === initialLifeId && !linkOpened))) {
      setGreeted(new Set(greeted).add(birthKey));
      setLinkOpened(true);
    }
    if (resuming) setResuming(false);
  }
  const birthing = !!life && stageOf(life) === "life" && !run.shown && !run.decision
    && !greeted.has(birthKey) && !run.dead && !run.abided;

  // The clock must not run while the birth sequence shows: hold it, and let it go on "Bắt đầu Kiếp này". The hold is
  // kept, not taken once: reopening the Soul meanwhile (a stale answer reloads it) lets the clock go again.
  const { paused, togglePause, hold } = run;
  useEffect(() => {
    if (birthing && !paused) hold();
  }, [birthing, paused, hold]);

  // Each screen opens at its top: the landing's scroll (the Soul list) must not carry into play or a death sequence.
  const screen = page === "chronicle" ? "chronicle" : !life ? "landing" : birthing ? "birth"
    : stageOf(life) === "dissolved" || run.abided ? "end" : run.dead ? "death" : "play";
  useEffect(() => {
    window.scrollTo(0, 0);
  }, [screen]);

  if (page === "chronicle") return <Chronicle api={api} features={features} onBack={() => setPage("play")} />;

  if (!life) {
    return (
      <Landing api={api} features={features} busy={run.busy} error={run.error}
        lifeMinutes={lifeMinutes} onLifeMinutes={setLifeMinutes}
        onResume={(id) => {
          setResuming(true);
          run.resume(id);
        }}
        onStart={(name, options) => {
          setResuming(false);
          startOptions.current = options ?? {};
          run.start(name);
        }}
        onChronicle={() => setPage("chronicle")} />
    );
  }
  if (birthing) {
    return <BirthSequence key={birthKey} life={life} onBegin={() => {
      setGreeted(new Set(greeted).add(birthKey));
      if (paused) togglePause();
    }} />;
  }
  if (stageOf(life) === "dissolved" || run.abided) return <EndScreen run={run} features={features} onChronicle={() => setPage("chronicle")} />;
  if (run.dead) return <DeathScreen run={run} features={features} onBranch={(id) => { setResuming(true); run.resume(id); }} />;
  // The year clock stops while the Chronicle is open; the player starts it again on coming back.
  return <PlayScreen run={run} features={features} online={online} onChronicle={() => {
    if (!paused) hold();
    setPage("chronicle");
  }} />;
}
