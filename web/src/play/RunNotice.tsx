import type { RunNotice as Notice } from "../useLifeRun";
import { play } from "./strings";

/** The line over the play screen when the run stops at a big event ("Đến quyết định tiếp theo") or rests on it
 *  (a run at 4× or faster). A polite status, so a screen reader hears it without losing the focus. */
export function RunNotice({ notice, onDismiss }: { notice: Notice | null; onDismiss: () => void }) {
  if (!notice) return null;
  if (notice.text) {
    return (
      <p role="status" className="run-notice">
        <span className="min-w-0 flex-1">{notice.text}</span>
        <button type="button" className="btn btn-ghost" onClick={onDismiss}>{play.notice.dismiss}</button>
      </p>
    );
  }
  const what = play.notice.kinds[notice.kind] ?? play.notice.fallback;
  return (
    <p role="status" className="run-notice">
      <span className="min-w-0 flex-1">
        {play.notice.stopped(what)}
        {notice.sticky && <span className="block text-xs text-fg-2">{play.notice.resume}</span>}
      </span>
      {notice.sticky && (
        <button type="button" className="btn btn-ghost" onClick={onDismiss}>{play.notice.dismiss}</button>
      )}
    </p>
  );
}
