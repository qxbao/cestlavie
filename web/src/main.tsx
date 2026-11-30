import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode, Suspense, lazy, useEffect, useState, useSyncExternalStore } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { playingLife } from "./playingTab";
import { createApi } from "./api";
import { vi } from "./i18n";
import { SharedLife } from "./SharedLife";
import "./styles.css";
import "./ThemeToggle"; // applies the saved theme before first paint
import "./readingPreferences"; // and the reading settings (text size, legible font, motion)
import { Notice } from "./ui/Notice";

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

function Game({ online }: { online: boolean }) {
  const version = useSyncExternalStore(subscribe, getAccountVersion);
  const [hash, setHash] = useState(window.location.hash);
  // A reload of this tab reopens the Soul it was playing (playingTab.ts); a new tab starts on the landing.
  const [initialLife, setInitialLife] = useState<{ id: string; version: number } | undefined>(() => {
    const id = playingLife();
    return id ? { id, version: accountVersion } : undefined;
  });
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
    <div className="game-shell flex min-h-dvh flex-col text-fg">
      {!online && (
        <Notice floating>{vi.offline}</Notice>
      )}
      <div className="contents" inert={!online}>
        <Game online={online} />
      </div>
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
