/** The Soul this browser tab is playing, kept in sessionStorage: a reload (F5) of the tab reopens it, while a new
 *  tab starts on the landing (sessionStorage is per tab). Storage may be blocked; then a reload shows the landing. */
const key = "cestlavie.playing";

export function playingLife(): string | undefined {
  try {
    return window.sessionStorage.getItem(key) ?? undefined;
  } catch {
    return undefined;
  }
}

export function rememberPlaying(lifeId: string | undefined) {
  try {
    if (lifeId) window.sessionStorage.setItem(key, lifeId);
    else window.sessionStorage.removeItem(key);
  } catch {
    // Blocked storage: the tab simply starts on the landing after a reload.
  }
}
