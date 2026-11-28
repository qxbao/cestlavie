import { vi } from "./i18n";
import { landingText } from "./landing/strings";
import { GentleToggle } from "./safety";

/** The 18+ content note, inline next to the Start button (docs/ui-design.md §7). It never blocks the screen:
 *  a short line is always shown and the full text sits behind a disclosure. */
export function WelcomeNote() {
  return (
    <div className="hero-note max-w-md text-sm leading-relaxed text-eggshell/85">
      <p>{landingText.noteShort}</p>
      <div className="mt-2"><GentleToggle variant="plain" /></div>
      <details className="mt-2">
        <summary className="cursor-pointer underline underline-offset-2">{vi.welcome.open}</summary>
        <div className="panel mt-3 space-y-2 p-4 text-left text-eggshell">
          <p>{vi.welcome.intro}</p>
          <h2 className="font-semibold">{vi.welcome.warning}</h2>
          <p>{vi.welcome.themes}</p>
          <p>{vi.welcome.boundaries}</p>
          <p>{vi.welcome.gentle}</p>
        </div>
      </details>
    </div>
  );
}
