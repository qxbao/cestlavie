import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { ReviewPage, type ReviewApi, type ReviewCard } from "./ReviewPage";

afterEach(cleanup);

const card = (key: string, extra: Partial<ReviewCard> = {}): ReviewCard => ({
  key, kind: "event", file: "events/a.yml", title: `Thẻ ${key}`, status: "draft", sensitive: false,
  brief: "", bucket: "unbucketed", text: `title: Thẻ ${key}\ntext: Nội dung của ${key}.\n`, ...extra,
});

test("lists, filters, shows, approves and flags cards", async () => {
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

  expect(await screen.findByText("3 of 3 cards")).toBeTruthy();
  fireEvent.click(screen.getByLabelText("sensitive only"));
  expect(screen.getByText("1 of 3 cards")).toBeTruthy();
  fireEvent.click(screen.getByLabelText("sensitive only"));
  fireEvent.change(screen.getByLabelText("Status"), { target: { value: "reviewed" } });
  expect(screen.getByText("1 of 3 cards")).toBeTruthy();
  fireEvent.change(screen.getByLabelText("Status"), { target: { value: "draft" } });

  fireEvent.click(screen.getByText(/^a — /));
  expect(screen.getByText(/Nội dung của a\./)).toBeTruthy();
  expect((screen.getByText("Flag") as HTMLButtonElement).disabled).toBe(true); // a flag needs a note
  fireEvent.change(screen.getByLabelText("note"), { target: { value: "Sai năm" } });
  fireEvent.click(screen.getByText("Flag"));
  fireEvent.click(await screen.findByText(/^a — /));
  fireEvent.click(screen.getByText("Approve"));

  expect(await screen.findByText("1 of 3 cards")).toBeTruthy(); // a is reviewed now, so the draft filter hides it
  expect(calls).toEqual(["a:flag:Sai năm", "a:approve:"]);
});
