import { useState, useSyncExternalStore } from "react";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";

type Theme = "light" | "dark";
const themeKey = "cestlavie.theme";
// matchMedia is missing in some test environments (jsdom): fall back to the light system theme.
const systemTheme = typeof window.matchMedia === "function" ? window.matchMedia("(prefers-color-scheme: dark)") : null;
const subscribeToTheme = (change: () => void) => {
  systemTheme?.addEventListener("change", change);
  return () => systemTheme?.removeEventListener("change", change);
};
const systemIsDark = () => systemTheme?.matches ?? false;

function savedTheme(): Theme | null {
  try {
    const saved = window.localStorage.getItem(themeKey);
    return saved === "light" || saved === "dark" ? saved : null;
  } catch {
    return null;
  }
}

const initialTheme = location.hash === "#/review" ? null : savedTheme();
if (initialTheme) document.documentElement.dataset.theme = initialTheme;

export function ThemeToggle() {
  const [theme, setTheme] = useState(initialTheme);
  const prefersDark = useSyncExternalStore(subscribeToTheme, systemIsDark);
  const dark = theme === null ? prefersDark : theme === "dark";
  const toggle = () => {
    const next = dark ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    setTheme(next);
    try {
      window.localStorage.setItem(themeKey, next);
    } catch {
      // Blocked storage still allows a toggle for this page.
    }
  };
  return (
    <button type="button" aria-pressed={dark} onClick={toggle} className="menu-item">
      <span className="menu-label"><Icon name="theme" />{vi.controls.darkTheme}</span>
      <span aria-hidden="true" className="menu-switch" />
    </button>
  );
}

