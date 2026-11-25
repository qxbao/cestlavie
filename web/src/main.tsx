import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode, Suspense, lazy } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { createApi } from "./api";
import "./styles.css";

const queryClient = new QueryClient();
const api = createApi();

// The content review page exists only in dev builds: import.meta.env.DEV is false in production, so the
// bundler drops this branch and the page never ships.
const ReviewPage = import.meta.env.DEV
  ? lazy(() => import("./review/ReviewPage").then((m) => ({ default: m.ReviewPage })))
  : null;
const reviewing = ReviewPage !== null && location.hash === "#/review";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {reviewing && ReviewPage ? (
        <Suspense>
          <ReviewPage />
        </Suspense>
      ) : (
        <App api={api} />
      )}
    </QueryClientProvider>
  </StrictMode>,
);
