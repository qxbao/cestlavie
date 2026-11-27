// Loại đầu vào: xác nhận màn hình lần đầu trên thiết bị chưa từng chơi

import { act, fireEvent, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { vi as labels } from "./i18n";

test("acknowledging the first-run screen transfers focus to the home page", async () => {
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
    const acknowledge = screen.getByRole("button", { name: labels.welcome.acknowledge });
    acknowledge.focus();
    fireEvent.click(acknowledge);
    await screen.findByRole("button", { name: labels.welcome.open });
    const home = screen.getByRole("main");
    const heading = screen.getByRole("heading", { level: 1 });
    const active = document.activeElement;
    expect(home.contains(active)).toBe(true);
    expect(active === heading || active?.matches("button:not([disabled]), input:not([disabled]), select:not([disabled]), a[href]"))
      .toBe(true);
  } finally {
    vi.unstubAllGlobals();
    root.remove();
    localStorage.clear();
  }
});
