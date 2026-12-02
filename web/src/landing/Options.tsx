import { useEffect, useRef, type ReactNode } from "react";
import { vi } from "../i18n";
import type { ImprintBookEntry } from "../gen/cestlavie/v1/life_pb";
import { Icon } from "../ui/icons";
import { ImprintPicker } from "./ImprintPicker";
import { countryIds, eras, lifeMinutes, type Era, type LifeMinutes } from "./startOptions";
import { landingText } from "./strings";

const text = landingText.options;

function Choice({ label, selected, onSelect }: { label: string; selected: boolean; onSelect: () => void }) {
  return (
    <button type="button" role="radio" aria-checked={selected} onClick={onSelect} className="choice">
      {label}
    </button>
  );
}

function Group({ legend, children }: { legend: string; children: ReactNode }) {
  return (
    <div role="radiogroup" aria-label={legend} className="choice-group">
      <p className="choice-legend">{legend}</p>
      <div className="choice-row">{children}</div>
    </div>
  );
}

/** Tùy chọn: a sheet over the title screen (inside the landing form, so its button starts the Life with these
 *  choices); the defaults let the player start without opening it. */
export function Options({ open, onToggle, name, onName, era, onEra, country, onCountry, minutes, onMinutes, start, imprints = [], imprint = "", onImprint }: {
  open: boolean; onToggle: (open: boolean) => void;
  /** The start button at the foot of the sheet (it submits the landing form): its label and whether it is locked. */
  start: { label: string; disabled: boolean };
  name: string; onName: (name: string) => void;
  era: Era; onEra: (era: Era) => void;
  country: string; onCountry: (country: string) => void;
  minutes: LifeMinutes; onMinutes: (minutes: LifeMinutes) => void;
  /** The Imprints the account has met that a new Soul may start with (the Imprint Book, ADR 0022). */
  imprints?: readonly ImprintBookEntry[]; imprint?: string; onImprint?: (id: string) => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      if (dialog.showModal) dialog.showModal();
      else dialog.open = true;
      // The sheet itself takes the focus, not its close button: no ring lights up on a pointer open, and Tab
      // still reaches every control in order.
      dialog.focus();
    } else if (!open && dialog.open) dialog.close?.();
  }, [open]);
  return (
    <dialog ref={ref} tabIndex={-1} id="landing-options" className="options-sheet" aria-labelledby="landing-options-title"
      // React passes a nested dialog's close up the component tree although the DOM event does not bubble: closing
      // the Imprint inventory closed Tùy chọn with it. Only this dialog's own close counts.
      onClose={(event) => { if (event.target === event.currentTarget) onToggle(false); }}
      onClick={(event) => { if (event.target === event.currentTarget) onToggle(false); }}>
      <div className="options-inner">
        <header className="options-head">
          <h2 id="landing-options-title" className="options-title">{text.title}</h2>
          <button type="button" className="btn btn-ghost options-close" aria-label={text.close} onClick={() => onToggle(false)}>
            <Icon name="close" />
          </button>
        </header>
        <p className="options-hint">{text.hint}</p>
        <label className="choice-group">
          <span className="choice-legend">{vi.identity.firstName}</span>
          <input className="field options-name" value={name} maxLength={80} autoComplete="off"
            onChange={(event) => onName(event.target.value)} />
        </label>
        <Group legend={text.era}>
          {eras.map((value) => <Choice key={value} label={text.eras[value]} selected={era === value} onSelect={() => onEra(value)} />)}
        </Group>
        <label className="choice-group">
          <span className="choice-legend">{text.country}</span>
          <select className="field options-name" value={country} onChange={(event) => onCountry(event.target.value)}>
            <option value="">{text.territoryDrawn}</option>
            {countryIds.map((id) => <option key={id} value={id}>{text.countries[id]}</option>)}
          </select>
        </label>
        <Group legend={text.length}>
          {lifeMinutes.map((value) => (
            <Choice key={value} label={text.lengths[value] ?? String(value)} selected={minutes === value} onSelect={() => onMinutes(value)} />
          ))}
        </Group>
        {imprints.length > 0 && (
          <ImprintPicker imprints={imprints} value={imprint} onChange={(id) => onImprint?.(id)} />
        )}
        <div className="options-foot">
          <button type="submit" className="btn btn-primary options-start" disabled={start.disabled} aria-label={text.startWith}
            aria-describedby={start.disabled ? "landing-full" : undefined}>{start.label}</button>
        </div>
      </div>
    </dialog>
  );
}
