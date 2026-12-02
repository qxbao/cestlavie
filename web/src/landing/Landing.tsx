import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type CSSProperties } from "react";
import { playerError, type Api, type GameApi } from "../api";
import { vi } from "../i18n";
import { ShellMenu } from "../ShellMenu";
import { WelcomeNote } from "../WelcomeGate";
import { Hero } from "./Hero";
import { Options } from "./Options";
import { ContinueCards, LifeShelf } from "./Sections";
import { CycleStory } from "./CycleStory";
import { ImprintBook, useImprintBook } from "./ImprintBook";
import { resolveStartOptions, saveLifeMinutes, type Era, type LifeMinutes, type StartOptions } from "./startOptions";
import { landingText } from "./strings";
import "./landing.css";
import { Notice } from "../ui/Notice";
import { Icon } from "../ui/icons";

export function StartSoulForm({ title, busy, onStart }: {
  title: string; busy: boolean; onStart: (name: string) => void;
}) {
  const [name, setName] = useState("");
  return (
    <form className="flex min-w-0 flex-wrap items-end gap-3" onSubmit={(event) => {
      event.preventDefault();
      if (!busy) onStart(name.trim());
    }}>
      <label className="flex min-w-0 max-w-full flex-col gap-1 text-left text-sm">
        {vi.identity.firstName}
        <input
          className="field min-w-0 max-w-full"
          value={name}
          onChange={(event) => setName(event.target.value)}
          maxLength={80}
        />
      </label>
      <button className="btn btn-primary px-6" disabled={busy}>
        {title}
      </button>
    </form>
  );
}

const heroTitle = [...landingText.title].map((letter, i) => (
  <span key={i} aria-hidden="true" style={{ "--c": i } as CSSProperties}>{letter}</span>
));

/** The first screen, shown while no Life is open: a title screen over the looping pixel Cycle (Tùy chọn opens as a
 *  sheet over it), then the running Souls, Luân hồi told by scrolling, the shelf of past Lives and the Imprint Book
 *  (docs/ui-design.md §7). */
