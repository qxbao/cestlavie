import { useEffect, useState, type ReactNode } from "react";
import type { LifeView } from "../gen/cestlavie/v1/life_pb";
import { stageOf } from "../useLifeRun";
import { PursuitDialog } from "./PursuitDialog";
import { play } from "./strings";
import { Icon } from "../ui/icons";

/** "Định hướng" (docs/ui-design.md §10): the current Pursuit as a chip with its one-line summary and the button that
 *  opens the picker. Occupation and Skills sit in a fold inside, open by default. The same card serves a Life and an Afterlife. */
export function PathCard({ life, open, age, busy, onChange, onChoosing, children }: {
  life: LifeView; open: string[]; age: number; busy: boolean;
  onChange: (main: string, secondary: string) => void;
  /** Told when the picker opens and closes, so the year clock and auto mode wait while it is open. */
  onChoosing?: (choosing: boolean) => void;
  children?: ReactNode;
}) {
  const [choosing, setChoosingState] = useState(false);
  const setChoosing = (value: boolean) => {
    setChoosingState(value);
    onChoosing?.(value);
  };
  // A card that goes away with its picker open (death, a new screen) must not leave the clock held.
  useEffect(() => () => onChoosing?.(false), [onChoosing]);
  const s = play.pursuit;
  const pursuits = life.pursuits ?? [];
  const main = pursuits.find((p) => p.id === life.pursuitMain);
  const second = pursuits.find((p) => p.id === life.pursuitSecondary);
  return (
    <section aria-label={play.path.title} className="panel space-y-3 p-4">
      <h2 className="panel-title"><Icon name="path" className="panel-icon" />{play.path.title}</h2>
      <p className="flex flex-wrap items-center gap-2">
        <span className="rounded-full bg-accent/15 px-3 py-1 text-sm font-semibold text-accent">{main?.name ?? life.pursuitMain}</span>
        {second && <span className="text-sm text-fg-2">{s.alongside(second.name.toLocaleLowerCase("vi"))}</span>}
      </p>
      {main?.summary && <p className="text-sm">{main.summary}</p>}
      <button type="button" className="btn btn-outline w-full" disabled={busy} onClick={() => setChoosing(true)}>
        {s.change}
      </button>
      {children && (
        <details className="fold sub-block" open>
          <summary><span className="text-sm font-semibold">{s.details}</span></summary>
          <div className="mt-3 space-y-0">{children}</div>
        </details>
      )}
      {choosing && (
        <PursuitDialog
          life={life}
          open={open}
          age={age}
          withSecondary={stageOf(life) === "life"}
          busy={busy}
          onConfirm={(m, sec) => {
            setChoosing(false);
            onChange(m, sec);
          }}
          onClose={() => setChoosing(false)}
        />
      )}
    </section>
  );
}
