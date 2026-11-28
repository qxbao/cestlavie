import { useEffect, useRef, useState } from "react";
import type { Api, GameApi } from "./api";
import { Chronicle } from "./Chronicle";
import { DeathScreen } from "./death/DeathScreen";
import { EndScreen } from "./death/EndScreens";
import { Landing } from "./landing/Landing";
import { PlayScreen } from "./play/PlayScreen";
import { stageOf, useLifeRun } from "./useLifeRun";

/** Picks the screen for where the Soul is: the landing, play, the death sequence, the end of a Soul or the
 *  Chronicle. The screens live in landing/, play/, death/ (docs/ui-design.md §7). */
export function App({ api, msPerYear, features, initialLifeId, handoffStartedLife, onOpenWelcome, online = true }: {
  api: Api; msPerYear?: number; features?: GameApi; initialLifeId?: string;
  handoffStartedLife?: (id: string) => boolean;
  onOpenWelcome?: () => void;
  online?: boolean;
}) {
  const run = useLifeRun(api, msPerYear, handoffStartedLife, online);
  const { resume } = run;
  const openedLife = useRef<string | undefined>(undefined);
  const [page, setPage] = useState<"play" | "chronicle">("play");
  useEffect(() => {
    if (initialLifeId && initialLifeId !== openedLife.current) {
      openedLife.current = initialLifeId;
      resume(initialLifeId);
    }
  }, [initialLifeId, resume]);

  if (page === "chronicle") return <Chronicle api={api} features={features} onBack={() => setPage("play")} />;


  if (!run.life) {
    return (
      <Landing api={api} features={features} busy={run.busy} error={run.error}
        onResume={run.resume} onStart={run.start} onChronicle={() => setPage("chronicle")} onOpenWelcome={onOpenWelcome} />
    );
  }
  if (stageOf(run.life) === "dissolved" || run.abided) return <EndScreen run={run} onChronicle={() => setPage("chronicle")} />;
  if (run.dead) return <DeathScreen run={run} />;
  return <PlayScreen run={run} features={features} online={online} />;
}
