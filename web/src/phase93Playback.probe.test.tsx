// Loại đầu vào: phím 1, phím 2, phím 3, phím 4, tự động dừng ở màn hình chết, dừng ở màn hình chết bằng phím, dừng ở màn hình chết bằng chạm, Đại kiếp sau khi tam giới sụp đổ trong Kiếp, ghi chú lịch sử gửi thưa, mở lại giữa quãng năm đã xem

import { create } from "@bufbuild/protobuf";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";
import {
  AdvanceResponseSchema, ChoiceOptionSchema, ChooseResponseSchema, DecisionSchema,
  GetLifeResponseSchema, LifeStatus, LifeViewSchema, PictureSchema, RealmViewSchema, YearSchema,
} from "./gen/cestlavie/v1/life_pb";
import { vi as labels } from "./i18n";

const lifeId = "b061c968-e1f7-490b-9f4b-9fe71c5e6002";
const life = create(LifeViewSchema, {
  lifeId, stage: "life", status: LifeStatus.RUNNING, year: 1954, birthYear: 1954,
  territory: "usa", territoryName: "Hoa Kỳ", livesLived: 1, birthLifeExpectancy: 68,
});
const decision = create(DecisionSchema, {
  eventId: "market_day",
  title: "Một buổi chợ",
  text: "Ngoài chợ đang thiếu người khuân hàng.",
  choices: [
    { id: "help", label: "Nhận khuân hàng" },
    { id: "leave", label: "Trở về nhà" },
    { id: "watch", label: "Đứng xem" },
    { id: "buy", label: "Ghé mua rau" },
  ],
});

beforeEach(() => {
  vi.useFakeTimers();
  if (!window.matchMedia) {
    vi.stubGlobal("matchMedia", () => Object.assign(new EventTarget(), { matches: false }));
  }
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

async function tick(ms: number) {
  await act(() => vi.advanceTimersByTimeAsync(ms));
}

async function settle() {
  for (let step = 0; step < 5; step++) await tick(5);
}

async function play(routes: Pick<Api, "getLife" | "advance"> & Partial<Pick<Api, "choose">>) {
  const client = new QueryClient({ defaultOptions: {
    queries: { retry: false }, mutations: { retry: false },
  } });
  render(<QueryClientProvider client={client}>
    <App api={routes as Api} initialLifeId={lifeId} msPerYear={500} />
  </QueryClientProvider>);
  await settle();
}

const getLife = async () => create(GetLifeResponseSchema, { life });

test.each(["1", "2", "3", "4"])("focus after skipping to a decision, key %s", async (key) => {
  const selected = decision.choices[Number(key) - 1]!;
  const choose = vi.fn<Api["choose"]>(async () =>
    create(ChooseResponseSchema, { life: { ...life, decisionNo: 1 } }));
  await play({
    getLife,
    advance: async () => create(AdvanceResponseSchema, {
      life: { ...life, year: 1974 },
      years: [
        { year: 1973, age: 19, entries: [{ text: "Mùa mưa kéo dài." }] },
        { year: 1974, age: 20, decision },
      ],
    }),
    choose,
  });
  const skip = screen.getByRole("button", { name: labels.controls.nextDecision });
  expect(skip).toHaveProperty("disabled", false);
  skip.focus();
  fireEvent.click(skip);
  await settle();
  const heading = screen.getByRole("heading", { name: decision.title });
  const firstChoice = screen.getByRole("button", { name: decision.choices[0]!.label });
  const focused = document.activeElement;
  const cardFocused = focused?.matches("section, article, [role=region]") &&
    focused.contains(heading) && focused.contains(firstChoice);
  expect(focused === heading || focused === firstChoice || cardFocused).toBe(true);
  fireEvent.keyDown(focused!, { key });
  await settle();
  expect(choose).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ lifeId, choiceId: selected.id }));
});

const judgment = create(DecisionSchema, {
  eventId: "judgment", title: "Phán xét", text: "Bạn đứng trước điện.",
  choices: [{ id: "continue", label: "Bước qua cửa điện" }],
});
const judged = create(LifeViewSchema, {
  ...life, stage: "judgment", status: LifeStatus.DEAD, age: 70, year: 2024, pending: judgment,
});
const realm = create(RealmViewSchema, { id: "shadow", name: "Cõi Âm", cosmology: "underworld" });
const inAfterlife = create(LifeViewSchema, {
  ...judged, stage: "afterlife", decisionNo: 1, year: 0, realm, pending: undefined,
});
const afterlifeLine = "Một ngọn đèn hiện ra bên đường.";

async function dieInAuto() {
  const choose = vi.fn<Api["choose"]>(async () =>
    create(ChooseResponseSchema, { life: inAfterlife }));
  await play({
    getLife,
    advance: async ({ decisionNo }) => decisionNo === 0
      ? create(AdvanceResponseSchema, {
        life: judged,
        years: [{ year: 2024, age: 70, died: true }],
      })
      : create(AdvanceResponseSchema, {
        life: { ...inAfterlife, year: 1 },
        years: [{ year: 1, realmId: realm.id, entries: [{ text: afterlifeLine }] }],
      }),
    choose,
  });
  fireEvent.click(screen.getByRole("button", { name: labels.controls.auto }));
  await tick(500);
  await settle();
  screen.getByRole("button", { name: labels.afterlife.toJudgment });
  expect(choose).not.toHaveBeenCalled();
  return choose;
}

