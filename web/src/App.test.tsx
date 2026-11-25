import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { App } from "./App";
import type { Api } from "./api";

afterEach(cleanup);

const stats = { health: 70, happiness: 50, relations: 50, knowledge: 20 };
const view = (decisionNo: number, year: number, age: number) =>
  ({ lifeId: "L1", birthYear: 1900, year, age, stats, status: 1, decisionNo, contentVersion: "v" });
const y = (year: number, extra: object = {}) => ({ year, age: year - 1900, entries: [], stats, ...extra });

// Fake server: segment 1 stops at a decision card, segment 2 ends in death.
const fake = {
  startLife: async () => ({ life: view(0, 1900, 0) }),
  advance: async ({ lifeId: _ }: { lifeId: string }) => {
    void _;
    return fake.step === 0
      ? {
          life: view(0, 1902, 2),
          years: [
            y(1900, { entries: [{ text: "Bạn chào đời." }] }),
            y(1901),
            y(1902, { decision: { eventId: "d", title: "Ngã rẽ", text: "Chọn đi.", choices: [{ id: "a", label: "Đi học" }] } }),
          ],
        }
      : { life: { ...view(1, 1903, 3), status: 2 }, years: [y(1903, { died: true, entries: [{ text: "Bạn đã qua đời." }] })] };
  },
  choose: async () => {
    fake.step = 1;
    return { life: view(1, 1903, 3), outcome: [{ text: "Bạn đi học." }] };
  },
  step: 0,
} as unknown as Api & { step: number };

test("plays the year stream, stops at the decision card, then reaches the death screen", async () => {
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
      <App api={fake} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByText("Bắt đầu Kiếp"));
  fireEvent.click(await screen.findByText("16×"));

  // The clock runs to the decision card and stops: the card shows, no death screen yet.
  expect(await screen.findByRole("region", { name: "Thẻ quyết định" })).toBeTruthy();
  expect(screen.getByText("Bạn chào đời.")).toBeTruthy();
  expect(screen.queryByText("Kiếp đã kết thúc")).toBeNull();

  fireEvent.click(screen.getByText("Đi học"));
  expect(await screen.findByText("Kiếp đã kết thúc")).toBeTruthy();
});
