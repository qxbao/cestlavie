// Loại đầu vào: trang đầu của thiết bị chưa từng chơi, phần giới thiệu và cảnh báo 18+ tự mở thành một modal

import { act, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { vi as labels } from "./i18n";
import { landingText } from "./landing/strings";

test("a first visit opens the intro and 18+ warning as a modal over the landing", async () => {
  localStorage.clear();
  // The whole app is mounted and never unmounted: a real 250 ms counter on the landing kept scheduling React work
  // after the test environment was torn down ("window is not defined"). Fake intervals never fire here.
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
  const root = document.createElement("div");
  root.id = "root";
  document.body.append(root);
  vi.stubGlobal("matchMedia", () => Object.assign(new EventTarget(), { matches: false }));
  vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
    const url = new URL(input instanceof Request ? input.url : input, window.location.href);
    return url.pathname.endsWith("/session")
      ? Response.json({ signedIn: false, providers: [] })
      : Response.json({ souls: [] });
  });
  try {
    await act(async () => { await import("./main"); });
    expect(screen.getByRole("button", { name: landingText.start })).toBeTruthy();
    expect(screen.getByText(/Tôi đã đủ 18 tuổi/)).toBeTruthy();
    expect(screen.getByText(labels.welcome.open)).toBeTruthy();
    expect(screen.getByRole("heading", { level: 1, name: landingText.title })).toBeTruthy();
  } finally {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    root.remove();
    localStorage.clear();
  }
});
