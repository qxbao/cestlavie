import type { ReactNode } from "react";
import { vi } from "../i18n";
import { eras, lifeMinutes, territoryIds, type Era, type LifeMinutes } from "./startOptions";
import { landingText } from "./strings";

const text = landingText.options;

function Choice({ label, selected, onSelect }: { label: string; selected: boolean; onSelect: () => void }) {
  return (
    <button type="button" role="radio" aria-checked={selected} onClick={onSelect}
      className={`border-2 px-3 py-1.5 text-sm ${selected ? "border-ink bg-accent text-accent-fg" : "border-line hover:border-fg"}`}>
      {label}
    </button>
  );
}

function Group({ legend, children }: { legend: string; children: ReactNode }) {
  return (
    <div role="radiogroup" aria-label={legend} className="space-y-1.5">
      <p className="font-semibold">{legend}</p>
      <div className="flex flex-wrap gap-2">{children}</div>
    </div>
  );
}

/** Tùy chọn: collapsed; the defaults let the player start at once. */
export function Options({ open, onToggle, name, onName, era, onEra, territory, onTerritory, minutes, onMinutes }: {
  open: boolean; onToggle: (open: boolean) => void;
  name: string; onName: (name: string) => void;
  era: Era; onEra: (era: Era) => void;
  territory: string; onTerritory: (territory: string) => void;
  minutes: LifeMinutes; onMinutes: (minutes: LifeMinutes) => void;
}) {
  return (
    <details id="landing-options" className="pixel-frame" open={open} onToggle={(event) => onToggle(event.currentTarget.open)}>
      <summary className="cursor-pointer select-none px-4 py-3 font-display text-2xl font-bold">{text.title}</summary>
      <div className="space-y-4 px-4 pb-4">
        <p className="text-fg-2">{text.hint}</p>
        <label className="flex max-w-sm flex-col gap-1 font-semibold">
          {vi.identity.firstName}
          <input className="border-2 border-line bg-surface px-3 py-2 font-normal" value={name} maxLength={80}
            onChange={(event) => onName(event.target.value)} />
        </label>
        <Group legend={text.era}>
          {eras.map((value) => <Choice key={value} label={text.eras[value]} selected={era === value} onSelect={() => onEra(value)} />)}
        </Group>
        <Group legend={text.territory}>
          <Choice label={text.territoryDrawn} selected={territory === ""} onSelect={() => onTerritory("")} />
          {territoryIds.map((id) => (
            <Choice key={id} label={text.territories[id] ?? id} selected={territory === id} onSelect={() => onTerritory(id)} />
          ))}
        </Group>
        <Group legend={text.length}>
          {lifeMinutes.map((value) => (
            <Choice key={value} label={text.lengths[value] ?? String(value)} selected={minutes === value} onSelect={() => onMinutes(value)} />
          ))}
        </Group>
      </div>
    </details>
  );
}
