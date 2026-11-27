export function deviceHasSeen(key: string): boolean {
  try {
    return localStorage.getItem(key) === "1";
  } catch {
    return false;
  }
}

export function markDeviceSeen(key: string): void {
  try {
    localStorage.setItem(key, "1");
  } catch {
    // The current screen still works when storage is blocked.
  }
}