export function Landing({ api, features, busy, error, onResume, onStart, onChronicle, lifeMinutes = 15, onLifeMinutes }: {
  api: Api; features?: GameApi; busy: boolean; error: Error | null;
  onResume: (id: string) => void; onStart: (name: string, options?: StartOptions) => void; onChronicle: () => void;
  lifeMinutes?: LifeMinutes; onLifeMinutes?: (minutes: LifeMinutes) => void;
}) {
  const souls = useQuery({ queryKey: ["souls"], queryFn: () => api.listSouls({}), retry: false });
  const [name, setName] = useState("");
  const [era, setEra] = useState<Era>("random");
  const [country, setCountry] = useState("");
  const [optionsOpen, setOptionsOpen] = useState(false);
  const [imprint, setImprint] = useState("");
  const book = useImprintBook(api);
  // Today's Fate Lot: the same birth for every player (UTC day); the button names it before it is drawn.
  const lot = useQuery({ queryKey: ["dailyLot"], queryFn: () => api.getDailyLot({}), retry: false, staleTime: 10 * 60_000 });
  const pickable = (book.data?.imprints ?? []).filter((im) => im.met && im.pickable);

  const all = souls.data?.souls ?? [];
  // A Soul keeps the number it has in creation order, the same one the Chronicle shows.
  const running = all.flatMap((soul, i) => soul.status === "running" ? [{ soul, no: i + 1 }] : []);
  const max = souls.data?.maxRunning || 8;
  const full = running.length >= max; // the server refuses a ninth running Soul too
  const client = useQueryClient();
  const refresh = () => void client.invalidateQueries({ queryKey: ["souls"] });
  const remove = useMutation({ mutationFn: (lifeId: string) => api.deleteSoul({ lifeId }), onSettled: refresh });
  const restart = useMutation({
    mutationFn: (lifeId: string) => api.restartSoul({ lifeId }),
    onSuccess: (res) => { refresh(); if (res.life) onResume(res.life.lifeId); },
    onError: refresh,
  });
  const soulBusy = busy || remove.isPending || restart.isPending;

  const chooseLength = (minutes: LifeMinutes) => {
    saveLifeMinutes(minutes);
    onLifeMinutes?.(minutes);
  };
  // "Chơi tiếp" resumes the Soul played last that can still be played, not the one made last (a playtest of
  // 2026-11-30 pressed where the button usually is and started a new Life when the newest Soul was outdated).
  const latest = running.map(({ soul }) => soul).filter((soul) => !soul.outdated)
    .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))[0];
  const latestName = latest && (latest.name || landingText.soulOrigin(latest.territoryName, latest.birthYear));

  return (
    <main className="landing">
      <div className="floating-menu"><ShellMenu api={features} /></div>
      <form onSubmit={(event) => {
        event.preventDefault();
        if (!busy && !full) onStart(name.trim(), resolveStartOptions(era, country, Math.random, imprint));
      }}>
        <Hero>
          <h1 tabIndex={-1} aria-label={landingText.title} className="hero-title">{heroTitle}</h1>
          <p className="hero-premise">{landingText.premise}</p>
          <div className="hero-actions">
            <div className="hero-main">
              <button type="submit" className="btn btn-primary hero-start" disabled={busy || full}
                aria-describedby={full ? "landing-full" : undefined}>
                <span className="hero-start-label">{busy ? landingText.starting : landingText.start}</span>
              </button>
              <button type="button" className="hero-options" aria-haspopup="dialog" aria-expanded={optionsOpen}
                aria-controls="landing-options" title={landingText.options.title} onClick={() => setOptionsOpen(true)}>
                <Icon name="options" /><span className="hero-options-label">{landingText.options.title}</span>
              </button>
            </div>
            {(latest || lot.data) && (
              <div className="hero-cards">
                {latest && (
                  <button type="button" className="hero-card" disabled={busy} onClick={() => onResume(latest.lifeId)}>
                    <Icon name="resume" className="hero-card-icon" />
                    <span className="hero-card-text">
                      <span className="hero-card-kicker">{landingText.continueLatest}</span>
                      <span className="hero-card-detail">{latestName}</span>
                    </span>
                  </button>
                )}
                {lot.data && (
                  <button type="button" className="hero-card" disabled={busy || full}
                    title={landingText.lot.hint} onClick={() => onStart(name.trim(), { dailyLot: true })}>
                    <Icon name="lot" className="hero-card-icon" />
                    <span className="hero-card-text">
                      <span className="hero-card-kicker">{landingText.lot.button}</span>
                      <span className="hero-card-detail">{landingText.lot.birth(lot.data.birthYear, lot.data.territoryName)}</span>
                    </span>
                  </button>
                )}
              </div>
            )}
            <WelcomeNote />
            {full && (
              <p id="landing-full" className="hero-full">
                {landingText.souls.full(max)}{" "}
                <a href="#landing-continue" className="underline" onClick={(event) => {
                  event.preventDefault();
                  document.getElementById("landing-continue")?.scrollIntoView({ behavior: "smooth", block: "start" });
                }}>{landingText.souls.toList}</a>
              </p>
            )}
          </div>
        </Hero>
        {error && <Notice floating>{playerError(error, vi.lifeActionFailed)}</Notice>}
        <Options open={optionsOpen} onToggle={setOptionsOpen} name={name} onName={setName} era={era} onEra={setEra}
          country={country} onCountry={setCountry}
          minutes={lifeMinutes} onMinutes={chooseLength} imprints={pickable} imprint={imprint} onImprint={setImprint}
          start={{ label: busy ? landingText.starting : landingText.start, disabled: busy || full }} />
      </form>
      <div className="land-body">
        <ContinueCards souls={running} busy={soulBusy} max={max} onResume={onResume}
          onRemove={(id) => remove.mutate(id)} onRestart={(id) => restart.mutate(id)} />
        {(remove.error ?? restart.error) && (
          <Notice floating onClose={() => { remove.reset(); restart.reset(); }}>
            {playerError((remove.error ?? restart.error)!, landingText.souls.actionFailed)}
          </Notice>
        )}
        {souls.isError && <Notice onRetry={() => void souls.refetch()}>{landingText.soulsError}</Notice>}
      </div>
      <CycleStory />
      <div className="land-body">
        <LifeShelf api={api} onChronicle={onChronicle} />
        <ImprintBook api={api} />
      </div>
      <footer className="land-foot">
        <p className="land-foot-mark" aria-hidden="true">{landingText.title}</p>
        <p>{landingText.footer}</p>
        <p className="land-foot-links"><a href="/privacy.html">{landingText.privacy}</a><a href="/credits.html">{landingText.credits}</a></p>
      </footer>
    </main>
  );
}
