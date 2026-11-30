// Loại đầu vào: nhịp đồng hồ mặc định 1× (~15 giây mỗi năm), bộ chọn Hướng đi (Pursuit) khi đồng hồ đang chạy
//
// Black-box probe for phase 3a through the public App component with a fake Api. Unknown RPCs
// (e.g. the one that changes the Pursuit) are answered by a Proxy, so the probe does not
// assume their names or shapes.
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";

beforeEach(() => vi.useFakeTimers());
afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

const stats = { health: 70, happiness: 50, relations: 50, knowledge: 20 };
const pursuits = [
  { id: "study", name: "Học hành", label: "Học hành", available: true },
  { id: "trade", name: "Buôn bán", label: "Buôn bán", available: true },
];
// The header shows the Life's current year; keep it at the birth year so only the feed shows later years.
const view = { lifeId: "L1", birthYear: 1900, year: 1900, age: 0, stats, status: 1, decisionNo: 0, contentVersion: "v",
  pursuits, availablePursuits: pursuits };
const years = Array.from({ length: 60 }, (_, i) => ({ year: 1900 + i, age: i, entries: [], stats }));

function fakeApi() {
  const calls: string[] = [];
  const base: Record<string, unknown> = {
    startLife: async () => ({ life: view }),
    advance: async () => ({ life: view, years }),
    choose: async () => ({ life: view, outcome: [] }),
  };
  const api = new Proxy(base, {
    get(target, prop: string) {
      if (prop in target) {
        return (...args: unknown[]) => {
          calls.push(prop);
          return (target[prop] as (...a: unknown[]) => unknown)(...args);
        };
      }
      if (prop === "then") return undefined;
      return async () => {
        calls.push(prop);
        return { life: view, pursuits, availablePursuits: pursuits };
      };
    },
  }) as unknown as Api;
  return { api, calls };
}

async function startLife(api: Api) {
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
      <App api={api} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Bắt đầu" }));
  await act(() => vi.advanceTimersByTimeAsync(0));
  fireEvent.click(screen.getByRole("button", { name: "Bắt đầu Kiếp này" }));
  await act(() => vi.advanceTimersByTimeAsync(0));
}

/** Distinct later years (1901…1959) visible on the page: how far the clock has played. */
function yearsShown() {
  const text = document.body.textContent ?? "";
  // The latest year on screen (the HUD always shows the current one; quiet years leave no ledger line).
  return years.slice(1).findLastIndex((y) => text.includes(String(y.year))) + 1;
}

/** Advances the fake clock in small steps so React can schedule each next year's timer. */
async function tick(ms: number) {
  if (ms === 0) {
    await act(() => vi.advanceTimersByTimeAsync(0));
    return;
  }
  for (let t = 0; t < ms; t += 250) await act(() => vi.advanceTimersByTimeAsync(250));
}

describe("Life systems web probe", () => {
  test("nhịp đồng hồ mặc định 1× (~15 giây mỗi năm)", async () => {
    const { api } = fakeApi();
    await startLife(api);
    await tick(60_000);
    // 60 s at ~15 s/year ≈ 4 years; the band allows 10–20 s per year.
    const n = yearsShown();
    expect(n, `years played in 60 s at 1×: ${n}`).toBeGreaterThanOrEqual(2);
    expect(n, `years played in 60 s at 1×: ${n}`).toBeLessThanOrEqual(6);
  });

  test("bộ chọn Hướng đi (Pursuit) khi đồng hồ đang chạy", async () => {
    const { api, calls } = fakeApi();
    await startLife(api);
    await tick(31_000);
    const before = yearsShown();
    expect(before, "the clock must be running").toBeGreaterThan(0);

    const roles = ["combobox", "listbox", "radiogroup", "group", "region", "button", "list", "navigation"] as const;
    const pickers = [
      ...screen.queryAllByLabelText(/Hướng đi/i),
      ...roles.flatMap((role) => screen.queryAllByRole(role, { name: /Hướng đi/i })),
    ];
    expect(pickers.length, "a Pursuit picker labelled 'Hướng đi' must be on screen while the clock runs").toBeGreaterThan(0);
    const usable = pickers.filter((el) => !el.hasAttribute("disabled") && el.getAttribute("aria-disabled") !== "true");
    expect(usable.length, "the Pursuit picker must be usable while the clock runs").toBeGreaterThan(0);

    // Use it if it offers options: a <select> or buttons inside the picker.
    const picker = usable[0]!;
    const select = picker instanceof HTMLSelectElement ? picker : picker.querySelector("select");
    const option = select ? [...select.options].find((o) => o.value && !o.selected && !o.disabled) : undefined;
    const button = picker.tagName === "BUTTON" ? picker : picker.querySelector("button:not([disabled])");
    if (select && option) {
      fireEvent.change(select, { target: { value: option.value } });
    } else if (button) {
      fireEvent.click(button);
      const opt = screen.queryAllByRole("option").concat(screen.queryAllByRole("radio")).find((o) => /Buôn bán/.test(o.textContent ?? ""));
      if (opt) fireEvent.click(opt);
    }
    await tick(0);
    const chosen = calls.some((c) => /pursuit/i.test(c));

    // The open picker holds the clock (the player weighs paths at their own pace, 2026-11-30); closing it lets the
    // clock run on.
    const dialog = screen.queryByRole("dialog", { name: /hướng đi/i });
    if (dialog) {
      await tick(31_000);
      expect(yearsShown(), "the clock must wait while the Pursuit picker is open").toBe(before);
      fireEvent.click(within(dialog).getByRole("button", { name: "Đóng" }));
    }
    await tick(31_000);
    expect(yearsShown(), "the clock must run again once the Pursuit picker is closed").toBeGreaterThan(before);
    if ((select && option) || button) {
      expect(chosen || calls.length > 3, `picking a Pursuit must reach the API (calls: ${calls.join(", ")})`).toBe(true);
    }
  });
});
