// Loại đầu vào: trang đầu của thiết bị chưa từng chơi, cảnh báo 18+ nằm ngay cạnh nút Đầu thai và không chặn màn hình

import { act, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { vi as labels } from "./i18n";

test("a first visit shows the 18+ note beside the Start button instead of a blocking screen", async () => {
  localStorage.clear();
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
    expect(screen.getByRole("button", { name: "Đầu thai" })).toBeTruthy();
    expect(screen.getByText(/Dành cho người từ 18 tuổi/)).toBeTruthy();
    expect(screen.getByText(labels.welcome.open)).toBeTruthy();
    expect(screen.getByRole("heading", { level: 1, name: "C'est la vie" })).toBeTruthy();
  } finally {
    vi.unstubAllGlobals();
    root.remove();
    localStorage.clear();
  }
});
