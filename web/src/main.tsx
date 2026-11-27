import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode, Suspense, lazy, useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { createApi } from "./api";
import { SharedLife } from "./SharedLife";
import "./styles.css";

const queryClient = new QueryClient();
const api = createApi();

// The content review page exists only in dev builds: import.meta.env.DEV is false in production, so the
// bundler drops this branch and the page never ships.
const ReviewPage = import.meta.env.DEV
  ? lazy(() => import("./review/ReviewPage").then((m) => ({ default: m.ReviewPage })))
  : null;
const reviewing = ReviewPage !== null && location.hash === "#/review";

function Game() {
  const [hash, setHash] = useState(window.location.hash);
  const [initialLifeId, setInitialLifeId] = useState<string>();
  useEffect(() => {
    const change = () => setHash(window.location.hash);
    window.addEventListener("hashchange", change);
    return () => window.removeEventListener("hashchange", change);
  }, []);
  const shared = /^#\/kiem\/([^/]+)$/.exec(hash)?.[1];
  if (shared) {
    return <SharedLife api={api} id={shared} onPlay={(id) => {
      setInitialLifeId(id);
      window.location.hash = "";
    }} />;
  }
  return <App api={api} features={api} initialLifeId={initialLifeId} />;
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {reviewing && ReviewPage ? (
        <Suspense>
          <ReviewPage />
        </Suspense>
      ) : (
        <Game />
      )}
    </QueryClientProvider>
  </StrictMode>,
);
