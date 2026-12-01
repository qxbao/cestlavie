import { useEffect, useRef, useState, type ReactNode } from "react";
import type { ImprintBookEntry } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { Icon } from "../ui/icons";
import { ImprintDetail, ImprintSeal, ImprintTags } from "../ui/ImprintMarks";

/** The starting-Imprint choice of Tùy chọn (ADR 0022): one row naming the choice, which opens an inventory of the
 *  pickable Imprints the account has met: a grid of seals beside the one in focus in full. A tap only brings an
 *  Imprint into focus (a phone has no hover, and the player should read it before taking it); the button at the foot,
 *  or a double click, takes it. */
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
      // The sheet itself takes the focus, not its close button: no ring lights up on a pointer open, and Tab
      // still reaches every control in order.
      dialog.focus();
    } else if (!open && dialog.open) dialog.close?.();
  }, [open]);
  const chosen = imprints.find((im) => im.id === value);
  const shown = imprints.find((im) => im.id === focus);
  const pick = (id: string) => {
    onChange(id);
    setOpen(false);
  };
  const tile = (id: string, name: string, seal: ReactNode, tags?: ReactNode) => (
    <li key={id || "none"}>
      <button type="button" role="option" aria-selected={focus === id} className="imprint-tile"
        data-chosen={value === id || undefined} onClick={() => setFocus(id)} onDoubleClick={() => pick(id)}>
        {seal}
        <span className="imprint-tile-name">{name}</span>
        {tags}
        {value === id && <Icon name="check" className="imprint-tile-check" />}
      </button>
    </li>
  );
  return (
    <div className="choice-group">
      <p className="choice-legend">{vi.afterlife.startImprint}</p>
      <button type="button" className="imprint-pick-open" aria-haspopup="dialog" onClick={() => { setFocus(value); setOpen(true); }}>
        {chosen ? <ImprintSeal kind={chosen.kind} rarity={chosen.rarity} /> : <ImprintSeal kind="none" />}
        <span className="imprint-pick-text">
          <span className="imprint-pick-label">{chosen ? chosen.name : vi.afterlife.noStartImprint}</span>
          {chosen ? <ImprintTags kind={chosen.kind} rarity={chosen.rarity} lives={chosen.lives} />
            : <span className="imprint-pick-count">{t.count(imprints.length)}</span>}
        </span>
        <span className="imprint-pick-change">{t.change}<Icon name="next" /></span>
      </button>
      <dialog ref={ref} tabIndex={-1} className="imprint-inventory" aria-labelledby="imprint-inventory-title"
        onClose={(event) => { event.stopPropagation(); setOpen(false); }}
        onClick={(event) => { if (event.target === event.currentTarget) setOpen(false); }}>
        <header className="options-head imprint-inventory-head">
          <h3 id="imprint-inventory-title" className="options-title">{t.title}</h3>
          <button type="button" className="btn btn-ghost options-close" aria-label={t.close} onClick={() => setOpen(false)}>
            <Icon name="close" />
          </button>
        </header>
        <div className="imprint-inventory-body">
          <ul role="listbox" aria-label={t.title} className="imprint-grid">
            {tile("", vi.afterlife.noStartImprint, <ImprintSeal kind="none" size="lg" />)}
            {imprints.map((im) => tile(im.id, im.name, <ImprintSeal kind={im.kind} rarity={im.rarity} size="lg" />,
              <ImprintTags kind={im.kind} rarity={im.rarity} className="imprint-tile-tags" />))}
          </ul>
          <aside className="imprint-inventory-detail" aria-live="polite">
            {shown ? (
              <>
                <div className="imprint-detail-head">
                  <ImprintSeal kind={shown.kind} rarity={shown.rarity} size="lg" />
                  <div>
                    <p className="imprint-detail-name">{shown.name}</p>
                    <ImprintTags kind={shown.kind} rarity={shown.rarity} lives={shown.lives} />
                  </div>
                </div>
                <ImprintDetail text={shown.text} effects={shown.effects} />
              </>
            ) : (
              <>
                <div className="imprint-detail-head">
                  <ImprintSeal kind="none" size="lg" />
                  <p className="imprint-detail-name">{vi.afterlife.noStartImprint}</p>
                </div>
                <p className="im-detail-quiet">{t.none}</p>
              </>
            )}
          </aside>
        </div>
        <footer className="imprint-inventory-foot">
          <button type="button" className="btn btn-primary imprint-inventory-take" onClick={() => pick(shown ? shown.id : "")}>
            {shown ? t.confirm : t.confirmNone}
          </button>
        </footer>
      </dialog>
    </div>
  );
}
