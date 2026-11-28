import type { ReactNode } from "react";
import { vi } from "../i18n";
import { eras, lifeMinutes, countryIds, type Era, type LifeMinutes } from "./startOptions";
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
export function Options({ open, onToggle, name, onName, era, onEra, country, onCountry, minutes, onMinutes }: {
  open: boolean; onToggle: (open: boolean) => void;
  name: string; onName: (name: string) => void;
  era: Era; onEra: (era: Era) => void;
  country: string; onCountry: (country: string) => void;
  minutes: LifeMinutes; onMinutes: (minutes: LifeMinutes) => void;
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
          <Choice label={text.territoryDrawn} selected={country === ""} onSelect={() => onCountry("")} />
          {countryIds.map((id) => (
            <Choice key={id} label={text.countries[id] ?? id} selected={country === id} onSelect={() => onCountry(id)} />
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
