import { Icon } from "../ui/icons";
import { play } from "./strings";

/** "Phím tắt" in the play screen's "⋯" menu: the keys of play/shortcuts.ts. Hidden on touch screens (no keyboard). */
export function ShortcutList() {
  const s = play.shortcuts;
  return (
    <details className="menu-item menu-details shortcut-item">
      <summary className="cursor-pointer"><span className="menu-label"><Icon name="shortcuts" />{s.title}</span></summary>
      <dl className="shortcut-list">
        {s.list.map(([key, what]) => (
          <div key={key} className="contents">
            <dt><kbd>{key}</kbd></dt>
            <dd>{what}</dd>
          </div>
        ))}
      </dl>
    </details>
  );
}
