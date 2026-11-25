import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { ReviewPage, type ReviewApi, type ReviewCard } from "./ReviewPage";

afterEach(cleanup);

const card = (key: string, extra: Partial<ReviewCard> = {}): ReviewCard => ({
  key, kind: "event", file: "events/a.yml", title: `Thẻ ${key}`, status: "draft", sensitive: false,
  brief: "", bucket: "unbucketed", text: `title: Thẻ ${key}\ntext: Nội dung của ${key}.\n`,
  body: {
    title: `Thẻ ${key}`, text: `Nội dung của ${key}.`,
    choices: [{ id: "take", label: "Nhận phong bì", outcomes: [
      { weight: 3, text: "Túi bạn nặng thêm.", effects: { wealth: 4, heat: 3 } },
      { weight: 1, bad: true, text: "Bị báo lên trên.", odds: [{ when: "heat >= 40", mult: 2, why: "bạn đã bị để ý" }] },
    ] }],
  },
  ...extra,
});

test("lays a card out, filters, approves and flags", async () => {
  let cards = [card("a"), card("b", { sensitive: true }), card("c", { status: "reviewed" })];
  const calls: string[] = [];
  const api: ReviewApi = {
    list: async () => cards,
    decide: async (key, action, note) => {
      calls.push(`${key}:${action}:${note}`);
      cards = cards.map((c) => (c.key === key ? { ...c, status: action === "approve" ? "reviewed" : "draft" } : c));
      return cards.find((c) => c.key === key)!;
    },
  };
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ReviewPage api={api} />
    </QueryClientProvider>,
  );

  // Drafts by default; the first draft is open, laid out like a game card.
  expect(await screen.findByText("2 / 3 thẻ")).toBeTruthy();
  expect(screen.getByText(/1\/3 thẻ đã duyệt/)).toBeTruthy();
  // One group of 3: the sensitive card b plus a 20% sample (1 card, already met by the reviewed c).
  fireEvent.click(screen.getByText(/Mẫu 20%/));
  expect(screen.getByText("1 / 3 thẻ")).toBeTruthy();
  fireEvent.click(screen.getByText(/bỏ lọc/));
  expect(screen.getByText("Nội dung của a.")).toBeTruthy();
  expect(screen.getByText("▸ Nhận phong bì")).toBeTruthy();
  expect(screen.getByText("75%")).toBeTruthy();
  expect(screen.getByText(/Hiềm nghi/)).toBeTruthy(); // effects use the in-game stat names
  expect(screen.getByText(/Vì bạn đã bị để ý/)).toBeTruthy();

  fireEvent.click(screen.getByLabelText("Nhạy cảm"));
  expect(screen.getByText("1 / 3 thẻ")).toBeTruthy();
  fireEvent.click(screen.getByLabelText("Nhạy cảm"));

  expect((screen.getByText("Gắn cờ") as HTMLButtonElement).disabled).toBe(true); // a flag needs a note
  fireEvent.change(screen.getByLabelText("Ghi chú"), { target: { value: "Sai năm" } });
  fireEvent.click(screen.getByText("Gắn cờ"));
  fireEvent.click(await screen.findByText("Thẻ a"));
  fireEvent.click(screen.getByText("Duyệt"));

  expect(await screen.findByText("1 / 3 thẻ")).toBeTruthy(); // a is reviewed now, so the draft filter hides it
  expect(calls).toEqual(["a:flag:Sai năm", "a:approve:"]);
});
