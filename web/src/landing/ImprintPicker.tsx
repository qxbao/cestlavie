import { useEffect, useRef, useState } from "react";
import type { ImprintBookEntry } from "../gen/cestlavie/v1/life_pb";
import { label, vi } from "../i18n";
import { ImprintDetail, KIND_STYLE, RarityBadge } from "../play/panels";
import { Icon } from "../ui/icons";

/** The starting-Imprint choice of Tùy chọn (ADR 0022): one button naming the choice, which opens an inventory of the
 *  pickable Imprints the account has met, a grid of tiles beside the chosen one in full. Picking one closes it. */
export function ImprintPicker({ imprints, value, onChange }: {
  imprints: readonly ImprintBookEntry[]; value: string; onChange: (id: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const [focus, setFocus] = useState(value);
  const ref = useRef<HTMLDialogElement>(null);
  const t = vi.afterlife.picker;
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      if (dialog.showModal) dialog.showModal();
      else dialog.open = true;
    } else if (!open && dialog.open) dialog.close?.();
  }, [open]);
  const chosen = imprints.find((im) => im.id === value);
  const shown = imprints.find((im) => im.id === focus);
  const pick = (id: string) => {
    onChange(id);
    setOpen(false);
  };
  return (
    <div className="choice-group">
      <p className="choice-legend">{vi.afterlife.startImprint}</p>
      <button type="button" className="imprint-pick-open" aria-haspopup="dialog" onClick={() => { setFocus(value); setOpen(true); }}>
        <Icon name="imprints" className="imprint-pick-icon" />
        <span className="imprint-pick-label">{chosen ? chosen.name : vi.afterlife.noStartImprint}</span>
        <span className="imprint-pick-count">{t.count(imprints.length)}</span>
      </button>
      <dialog ref={ref} className="imprint-inventory" aria-label={t.title}
        onClose={(event) => { event.stopPropagation(); setOpen(false); }}
        onClick={(event) => { if (event.target === event.currentTarget) setOpen(false); }}>
        <header className="options-head">
          <h3 className="options-title">{t.title}</h3>
          <button type="button" className="btn btn-ghost options-close" aria-label={t.close} onClick={() => setOpen(false)}>
            <Icon name="close" />
          </button>
        </header>
        <div className="imprint-inventory-body">
          <ul role="listbox" aria-label={t.title} className="imprint-grid">
            <li>
              <button type="button" role="option" aria-selected={value === ""} className="imprint-tile" data-focus={focus === "" || undefined}
                onMouseEnter={() => setFocus("")} onFocus={() => setFocus("")} onClick={() => pick("")}>
                <span className="imprint-tile-name">{vi.afterlife.noStartImprint}</span>
              </button>
            </li>
            {imprints.map((im) => (
              <li key={im.id}>
                <button type="button" role="option" aria-selected={value === im.id} className="imprint-tile" data-focus={focus === im.id || undefined}
                  onMouseEnter={() => setFocus(im.id)} onFocus={() => setFocus(im.id)} onClick={() => pick(im.id)}>
                  <Icon name="imprints" className="imprint-tile-icon" />
                  <span className="imprint-tile-name">{im.name}</span>
                  <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>{label(vi.afterlife.kinds, im.kind)}</span>
                  <RarityBadge rarity={im.rarity} />
                </button>
              </li>
            ))}
          </ul>
          <aside className="imprint-inventory-detail" aria-live="polite">
            {shown ? (
              <>
                <p className="font-semibold">{shown.name}</p>
                <p className="text-xs text-fg-2">{vi.afterlife.imprintLasts(shown.lives)}</p>
                <ImprintDetail text={shown.text} effects={shown.effects} />
              </>
            ) : <p className="text-sm text-fg-2">{t.none}</p>}
          </aside>
        </div>
      </dialog>
    </div>
  );
}
