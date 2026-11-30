// Loại đầu vào: bỏ qua phát từng năm trong Kiếp, bỏ qua phát từng năm trong Hậu kiếp qua nhiều lượt tải, tự động chọn thẻ nhiều lựa chọn với khoản chi khả dụng, tự động chọn thẻ một lựa chọn ở Hậu kiếp, thoát tự động bằng phím, thoát tự động bằng chạm, phím tắt khi chơi

import { create } from "@bufbuild/protobuf";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";
import {
  AdvanceResponseSchema, ChooseResponseSchema, DecisionSchema, GetLifeResponseSchema,
  LifeStatus, LifeViewSchema, YearSchema,
} from "./gen/cestlavie/v1/life_pb";
import { vi as labels } from "./i18n";
import { play } from "./play/strings";

const soulId = "b061c968-e1f7-490b-9f4b-9fe71c5e6002";
const autoLabel = /Tự động chọn\s*(?:…|\.{3})/i;
const skipControl = /quyết định|lựa chọn|(?:đến|tới|qua) thẻ|thẻ (?:kế tiếp|tiếp theo)/i;

const realm = {
  id: "shadow", name: "Cõi Âm", cosmology: "underworld",
  stats: [{ id: "essence", name: "Hồn lực", value: 70 }],
};
const life = {
  stage: "life",
  startYear: 1920,
  lines: ["Bạn học cách nhóm bếp.", "Mùa mưa kéo dài hơn mọi năm.", "Chợ họp sớm hơn thường lệ."],
  card: create(DecisionSchema, {
    eventId: "market_day", title: "Một buổi chợ", text: "Ngoài chợ đang thiếu người khuân hàng.",
    choices: [{ id: "help", label: "Nhận khuân hàng" }, { id: "leave", label: "Trở về nhà" }],
  }),
};
const afterlife = {
  stage: "afterlife",
  startYear: 1,
  lines: ["Sương phủ kín lối đi.", "Bạn nghe tiếng chuông từ xa.", "Một ngọn đèn hiện ra bên đường."],
  card: create(DecisionSchema, {
    eventId: "quest:deliver_letter", scene: "quest", title: "Lá thư thất lạc",
    text: "Có người vẫn đang chờ lá thư này.", choices: [{ id: "deliver", label: "Đem thư đến nơi" }],
  }),
};

function fakeServer(scenario: typeof life, decisionsOnly = false, split = false) {
  const inRealm = scenario.stage === "afterlife";
  const view = (year: number, decisionNo = 0) => create(LifeViewSchema, {
    lifeId: soulId, stage: scenario.stage, year, birthYear: 1900,
    age: inRealm ? year : year - 1900, status: inRealm ? LifeStatus.DEAD : LifeStatus.RUNNING,
    contentVersion: "probe", decisionNo, realm: inRealm ? realm : undefined,
  });
  const years = scenario.lines.map((text, index) => {
    const year = scenario.startYear + index;
    return create(YearSchema, {
      year, age: inRealm ? year : year - 1900, entries: [{ text }],
      realmId: inRealm ? realm.id : "", realmStats: inRealm ? { essence: 70 } : {},
      decision: index === scenario.lines.length - 1 ? scenario.card : undefined,
      money: inRealm ? undefined : {
        year, currencyId: "piastre", currencyUnit: "đồng", incomeRank: 40,
        netWorth: { nominal: 60, real: 240 }, yearlyIncome: { nominal: 120, real: 480 },
      },
      investments: inRealm ? undefined : {
        options: [{
          id: "bicycle", choiceId: `invest:${year}:asset:bicycle`, kind: "asset",
          title: "Xe đạp", price: { nominal: 15, real: 60 }, affordable: true,
        }],
      },
    });
  });
  const pages = decisionsOnly ? [years.slice(-1)] : split ? [years.slice(0, 2), years.slice(2)] : [years];
  const outcome = "Bạn ghi nhớ chuyện vừa qua.";
  let current = view(decisionsOnly ? years.at(-1)!.year - 1 : scenario.startYear - 1);
  const routes = {
    getLife: async () => create(GetLifeResponseSchema, { life: current }),
    advance: async () => {
      const page = pages.shift() ?? [];
      current = view(page.at(-1)?.year ?? current.year, current.decisionNo);
      return create(AdvanceResponseSchema, { life: current, years: page });
    },
    choose: vi.fn(async (request: Parameters<Api["choose"]>[0]) => {
      if (request.lifeId !== soulId || request.decisionNo !== current.decisionNo ||
          !scenario.card.choices.some((choice) => choice.id === request.choiceId)) {
        throw new Error("Unexpected choice submitted to the server");
      }
      current = view(current.year, current.decisionNo + 1);
      return create(ChooseResponseSchema, { life: current, outcome: [{ text: outcome }] });
    }),
  } satisfies Pick<Api, "getLife" | "advance" | "choose">;
  return { api: routes as unknown as Api, choose: routes.choose, outcome };
}

