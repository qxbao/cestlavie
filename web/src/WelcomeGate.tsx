import { vi } from "./i18n";
import { landingText } from "./landing/strings";

/** The 18+ content note, inline next to the Start button (docs/ui-design.md §7). It never blocks the screen:
 *  a short line is always shown and the full text sits behind a disclosure. */
export function WelcomeNote() {
  return (
    <div className="max-w-md text-sm text-eggshell" style={{ textShadow: "0 1px 0 #130e0b" }}>
      <p>{landingText.noteShort}</p>
      <details className="mt-1">
        <summary className="cursor-pointer underline">{vi.welcome.open}</summary>
        <div className="mt-2 space-y-2 bg-lacquer/80 p-3 text-left">
          <p>{vi.welcome.intro}</p>
          <h2 className="font-semibold">{vi.welcome.warning}</h2>
          <p>{vi.welcome.themes}</p>
          <p>{vi.welcome.boundaries}</p>
        </div>
      </details>
    </div>
  );
}
