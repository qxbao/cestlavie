import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode, Suspense, lazy, useEffect, useState, useSyncExternalStore } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { createApi } from "./api";
import { vi } from "./i18n";
import { SharedLife } from "./SharedLife";
import { WelcomeGate } from "./WelcomeGate";
import "./styles.css";

const queryClient = new QueryClient();
const accountChanges = new EventTarget();
let accountVersion = 0;
const api = createApi("/", (session, identityChanged) => {
  queryClient.setQueryData(["account"], session);
  if (!identityChanged) return;
  accountVersion++;
  // Clear data even for an unmounted Chronicle, and refetch any active account queries.
  void queryClient.resetQueries({ predicate: ({ queryKey }) =>
    queryKey[0] === "souls" || queryKey[0] === "chronicle" });
  accountChanges.dispatchEvent(new Event("change"));
});
const subscribe = (change: () => void) => {
  accountChanges.addEventListener("change", change);
  return () => accountChanges.removeEventListener("change", change);
};
const getAccountVersion = () => accountVersion;

// The content review page exists only in dev builds: import.meta.env.DEV is false in production, so the
// bundler drops this branch and the page never ships.
const ReviewPage = import.meta.env.DEV
  ? lazy(() => import("./review/ReviewPage").then((m) => ({ default: m.ReviewPage })))
  : null;
const reviewing = ReviewPage !== null && location.hash === "#/review";

type Theme = "light" | "dark";
const themeKey = "cestlavie.theme";
const systemTheme = window.matchMedia("(prefers-color-scheme: dark)");
const subscribeToTheme = (change: () => void) => {
  systemTheme.addEventListener("change", change);
  return () => systemTheme.removeEventListener("change", change);
};
const systemIsDark = () => systemTheme.matches;

function savedTheme(): Theme | null {
  try {
    const saved = window.localStorage.getItem(themeKey);
    return saved === "light" || saved === "dark" ? saved : null;
  } catch {
    return null;
  }
}

const initialTheme = reviewing ? null : savedTheme();
if (initialTheme) document.documentElement.dataset.theme = initialTheme;

function ThemeToggle() {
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
    <div className="mx-auto flex h-12 w-full max-w-4xl shrink-0 items-center justify-end px-4">
      <button type="button" aria-pressed={dark} onClick={toggle}
        className="rounded border border-page-border bg-page-panel px-3 py-1 text-sm">
        {vi.controls.darkTheme}
      </button>
    </div>
  );
}

if (!reviewing) {
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState !== "visible") return;
    // Start a new lookup even when the account query began before this tab became visible.
    void queryClient.cancelQueries({ queryKey: ["account"] }).then(() =>
      queryClient.fetchQuery({ queryKey: ["account"], queryFn: api.refreshSession, retry: false }),
    ).catch(() => {
      // The account query displays the localized error.
    });
  });
}

function Game({ onOpenWelcome, online }: { onOpenWelcome: () => void; online: boolean }) {
  const version = useSyncExternalStore(subscribe, getAccountVersion);
  const [hash, setHash] = useState(window.location.hash);
  const [initialLife, setInitialLife] = useState<{ id: string; version: number }>();
  useEffect(() => {
    const change = () => setHash(window.location.hash);
    window.addEventListener("hashchange", change);
    return () => window.removeEventListener("hashchange", change);
  }, []);
  const shared = /^#\/kiem\/([^/]+)$/.exec(hash)?.[1];
  if (shared) {
    return <SharedLife api={api} id={shared} onPlay={(id) => {
      setInitialLife({ id, version: accountVersion });
      window.location.hash = "";
    }} />;
  }
  return (
    <App key={version} api={api} features={api}
      online={online}
      onOpenWelcome={onOpenWelcome}
      initialLifeId={initialLife?.version === version ? initialLife.id : undefined}
      handoffStartedLife={(id) => {
        if (version === accountVersion) return false;
        // The mutation began in the App for the previous account. Resume in the current App.
        setInitialLife({ id, version: accountVersion });
        return true;
      }}
    />
  );
}

function subscribeToNetwork(change: () => void) {
  window.addEventListener("online", change);
  window.addEventListener("offline", change);
  return () => {
    window.removeEventListener("online", change);
    window.removeEventListener("offline", change);
  };
}

function GameShell() {
  const online = useSyncExternalStore(subscribeToNetwork, () => navigator.onLine);
  return (
    <div className="game-shell flex min-h-dvh flex-col text-page-ink md:h-dvh">
      <ThemeToggle />
      {!online && (
        <p role="alert" className="sticky top-0 z-50 border-y border-page-border bg-page-panel px-4 py-2 text-center font-medium">
          {vi.offline}
        </p>
      )}
      <WelcomeGate>{(onOpenWelcome) => (
        <div className="contents" inert={!online}>
          <Game onOpenWelcome={onOpenWelcome} online={online} />
        </div>
      )}</WelcomeGate>
    </div>
  );
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {reviewing && ReviewPage ? (
        <Suspense>
          <ReviewPage />
        </Suspense>
      ) : (
        <GameShell />
      )}
    </QueryClientProvider>
  </StrictMode>,
);