test("auto mode stops at the death screen and never acknowledges it", async () => {
  const choose = await dieInAuto();
  await tick(5_000);
  screen.getByRole("button", { name: labels.afterlife.toJudgment });
  expect(choose).not.toHaveBeenCalled();
});

test.each([
  { kind: "key", interrupt: (target: HTMLElement) => fireEvent.keyDown(target, { key: "q" }) },
  { kind: "tap", interrupt: (target: HTMLElement) => {
    fireEvent.pointerDown(target, { pointerType: "touch", isPrimary: true });
    fireEvent.touchStart(target);
    fireEvent.touchEnd(target);
    fireEvent.click(target);
  } },
])("auto mode stops on a $kind at the death summary", async ({ interrupt }) => {
  const choose = await dieInAuto();
  interrupt(screen.getByRole("heading", { level: 1 }));
  await tick(2_500);
  const continueManually = screen.getByRole("button", { name: labels.afterlife.toJudgment });
  fireEvent.click(continueManually);
  await settle();
  screen.getByRole("heading", { name: judgment.title });
  await tick(2_500);
  expect(choose).not.toHaveBeenCalled();
  screen.getByRole("button", { name: labels.controls.auto });
});

test("the new Kalpa after the mortal-world collapse has a Vietnamese scene description", async () => {
  const kalpa = create(LifeViewSchema, {
    ...judged, stage: "kalpa", kalpa: 2,
    pending: create(DecisionSchema, {
      eventId: "kalpa", title: "Đại kiếp", text: "Một vòng trời đất lại mở ra.",
      picture: create(PictureSchema, { kind: "afterlife" }),
      choices: [create(ChoiceOptionSchema, { id: "continue", label: "Bước vào Kiếp mới" })],
    }),
  });
  await play({
    getLife: async () => create(GetLifeResponseSchema, { life: kalpa }),
    advance: async () => create(AdvanceResponseSchema, { life: kalpa }),
  });
  screen.getByRole("heading", { name: "Đại kiếp" });
  const picture = screen.getByRole("img", {
    description: (text) => text !== labels.scene.untagged && text !== labels.scene.collapse &&
      /[ăâđêôơưàáảãạèéẻẽẹìíỉĩịòóỏõọùúủũụỳýỷỹỵ]/iu.test(text),
  });
  expect(picture).toBeTruthy();
});

test("sparse History Notes remain visible after later years are revealed", async () => {
  const note = "Năm 1954, Tòa án Tối cao phán quyết về việc phân biệt học sinh theo chủng tộc.";
  const source = "National Archives, Brown v. Board of Education.";
  await play({
    getLife,
    advance: async () => create(AdvanceResponseSchema, {
      life: { ...life, year: 1955 },
      years: [
        create(YearSchema, {
          year: 1954, entries: [{ text: "Bạn chào đời." }],
          residence: { territory: "usa", historyNotes: [{ id: "history-usa-1945-1975-02", text: note, source }] },
        }),
        create(YearSchema, { year: 1955, age: 1, entries: [{ text: "Bạn tập đi." }] }),
      ],
    }),
  });
  await tick(500);
  await tick(500);
  screen.getByText("Bạn tập đi.");
  expect(screen.queryByText(note)).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Tùy chọn khác" }));
  fireEvent.click(screen.getByRole("button", { name: labels.sidePanels.historyNotes }));
  expect(screen.getAllByText(note)).toHaveLength(1);
  expect(screen.getAllByText((text) => text.includes(source))).toHaveLength(1);
});

test("a reopened Soul resumes at the year this tab last showed, not at its last answer", async () => {
  // The server replays only to the last answer; this tab had watched on to 1956.
  localStorage.setItem(`cestlavie.shown.${lifeId}`, JSON.stringify({ lifeNo: 1, decisionNo: 0, afterlife: false, year: 1956 }));
  try {
    await play({
      getLife,
      advance: async () => create(AdvanceResponseSchema, {
        life: { ...life, year: 1957 },
        years: [
          create(YearSchema, { year: 1954, entries: [{ text: "Bạn chào đời." }] }),
          create(YearSchema, { year: 1955, age: 1, entries: [{ text: "Bạn tập đi." }] }),
          create(YearSchema, { year: 1956, age: 2, entries: [{ text: "Bạn tập nói." }] }),
          create(YearSchema, { year: 1957, age: 3, entries: [{ text: "Bạn đi nhà trẻ." }] }),
        ],
      }),
    });
    // The watched years are in the ledger at once; 1956 plays again from its start, 1957 is still ahead.
    screen.getByText("Bạn chào đời.");
    screen.getByText("Bạn tập đi.");
    expect(screen.queryByText("Bạn đi nhà trẻ.")).toBeNull();
    await tick(500);
    screen.getByText("Bạn tập nói.");
  } finally {
    localStorage.clear();
  }
});