beforeEach(() => {
  vi.useFakeTimers();
  if (!window.matchMedia) {
    vi.stubGlobal("matchMedia", (media: string) => Object.assign(new EventTarget(), {
      media, matches: false, addListener: () => {}, removeListener: () => {},
    }));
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

async function open(api: Api, msPerYear: number) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  render(<QueryClientProvider client={client}><App api={api} initialLifeId={soulId} msPerYear={msPerYear} /></QueryClientProvider>);
  // Let mocked RPCs and React Query notifications settle before advancing playback.
  await tick(1);
  await tick(1);
  await tick(1);
}

async function openAuto(scenario: typeof life) {
  const server = fakeServer(scenario, true);
  await open(server.api, 500);
  await tick(500);
  screen.getByRole("heading", { name: scenario.card.title });
  const control = { name: /tự động/i };
  fireEvent.click(screen.queryByRole("switch", control) ?? screen.getByRole("button", control));
  await tick(1);
  const notice = screen.getByText(autoLabel);
  expect(notice.closest("[hidden]")).toBeNull();
  expect(getComputedStyle(notice).display).not.toBe("none");
  expect(getComputedStyle(notice).visibility).not.toBe("hidden");
  return server;
}

describe("Phase 8-1 playback controls", () => {
  test.each([
    { name: "bỏ qua phát từng năm trong Kiếp", scenario: life, split: false },
    { name: "bỏ qua phát từng năm trong Hậu kiếp qua nhiều lượt tải", scenario: afterlife, split: true },
  ])("$name", async ({ scenario, split }) => {
    const { api, choose } = fakeServer(scenario, false, split);
    await open(api, 60_000);
    if (!split) {
      await tick(60_000);
      expect(screen.getByText(scenario.lines[0]!)).toBeTruthy();
    }
    expect(screen.queryByRole("heading", { name: scenario.card.title })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: skipControl }));
    await tick(5);
    await tick(5);
    await tick(5);
    const entries = scenario.lines.map((line) => screen.getByText(line));
    for (const [index, entry] of entries.slice(1).entries()) {
      expect(entry.compareDocumentPosition(entries[index]!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
    expect(screen.getByRole("heading", { name: scenario.card.title })).toBeTruthy();
    for (const choice of scenario.card.choices) expect(screen.getByRole("button", { name: choice.label })).toBeTruthy();
    expect(choose).not.toHaveBeenCalled();
  });

  test.each([
    { name: "tự động chọn thẻ nhiều lựa chọn với khoản chi khả dụng", scenario: life },
    { name: "tự động chọn thẻ một lựa chọn ở Hậu kiếp", scenario: afterlife },
  ])("$name", async ({ scenario }) => {
    const { choose, outcome } = await openAuto(scenario);
    await tick(1_500);
    expect(screen.getByText(autoLabel)).toBeTruthy();
    expect(screen.queryByRole("dialog", { name: labels.money.spend })).toBeNull();
    expect(choose).not.toHaveBeenCalled();

    await tick(1_000);
    expect(choose).toHaveBeenCalledTimes(1);
    const [request] = choose.mock.calls[0]!;
    expect(request).toMatchObject({ lifeId: soulId, decisionNo: 0 });
    expect(scenario.card.choices.map(({ id }) => id)).toContain(request.choiceId);
    expect(screen.getByText(outcome)).toBeTruthy();
    expect(screen.queryByRole("dialog", { name: labels.money.spend })).toBeNull();
  });

  test.each([
    { name: "thoát tự động bằng phím", interrupt: () => fireEvent.keyDown(document.activeElement ?? document.body, { key: "q" }) },
    { name: "thoát tự động bằng chạm", interrupt: (target: HTMLElement) => {
      fireEvent.pointerDown(target, { pointerType: "touch", isPrimary: true });
      fireEvent.touchStart(target);
      fireEvent.pointerUp(target, { pointerType: "touch", isPrimary: true });
      fireEvent.touchEnd(target);
      fireEvent.click(target);
    } },
  ])("$name", async ({ interrupt }) => {
    const { choose } = await openAuto(life);
    await tick(700);
    interrupt(screen.getByRole("heading", { name: life.card.title }));
    await tick(3_000);
    expect(screen.queryByText(autoLabel)).toBeNull();
    expect(choose).not.toHaveBeenCalled();

    const manual = life.card.choices[0]!;
    fireEvent.click(screen.getByRole("button", { name: manual.label }));
    await tick(5);
    expect(choose).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({
      lifeId: soulId, decisionNo: 0, choiceId: manual.id,
    }));
  });

  test("tạm dừng giữa năm: thanh năm đứng yên rồi chạy tiếp, dòng của năm hiện đúng lúc", async () => {
    const { api } = fakeServer(life);
    await open(api, 1_000);
    const line = life.lines[0]!; // a year with one line reveals it at half of the year
    const bar = () => Number.parseFloat((document.querySelector(".year-fill") as HTMLElement).style.transform.replace("scaleX(", ""));
    await tick(300);
    expect(screen.queryByText(line)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Tạm dừng" }));
    await tick(5_000);
    expect(bar()).toBeGreaterThan(0.25);
    expect(bar()).toBeLessThan(0.35);
    expect(screen.queryByText(line)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Tiếp tục" }));
    await tick(250); // 300 ms before the pause + 250 ms after reaches 500 ms; a reset would need 500 ms more
    expect(screen.getByText(line)).toBeTruthy();
    expect(bar()).toBeGreaterThan(0.5);
  });

  test("mở bảng Đổi hướng đi: năm đứng yên cho tới khi đóng bảng", async () => {
    const { api } = fakeServer(life);
    await open(api, 1_000);
    const line = life.lines[0]!; // shown at half of the first year
    await tick(300);
    fireEvent.click(screen.getAllByRole("button", { name: play.pursuit.change })[0]!);
    await tick(5_000);
    expect(screen.queryByText(line)).toBeNull();
    fireEvent.click(within(screen.getByRole("dialog", { name: play.pursuit.dialogTitle })).getByRole("button", { name: play.pursuit.close }));
    await tick(250);
    expect(screen.getByText(line)).toBeTruthy();
  });

  test("phím tắt: Space tạm dừng rồi chạy tiếp, + và − đổi tốc độ, N tới thẻ quyết định", async () => {
    const { api } = fakeServer(life);
    await open(api, 1_000);
    const press = (key: string) => fireEvent.keyDown(document.body, { key });
    press(" ");
    expect(screen.getByRole("button", { name: "Tiếp tục" })).toBeTruthy();
    press(" ");
    expect(screen.getByRole("button", { name: "Tạm dừng" })).toBeTruthy();
    press("+");
    expect(screen.getByRole("button", { name: "2×" }).getAttribute("aria-pressed")).toBe("true");
    press("-");
    expect(screen.getByRole("button", { name: "1×" }).getAttribute("aria-pressed")).toBe("true");
    press("n");
    await tick(5);
    await tick(5);
    await tick(5);
    expect(screen.getByRole("heading", { name: life.card.title })).toBeTruthy();
  });
});
