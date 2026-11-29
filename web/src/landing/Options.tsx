import type { ReactNode } from "react";
import { vi } from "../i18n";
import { eras, lifeMinutes, type Era, type LifeMinutes } from "./startOptions";
import { landingText } from "./strings";

const text = landingText.options;

function Choice({ label, selected, onSelect }: { label: string; selected: boolean; onSelect: () => void }) {
  return (
    <button type="button" role="radio" aria-checked={selected} onClick={onSelect}
      className="btn btn-ghost min-h-9 px-3.5 py-1.5 text-sm">
      {label}
    </button>
  );
}

function Group({ legend, children }: { legend: string; children: ReactNode }) {
  return (
    <div role="radiogroup" aria-label={legend} className="space-y-2">
      <p className="font-semibold">{legend}</p>
      <div className="flex flex-wrap gap-2">{children}</div>
    </div>
  );
}

/** Tùy chọn: collapsed; the defaults let the player start at once. */
export function Options({ open, onToggle, name, onName, era, onEra, minutes, onMinutes, start, imprints = [], imprint = "", onImprint }: {
  open: boolean; onToggle: (open: boolean) => void;
  /** The start button at the foot of the panel (it submits the landing form): its label and whether it is locked. */
  start: { label: string; disabled: boolean };
  name: string; onName: (name: string) => void;
  era: Era; onEra: (era: Era) => void;
  minutes: LifeMinutes; onMinutes: (minutes: LifeMinutes) => void;
  /** The Imprints the account has met that a new Soul may start with (the Imprint Book, ADR 0022). */
  imprints?: ReadonlyArray<{ id: string; name: string }>; imprint?: string; onImprint?: (id: string) => void;
}) {
  return (
    <details id="landing-options" className="panel" open={open} onToggle={(event) => onToggle(event.currentTarget.open)}>
      <summary className="panel-title cursor-pointer select-none px-5 py-4 text-2xl">{text.title}</summary>
      <div className="space-y-5 px-5 pb-5">
        <p className="text-fg-2">{text.hint}</p>
        <label className="flex max-w-sm flex-col gap-1 font-semibold">
          {vi.identity.firstName}
          <input className="field font-normal" value={name} maxLength={80}
            onChange={(event) => onName(event.target.value)} />
        </label>
        <Group legend={text.era}>
          {eras.map((value) => <Choice key={value} label={text.eras[value]} selected={era === value} onSelect={() => onEra(value)} />)}
        </Group>
        <Group legend={text.territory}>
          {/* Nobody chooses where they are born: the birthplace is always drawn (settled 2026-11-29). */}
          <Choice label={text.territoryDrawn} selected onSelect={() => {}} />
        </Group>
        <Group legend={text.length}>
          {lifeMinutes.map((value) => (
            <Choice key={value} label={text.lengths[value] ?? String(value)} selected={minutes === value} onSelect={() => onMinutes(value)} />
          ))}
        </Group>
        {imprints.length > 0 && (
          <Group legend={vi.afterlife.startImprint}>
            <Choice label={vi.afterlife.noStartImprint} selected={imprint === ""} onSelect={() => onImprint?.("")} />
            {imprints.map((im) => (
              <Choice key={im.id} label={im.name} selected={imprint === im.id} onSelect={() => onImprint?.(im.id)} />
            ))}
          </Group>
        )}
        <button type="submit" className="btn btn-primary px-8" disabled={start.disabled} aria-label={text.startWith}
          aria-describedby={start.disabled ? "landing-full" : undefined}>{start.label}</button>
      </div>
    </details>
  );
}
