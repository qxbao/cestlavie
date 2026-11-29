// Shared test setup. `make check` runs the web tests beside the Go tests, and a CI runner has few cores, so the
// default timeouts (5 s per test, 1 s per findBy/waitFor) are too tight there; these are generous but still finite.
import { configure } from "@testing-library/react";
import { beforeEach } from "vitest";

configure({ asyncUtilTimeout: 5_000 });

// jsdom has no scrolling; App scrolls each new screen to its top.
window.scrollTo = () => {};

// A tab remembers the year it last showed of each Soul (useLifeRun); tests that reuse a Life id must not inherit it.
beforeEach(() => {
  try {
    for (const key of Object.keys(localStorage)) if (key.startsWith("cestlavie.shown.")) localStorage.removeItem(key);
  } catch {
    // No storage in this environment.
  }
});
