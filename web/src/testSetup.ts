// Shared test setup. `make check` runs the web tests beside the Go tests, and a CI runner has few cores, so the
// default timeouts (5 s per test, 1 s per findBy/waitFor) are too tight there; these are generous but still finite.
import { configure } from "@testing-library/react";

configure({ asyncUtilTimeout: 5_000 });

// jsdom has no scrolling; App scrolls each new screen to its top.
window.scrollTo = () => {};
