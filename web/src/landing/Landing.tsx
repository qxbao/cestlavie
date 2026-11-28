import { useQuery } from "@tanstack/react-query";
import { useState, type CSSProperties } from "react";
import { playerError, type Api, type GameApi } from "../api";
import { vi } from "../i18n";
import { ShellMenu } from "../ShellMenu";
import { WelcomeNote } from "../WelcomeGate";
import { Hero } from "./Hero";
import { Options } from "./Options";
import { ContinueCards, LifeShelf, LoopPanels } from "./Sections";
import { resolveStartOptions, saveLifeMinutes, type Era, type LifeMinutes, type StartOptions } from "./startOptions";
import { landingText } from "./strings";
import "./landing.css";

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

/** The first screen, shown while no Life is open: a title screen over the looping pixel Cycle, then the running
 *  Souls, the options, the loop of Luân hồi and the shelf of past Lives (docs/ui-design.md §7). */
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

  const all = souls.data?.souls ?? [];
  // A Soul keeps the number it has in creation order, the same one the Chronicle shows.
  const running = all.flatMap((soul, i) => soul.status === "running" ? [{ soul, no: i + 1 }] : []);

  const openOptions = () => {
    setOptionsOpen(true);
    requestAnimationFrame(() => document.getElementById("landing-options")?.scrollIntoView?.({ behavior: "smooth", block: "center" }));
  };
  const chooseLength = (minutes: LifeMinutes) => {
    saveLifeMinutes(minutes);
    onLifeMinutes?.(minutes);
  };

  return (
    <main className="relative w-full">
      <div className="floating-menu"><ShellMenu api={features} /></div>
      <form onSubmit={(event) => {
        event.preventDefault();
        if (!busy) onStart(name.trim(), resolveStartOptions(era, country));
      }}>
        <Hero>
          <h1 tabIndex={-1} aria-label={landingText.title} className="hero-title">{heroTitle}</h1>
          <div className="hero-rule" aria-hidden="true" />
          <p className="hero-premise">{landingText.premise}</p>
          <div className="hero-actions">
            <button type="submit" className="btn btn-primary hero-start" disabled={busy}>{busy ? landingText.starting : landingText.start}</button>
            <button type="button" className="btn btn-ghost" aria-expanded={optionsOpen} aria-controls="landing-options" onClick={openOptions}>
              {landingText.options.title}
            </button>
            <WelcomeNote />
          </div>
        </Hero>
        {error && (
          <p role="alert" className="mx-auto mt-4 max-w-[96rem] px-4 text-son sm:px-8">{playerError(error, vi.lifeActionFailed)}</p>
        )}
        <div className="mx-auto max-w-[96rem] space-y-12 px-4 py-10 sm:px-8">
          <ContinueCards souls={running} busy={busy} onResume={onResume} />
          {souls.isError && (
            <p className="flex flex-wrap items-center gap-3 text-fg-2">
              {landingText.soulsError}
              <button type="button" className="btn btn-ghost" onClick={() => void souls.refetch()}>{landingText.retry}</button>
            </p>
          )}
          <Options open={optionsOpen} onToggle={setOptionsOpen} name={name} onName={setName} era={era} onEra={setEra}
            country={country} onCountry={setCountry} minutes={lifeMinutes} onMinutes={chooseLength} />
        </div>
      </form>
      <div className="mx-auto max-w-[96rem] space-y-12 px-4 pb-16 sm:px-8">
        <LoopPanels />
        <LifeShelf api={api} onChronicle={onChronicle} />
      </div>
    </main>
  );
}
