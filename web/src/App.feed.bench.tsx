import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";

const stats = { health: 70, happiness: 50, relations: 50, knowledge: 20 };
const money = {
  currencyUnit: "đồng",
  netWorth: { nominal: 800, real: 2_400 },
  yearlyIncome: { nominal: 300, real: 900 },
  incomeRank: 50,
  savings: { nominal: 800, real: 2_400 },
};
const years = Array.from({ length: 40 }, (_, age) => {
  const year = 1900 + age;
  const entries = Array.from({ length: 25 }, (_, index) => ({
    text: `Việc năm ${year}, mục ${index + 1}.`,
    ...(age === 20 && index === 0 ? { conversion: { rate: 10 } } : {}),
  }));
  return { year, age, entries, stats, money: { ...money, year } };
});
const life = {
  lifeId: "L1", stage: "life", birthYear: 1900, year: 1939, age: 39, stats, pursuits: [],
};
const api = {
  startLife: async () => ({ life }),
  advance: async () => ({ life, years }),
} as unknown as Api;

test("feed render wall time", async ({ bench }) => {
  const benchmark = bench("render 1,000 feed entries through App", {
    beforeEach: async () => {
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
      render(
        <QueryClientProvider client={new QueryClient()}>
          <App api={api} msPerYear={1} />
        </QueryClientProvider>,
      );
      fireEvent.click(screen.getByRole("button", { name: "Bắt đầu Kiếp" }));
      await act(() => vi.advanceTimersByTimeAsync(0));
    },
    afterEach: () => {
      cleanup();
      vi.useRealTimers();
    },
  }, () => {
    const start = performance.now();
    for (let index = 0; index < years.length; index++) {
      act(() => vi.advanceTimersByTime(1));
    }
    const overriddenDuration = performance.now() - start;
    if (!screen.getByRole("list", { name: "Dòng năm" }).textContent?.includes("Việc năm 1939, mục 25.")) {
      throw new Error("The clock did not render the full fixture");
    }
    return { overriddenDuration };
  });
  const result = await benchmark.run({ iterations: 7, time: 0, warmupIterations: 3, warmupTime: 0 });
  console.log(`Median render wall time: ${result.latency.p50.toFixed(2)} ms`);
});
