import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { App } from "./App";
import type { Api } from "./api";
import { MS_PER_YEAR } from "./useLifeRun";

afterEach(cleanup);

const stats = { health: 70, happiness: 50, relations: 50, knowledge: 20, wealth: 10, power: 0, renown: 0, heat: 0, underworld: 0 };
const skills = { scholarship: 5, commerce: 5, combat: 5, craft: 5, persuasion: 5, deception: 5, stealth: 5, spirituality: 5 };
const pursuits = [
  { id: "daily", name: "Sống thường nhật", minAge: 0, maxAge: 120, available: true },
  { id: "trade", name: "Buôn bán", minAge: 0, maxAge: 75, available: true },
];
const mother = { id: 1, name: "Lan", role: "mother", age: 25, alive: true, attachment: 80, loyalty: 80 };
const legacy = { wealth: 40, power: 10, longevity: 5, happiness: 55, lineage: 0, historicalMark: 12 };
const view = (decisionNo: number, year: number, age: number, extra: object = {}) => ({
  lifeId: "L1", birthYear: 1900, year, age, stats, status: 1, decisionNo, contentVersion: "v",
  skills, pursuitMain: "daily", pursuitSecondary: "", pursuits, figures: [mother], deeds: [], ...extra,
});
const y = (year: number, extra: object = {}) => ({
  year, age: year - 1900, entries: [], stats, skills, figures: [], openPursuits: ["daily", "trade"], ...extra,
});
const card = {
  eventId: "d", title: "Ngã rẽ", text: "Chọn đi.",
  choices: [{ id: "a", label: "Đi học", risk: "high" }],
};

// Fake server: segment 1 stops at a decision card, segment 2 ends in death.
const fake = {
  startLife: async () => ({ life: view(0, 1900, 0) }),
  advance: async ({ lifeId: _ }: { lifeId: string }) => {
    void _;
    return fake.step === 0
      ? {
          life: view(0, 1902, 2),
          years: [
            y(1900, { entries: [{ text: "Bạn chào đời." }], figures: [mother], openPursuits: ["daily"] }),
            y(1901, { entries: [{ text: "Bạn nhặt được tiền.", explanation: "Vì vận may." }] }),
            y(1902, { decision: card }),
          ],
        }
      : {
          life: view(1, 1903, 3, { status: 2, legacy }),
          years: [y(1903, { died: true, entries: [{ text: "Bạn đã qua đời." }] })],
        };
  },
  setPursuit: async (req: { atYear: number; main: string }) => {
    fake.pursuitCalls.push(req);
    return { life: view(1, 1902, 2, { pursuitMain: req.main }), years: [y(1901), y(1902, { decision: card })] };
  },
  choose: async () => {
    fake.step = 1;
    return { life: view(2, 1903, 3), outcome: [{ text: "Bạn đi học.", explanation: "Vì học lực vững vàng." }] };
  },
  step: 0,
  pursuitCalls: [] as { atYear: number; main: string }[],
} as unknown as Api & { step: number; pursuitCalls: { atYear: number; main: string }[] };

test("the clock runs at 15 s per year, the Pursuit changes while it runs, a card shows its risk and the death screen shows the Legacy", async () => {
  expect(MS_PER_YEAR).toBe(15_000);
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
      <App api={fake} msPerYear={150} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByText("Bắt đầu Kiếp"));

  // The clock is running (no card yet): the roster shows. The picker follows the displayed year:
  // trade is closed in 1900, and the explanation of an automatic outcome shows in the feed.
  expect(await screen.findByText("Bạn chào đời.")).toBeTruthy();
  expect(screen.getByText("Lan")).toBeTruthy();
  expect(screen.queryByRole("region", { name: "Thẻ quyết định" })).toBeNull();
  expect((screen.getAllByRole("option", { name: "Buôn bán" })[0] as HTMLOptionElement).disabled).toBe(true);
  expect(await screen.findByText("Vì vận may.")).toBeTruthy();
  expect((screen.getAllByRole("option", { name: "Buôn bán" })[0] as HTMLOptionElement).disabled).toBe(false);
  fireEvent.change(screen.getByLabelText("Chính"), { target: { value: "trade" } });

  // The clock runs to the decision card and stops: the card shows with its risk label.
  expect(await screen.findByRole("region", { name: "Thẻ quyết định" })).toBeTruthy();
  expect(fake.pursuitCalls).toEqual([expect.objectContaining({ main: "trade", atYear: 1901 })]);
  expect(screen.getByText("Rủi ro cao")).toBeTruthy();
  expect(screen.queryByText("Kiếp đã kết thúc")).toBeNull();

  fireEvent.click(screen.getByText("Đi học"));
  expect(await screen.findByText("Vì học lực vững vàng.")).toBeTruthy();
  expect(await screen.findByText("Kiếp đã kết thúc")).toBeTruthy();
  expect(screen.getByRole("region", { name: "Di sản" })).toBeTruthy();
  expect(screen.getByText("Dấu ấn lịch sử")).toBeTruthy();
});
