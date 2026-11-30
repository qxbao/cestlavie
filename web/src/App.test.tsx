import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test, vi as clock } from "vitest";
import axe from "axe-core";
import { App } from "./App";
import { vi } from "./i18n";
import type { Api } from "./api";
import { MS_PER_YEAR } from "./useLifeRun";

afterEach(cleanup);

async function expectAccessible(container: HTMLElement) {
  const { violations } = await axe.run(container, {
    runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
    // jsdom has no layout or paint. Contrast is checked in a browser.
    rules: { "color-contrast": { enabled: false } },
  });
  expect(violations.filter(({ impact }) => impact === "serious" || impact === "critical")
    .map(({ id, nodes }) => ({ id, targets: nodes.map(({ target }) => target) }))).toEqual([]);
}

const stats = { health: 70, happiness: 50, relations: 50, knowledge: 20, wealth: 10, power: 0, renown: 0, heat: 0, underworld: 0, devotion: 20 };
const skills = { scholarship: 5, commerce: 5, combat: 5, craft: 5, persuasion: 5, deception: 5, stealth: 5, spirituality: 5 };
const pursuits = [
  { id: "daily", name: "Sống thường nhật", minAge: 0, maxAge: 120, available: true },
  { id: "trade", name: "Buôn bán", minAge: 0, maxAge: 75, available: true },
];
const realmPursuits = [
  { id: "shadow_wander", name: "Lang thang trong sương", minAge: 0, maxAge: 0, available: true },
  { id: "shadow_gate", name: "Đến Cửa luân hồi", minAge: 0, maxAge: 0, available: true },
];
const shadow = {
  id: "shadow", name: "Cõi Âm", cosmology: "underworld",
  stats: [
    { id: "essence", name: "Hồn lực", value: 70 },
    { id: "memory", name: "Ký ức tiền kiếp", value: 0 },
    { id: "merit", name: "Công đức", value: 30 },
  ],
};
const role = { id: "underworld_service", name: "Quan trường cõi âm", rank: "clerk", rankName: "Âm sai", rankNo: 2, ranks: 3, reigning: false, travel: ["own", "cosmology", "mortal"] };
const quests = [{ id: "fetch_dying", name: "Đón hồn người sắp mất", state: "active", played: ["Lệnh triệu hồn"], current: "Qua ranh giới hai cõi" }];
const crossingCard = {
  eventId: "crossing:sickbed", title: "Bên giường bệnh", scene: "crossing",
  text: "Bạn đứng giữa dương gian vào năm 1921, ở Vương quốc Anh.",
  mortal: { year: 1921, territory: "uk", territoryName: "Vương quốc Anh", polityName: "Vương quốc Liên hiệp Anh và Bắc Ireland", figure: { id: 3, name: "Hà", role: "child", age: 12, alive: true, attachment: 70, loyalty: 80 } },
  choices: [{ id: "watch", label: "Lặng lẽ đứng nhìn", risk: "" }],
};
const mother = { id: 1, name: "Lan", role: "mother", age: 25, alive: true, attachment: 80, loyalty: 80 };
const legacy = { wealth: 40, power: 10, longevity: 5, happiness: 55, lineage: 0, historicalMark: 12 };
const identity = (name: string) => ({ name, sex: "female", temperament: "curious", gifts: ["craft"], nativeName: "", pinyin: "" });
const view = (decisionNo: number, year: number, age: number, extra: object = {}) => ({
  lifeId: "L1", birthYear: 1900, year, age, stats, status: 1, decisionNo, contentVersion: "v", stage: "life",
  birthLifeExpectancy: 38, lifeHappiness: year === 1902 ? [50, 35, 75] : [],
  cohortSurvival: [1, 0.97, 0.91, 0.72, 0.49, 0.21, 0.09, 0],
  skills, pursuitMain: "daily", pursuitSecondary: "", pursuits, figures: [mother], deeds: [], imprints: [], ...extra,
});
const y = (year: number, extra: object = {}) => ({
  year, age: year - 1900, entries: [], stats, skills, figures: [], openPursuits: ["daily", "trade"], ...extra,
});
const money = (year: number, netWorth: number) => ({
  year, currencyId: "piastre", currencyUnit: "đồng", netWorth: { nominal: netWorth, real: 240 },
  yearlyIncome: { nominal: 120, real: 480 }, incomeRank: 40,
  budget: { food: { nominal: 36, real: 144 } },
});
const originalResidence = {
  territory: "vietnam_north", territoryName: "Miền Bắc", kind: "rural",
  facts: { year: 1900, population: { value: 5000000, sourceId: "gapminder" }, faithShares: [] },
  historyNotes: [{ id: "north", text: "Các làng ven sông góp công đắp đê.", source: "Gourou" }],
};
const movedResidence = {
  territory: "vietnam_south", territoryName: "Miền Nam", kind: "urban",
  facts: { year: 1902, population: { value: 3000000, sourceId: "estimate" }, faithShares: [] },
  historyNotes: [{ id: "south", text: "Bến cảng đón thêm tàu buôn.", source: "Goscha" }],
};
const moveSpend = {
  id: "move_vietnam_south", choiceId: "invest:1902:spend:move_vietnam_south", kind: "spend",
  title: "Chuyển vào miền Nam", price: { nominal: 10, real: 40 }, affordable: true, confirm: true,
};
const investments = {
  assets: [], businesses: [], hobbies: [], habits: [],
  options: [{
    id: "bicycle", choiceId: "invest:1900:asset:bicycle", kind: "asset", title: "Xe đạp",
    price: { nominal: 15, real: 60 }, affordable: true,
  }],
};
const heldInvestments = {
  ...investments, options: [],
  assets: [{ id: "bicycle", title: "Xe đạp", transport: "Xe đạp", value: 60 }],
};
const focusOptions = [
  { id: "balanced", name: "Cân bằng", default: true, effects: [] },
  { id: "work", name: "Công việc", effects: [{ key: "skill:craft", direction: 1 }] },
  { id: "family-friends", name: "Gia đình và bạn bè", effects: [{ key: "relations", direction: 1 }] },
  { id: "health", name: "Sức khỏe", effects: [{ key: "health", direction: 1 }] },
  { id: "self-improvement", name: "Trau dồi bản thân", effects: [{ key: "skill:scholarship", direction: 1 }] },
  { id: "hobby", name: "Sở thích", effects: [{ key: "happiness", direction: 1 }] },
];
const work = { occupationName: "Thợ gốm", rankName: "Thợ cả", focus: "balanced", offers: [], focusOptions };
const timePasses = y(1901, {
  work,
  residence: originalResidence,
  entries: [
    { text: "Bạn nhặt được tiền.", explanation: "Vì vận may." },
    {
      text: "10 rúp cũ ăn 1 rúp mới. Tiền gửi tiết kiệm cá nhân được đổi theo tỷ lệ riêng cho từng mức.",
      conversion: {
        from: "ru_ruble_1924", to: "ru_ruble_1947", rate: 10,
        savingsDepositQuote: {
          holding: "savings_deposit", oldNominal: 2500, newNominal: 2500,
          bands: [{ upTo: 3000, rate: 1 }, { upTo: 10000, rate: 1.5 }, { rate: 2 }],
        },
      },
    },
  ],
});
const wallet = { currencyId: "underworld", name: "Tiền âm phủ", balance: 999n };
const realmSpend = { choiceId: "afterlife_spend:1:guide", title: "Thuê người dẫn đường", price: 5n, affordable: true };
const ay = (n: number, extra: object = {}) => ({
  year: n, age: n, entries: [], realmId: "shadow", realmStats: { essence: 70 - n, memory: 0, merit: 30 },
  openPursuits: ["shadow_wander", "shadow_gate"], ...extra,
});
const scene = (eventId: string, title: string, text: string, choices: [string, string][]) => ({
  eventId, title, text, choices: choices.map(([id, label]) => ({ id, label, risk: "" })),
});
const card = {
  eventId: "job_offer", title: "Lời mời làm việc", text: "Lò gốm đang tìm người.",
  choices: [
    { id: "decline", label: "Từ chối", risk: "" },
    { id: "job:potter", label: "Nhận việc ở lò gốm", risk: "high" },
  ],
};
const decisionYear = y(1902, {
  decision: card, money: money(1902, 60), investments: { ...heldInvestments, options: [moveSpend] },
  residence: {
    ...originalResidence,
    historyNotes: [{ id: "north-1902", text: "Chợ phiên họp ngay bên bến đò.", source: "Gourou" }],
  },
});
const imprint = (id: string, name: string, kind: string, left: number) => ({ id, name, text: `${name}.`, kind, left });
const held = [imprint("shattered", "Hồn vỡ", "negative", 3), imprint("scar", "Vết hằn khổ đau", "negative", 1), imprint("oath", "Lời thề cũ", "mixed", 2)];
const town = { id: "industrial_town", label: "Một thị trấn công nghiệp ở Anh đầu thế kỷ XX", costText: "Cái giá là một tuổi thơ lam lũ." };
const delta = { id: "delta_family", label: "Một gia đình nông dân ở đồng bằng Nam Kỳ", costText: "Cái giá là một khởi đầu không có chút của cải nào." };
const gateOptions = [town, delta];
const judgmentScene = scene("judgment", "Phán xét", "Cán cân nghiệp của bạn dừng ở giữa.", [["continue", "Bước tiếp"]]);
const gateScene = scene("gate", "Cửa luân hồi", "Mỗi lối đi đều có cái giá của nó.", [
  [town.id, town.label], [delta.id, delta.label], ["stay", "Chưa sẵn sàng, ở lại thêm"],
]);
const imprintScene = scene("imprint", "Dấu ấn quá nhiều", "Hãy chọn một dấu ấn để buông bỏ.", [
  ["shattered", "Hồn vỡ"], ["scar", "Vết hằn khổ đau"], ["oath", "Lời thề cũ"], ["blessing", "Phúc ấm"],
]);

test("skipping to Judgment focuses its choices for the keyboard", async () => {
  const person = identity("An Bình");
  const starting = view(0, 1900, 0, { identity: person });
  const judged = view(0, 1902, 2, { identity: person, status: 2, stage: "judgment", pending: judgmentScene });
  const choose = clock.fn(async () => ({
    life: view(1, 0, 0, { stage: "afterlife", realm: shadow }), outcome: [],
  }));
  const api = {
    getLife: async () => ({ life: starting }),
    advance: async ({ decisionNo }: { decisionNo: number }) => ({
      life: decisionNo === 0 ? judged : view(1, 0, 0, { stage: "afterlife", realm: shadow }),
      years: decisionNo === 0 ? [y(1901, { entries: [{ text: "Bạn nghe tiếng mưa." }] }), y(1902, { died: true })] : [],
    }),
    choose,
  } as unknown as Api;
  render(
    <QueryClientProvider client={new QueryClient()}>
      <App api={api} initialLifeId="L1" msPerYear={300} />
    </QueryClientProvider>,
  );
  const skip = await screen.findByRole<HTMLButtonElement>("button", { name: vi.controls.nextDecision });
  await waitFor(() => expect(skip.disabled).toBe(false));
  await screen.findByText("Bạn nghe tiếng mưa.");
  expect(screen.getByRole("img", { name: "Chân dung của bạn, 1 tuổi" })).toBeTruthy();
  skip.focus();
  fireEvent.click(skip);
  const card = await screen.findByRole("dialog", { name: judgmentScene.title });
  expect(screen.getByRole("img", { name: "Chân dung của bạn, 2 tuổi" })).toBeTruthy();
  expect(card.contains(document.activeElement)).toBe(true);
  fireEvent.keyDown(document.activeElement!, { key: "1" });
  await waitFor(() => expect(choose).toHaveBeenCalledWith({ lifeId: "L1", decisionNo: 0, choiceId: "continue" }));
});

test("reopening a pending investment restores the notes for its displayed year", async () => {
  const pending = scene("investment", "Vốn đầu tư", "", [["decline", "Thôi"]]);
  const investmentYear = 1975;
  const note = { id: "history-usa-1945-1975-06", text: "Tàu Apollo 11 đáp xuống Mặt Trăng tháng 7 năm 1969.", source: "NASA" };
  const residence = { territory: "usa", territoryName: "Hoa Kỳ", kind: "urban", historyNotes: [note] };
  const saved = view(1, investmentYear + 1, 25, {
    money: money(investmentYear, 60),
    residence,
    investments: { ...investments, pending },
  });
  const api = {
    getLife: async () => ({ life: saved }),
    advance: async () => ({
      life: saved,
      years: [y(investmentYear, { decision: pending, residence: { ...residence, historyNotes: [] } })],
    }),
  } as unknown as Api;
  render(
    <QueryClientProvider client={new QueryClient()}>
      <App api={api} initialLifeId="L1" msPerYear={20} />
    </QueryClientProvider>,
  );
  await screen.findByRole("heading", { name: pending.title });
  fireEvent.click(screen.getByRole("button", { name: "Tùy chọn khác" }));
  fireEvent.click(screen.getByRole("button", { name: vi.sidePanels.historyNotes }));
  expect(screen.getByText(note.text)).toBeTruthy();
});

test("a migration retints the work portrait while the clock is paused", async () => {
  const frames = new WeakMap<HTMLCanvasElement, Uint8ClampedArray>();
  clock.stubGlobal("CanvasRenderingContext2D", class {});
  const context = clock.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(function (this: HTMLCanvasElement) {
    return {
      createImageData: (width: number, height: number) => ({ data: new Uint8ClampedArray(width * height * 4) }),
      putImageData: ({ data }: ImageData) => { frames.set(this, data.slice()); },
    } as unknown as CanvasRenderingContext2D;
  });
  const year = 1984;
  const birth = { territory: "vietnam_south", territoryName: "Miền Nam", kind: "urban", historyNotes: [] };
  const destination = { ...birth, territory: "usa", territoryName: "Hoa Kỳ" };
  const employment = { ...work, occupation: "carpenter", outfit: "worker" };
  const migration = scene("migration_boat_departure", "Rời quê bằng đường biển", "", [["migration_boat_go", "Đi cùng"]]);
  const picture = { kind: "life", era: "modern", costume: "viet_modern" };
  const before = view(0, year, 32, {
    birthYear: 1952, territory: birth.territory, residence: birth, identity: identity("An Bình"), work: employment,
    money: money(year, 60),
  });
  const after = { ...before, decisionNo: 1, residence: destination };
  const api = {
    getLife: async () => ({ life: before }),
    advance: async ({ decisionNo }: { decisionNo: number }) => decisionNo === 0 ? {
      life: before,
      years: [y(year, { age: 32, decision: migration, picture, residence: birth, work: employment })],
    } : {
      life: after,
      years: [y(year + 1, {
        age: 33, picture: { ...picture, costume: "western_modern" }, residence: destination, work: employment,
      })],
    },
    choose: async () => ({ life: after, outcome: [{ text: "Bạn đến Hoa Kỳ." }] }),
  } as unknown as Api;
  try {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <App api={api} initialLifeId="L1" msPerYear={20} />
      </QueryClientProvider>,
    );
    const pixels = (age: number) => frames.get(screen.getByRole<HTMLCanvasElement>("img", { name: `Chân dung của bạn, ${age} tuổi` }));
    const depart = await screen.findByRole("button", { name: /Đi cùng/ });
    const original = pixels(32);
    expect(original?.length).toBeGreaterThan(0);
    fireEvent.click(screen.getByRole("button", { name: "Tạm dừng" }));
    fireEvent.click(depart);
    await screen.findByText("Bạn đến Hoa Kỳ.");
    const migrated = pixels(32);
    expect(migrated).not.toEqual(original);
    fireEvent.click(screen.getByRole("button", { name: "Tiếp tục" }));
    await screen.findByRole("img", { name: "Chân dung của bạn, 33 tuổi" });
    expect(migrated).toEqual(pixels(33));
  } finally {
    context.mockRestore();
    clock.unstubAllGlobals();
  }
});

// Fake server: Life 1 stops at a decision card and dies, the Judgment scene sends the Soul to the
// Realm, the Realm's Pursuit opens the Rebirth Gate, a fourth Imprint asks which to drop, and the
// next Life starts.
const fake = {
  startLife: async ({ name = "" }: { name?: string }) => {
    fake.firstName = name;
    return { life: view(0, 1900, 0, { identity: identity(name) }) };
  },
  firstName: "",
  advance: async ({ decisionNo }: { decisionNo?: number }) => {
    switch (fake.phase) {
      case "life1":
        if (fake.chosen.includes(moveSpend.choiceId)) {
          return {
            life: fake.last,
            years: [{ ...decisionYear, money: money(1902, 50), investments: heldInvestments, residence: movedResidence }],
          };
        }
        return {
          life: view(0, 1902, 2, {
            identity: identity(fake.firstName), money: money(1902, 999), lifeHappiness: [fake.bought ? 52 : 50, 35, 75],
          }),
          years: fake.bought
            ? [timePasses, decisionYear]
            : [
              y(1900, {
                entries: [{ text: "Bạn chào đời." }], figures: [mother], openPursuits: ["daily"],
                money: money(1900, 60), investments, residence: originalResidence,
                picture: { kind: "life", setting: "village", time: "night", weather: "rain" },
              }),
              timePasses,
              decisionYear,
            ],
        };
      case "dead":
        return {
          life: view(1, 1903, 3, {
            status: 2, legacy, stage: "judgment", pending: judgmentScene, identity: identity(fake.firstName),
            deathLine: "Bạn qua đời vì bệnh lao.",
            judgment: { faith: "buddhist", dissolution: false, realm: "shadow", realmName: "Cõi Âm", text: judgmentScene.text },
          }),
          years: [y(1903, { died: true, entries: [{ text: "Bạn qua đời vì bệnh lao." }] })],
        };
      case "afterlife": {
        const year = fake.realmSpent && decisionNo === 4 ? 3 : 2;
        if (fake.realmSpent) {
          fake.afterlifeCursors.push(decisionNo ?? -1);
          if (fake.afterlifeCursors.length === 1) {
            await fake.cappedBatchResponse;
            throw new Error("The capped batch committed, but its response was lost");
          }
        }
        return {
          life: view(fake.realmSpent ? 4 : 2, year, year, { stage: "afterlife", identity: identity(fake.firstName), realm: shadow, role, quests, pursuits: realmPursuits, pursuitMain: "shadow_wander", figures: [], afterlifeMoney: wallet }),
          years: fake.realmSpent ? [year === 2 ? ay(2) : ay(3, { decision: crossingCard })] : [
            ay(1, {
              afterlifeMoney: 12n, afterlifeSpending: [realmSpend], entries: [{ text: "Sương mù phủ kín mọi lối đi." }],
              picture: {
                kind: "afterlife", realm: "shadow",
                soul: { role: role.id, roleName: role.name, rank: "guard", rankNo: 1, ranks: 3, rankName: "Quỷ sai canh giữ" },
              },
            }),
            ay(2, { decision: crossingCard }),
          ],
        };
      }
      case "crossed":
        return {
          life: fake.last,
          years: [ay(4, { entries: [{ text: "Bạn trở về cõi âm." }] })],
        };
      case "life2":
        return {
          life: view(4, 1921, 0, { birthYear: 1921, lifeHappiness: [50], imprints: held.slice(0, 2).concat([imprint("blessing", "Phúc ấm", "positive", 2)]) }),
          years: [y(1921, { age: 0, entries: [{ text: "Bạn chào đời lần nữa." }], figures: [mother] })],
        };
      default:
        return { life: fake.last, years: [] };
    }
  },
  setPursuit: async (req: { atYear: number; main: string }) => {
    fake.pursuitCalls.push(req);
    if (fake.phase === "crossed") {
      fake.phase = "gate";
      fake.last = view(3, 3, 3, {
        stage: "gate", identity: identity(fake.firstName), realm: shadow, role, pursuits: realmPursuits, pursuitMain: "shadow_gate", pending: gateScene,
        gate: { forced: false, options: gateOptions },
      });
      return { life: fake.last, years: [ay(3, { entries: [{ text: "Cửa luân hồi mở ra trước mặt bạn." }] })] };
    }
    return { life: view(1, 1902, 2, { pursuitMain: req.main }), years: [y(1901), decisionYear] };
  },
  actOnWork: async (req: { atYear: number; action: string; target: string }) => {
    fake.workCalls.push(req);
    return { life: view(2, 1902, 2), years: [decisionYear], outcome: [] };
  },
  choose: async (req: { choiceId: string }) => {
    fake.chosen.push(req.choiceId);
    switch (fake.phase) {
      case "life1":
        if (req.choiceId === "invest:1900:asset:bicycle") {
          fake.bought = true;
          return {
            life: view(1, 1900, 0, {
              identity: identity(fake.firstName), money: money(1900, 60), investments: heldInvestments, residence: originalResidence,
              stats: { ...stats, happiness: 52 }, lifeHappiness: [52],
            }),
            outcome: [{ text: "Bạn mua xe đạp." }],
          };
        }
        if (req.choiceId === moveSpend.choiceId) {
          await fake.moveReady;
          fake.last = view(2, 1902, 2, {
            identity: identity(fake.firstName), money: money(1902, 50), investments: heldInvestments, residence: movedResidence,
          });
          return {
            life: fake.last,
            outcome: [{ text: "Bạn đã dọn vào miền Nam." }],
          };
        }
        fake.phase = "dead";
        fake.last = view(2, 1903, 3);
        return { life: fake.last, outcome: [{ text: "Bạn nhận việc ở lò gốm.", explanation: "Vì tay nghề vững vàng." }] };
      case "afterlife": // the crossing card is answered
        if (req.choiceId === realmSpend.choiceId) {
          fake.realmSpent = true;
          return {
            life: view(3, 1, 1, { stage: "afterlife", identity: identity(fake.firstName), realm: shadow, afterlifeMoney: { ...wallet, balance: 7n } }),
            outcome: [{ text: "Đã có người dẫn đường." }],
          };
        }
        fake.phase = "crossed";
        fake.last = view(4, 2, 2, { stage: "afterlife", identity: identity(fake.firstName), realm: shadow, role, quests, pursuits: realmPursuits, pursuitMain: "shadow_wander", figures: [] });
        return { life: fake.last, outcome: [{ text: "Bạn đứng yên cho đến khi hơi thở cuối cùng tắt." }] };
      case "dead":
        fake.phase = "afterlife";
        fake.last = view(3, 0, 0, { stage: "afterlife", identity: identity(fake.firstName), realm: shadow, pursuits: realmPursuits, pursuitMain: "shadow_wander", figures: [] });
        return { life: fake.last, outcome: [{ text: judgmentScene.text }] };
      case "gate":
        fake.phase = "imprint";
        fake.last = view(5, 3, 3, {
          stage: "imprint", realm: shadow, imprints: held, pending: imprintScene,
          arrivingImprint: imprint("blessing", "Phúc ấm", "positive", 2),
        });
        return { life: fake.last, outcome: [{ title: town.label, text: town.costText }] };
      default:
        fake.phase = "life2";
        return { life: view(6, 1921, 0, { birthYear: 1921 }), outcome: [{ title: "Hồn vỡ", text: "Hồn vỡ." }] };
    }
  },
  phase: "life1",
  bought: false,
  realmSpent: false,
  afterlifeCursors: [] as number[],
  moveReady: undefined as Promise<void> | undefined,
  cappedBatchResponse: undefined as Promise<void> | undefined,
  last: null as unknown,
  chosen: [] as string[],
  pursuitCalls: [] as { atYear: number; main: string }[],
  workCalls: [] as { atYear: number; action: string; target: string }[],
} as unknown as Api & {
  firstName: string; phase: string; bought: boolean; realmSpent: boolean; afterlifeCursors: number[];
  moveReady?: Promise<void>; cappedBatchResponse?: Promise<void>; last: unknown; chosen: string[];
  pursuitCalls: { atYear: number; main: string }[];
  workCalls: { atYear: number; action: string; target: string }[];
};

test("a Soul plays Life → Judgment → Afterlife on the clock → Rebirth Gate → Imprint drop → next Life", async () => {
  expect(MS_PER_YEAR).toBe(15_000);
  window.localStorage.clear();
  const { container, unmount } = render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
      <App api={fake} msPerYear={150} />
    </QueryClientProvider>,
  );
  // A first visit opens the intro and 18+ warning as a contract to sign; it closes once signed and stays a link.
  expect(screen.getByText(/Tôi đã đủ 18 tuổi/)).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Ký khế ước" }));
  await waitFor(() => expect(screen.queryByText(/Tôi đã đủ 18 tuổi/)).toBeNull());
  await expectAccessible(container);
  fireEvent.change(screen.getByLabelText("Tên Kiếp đầu (không bắt buộc)"), { target: { value: "An Bình" } });
  fireEvent.click(screen.getByRole("button", { name: "Bắt đầu" }));
  // The birth sequence stands before play and holds the clock until the page is turned.
  fireEvent.click(await screen.findByRole("button", { name: "Bắt đầu Kiếp này" }));
  expect((await screen.findAllByText("An Bình")).length).toBeGreaterThan(0);
  expect(screen.getByRole("img", { name: "Chân dung của bạn, 0 tuổi" })).toBeTruthy();

  // The clock is running (no card yet): the roster shows. The picker follows the displayed year:
  // trade is closed in 1900, and the explanation of an automatic outcome shows in the feed.
  expect(await screen.findByText("Bạn chào đời.")).toBeTruthy();
  expect(screen.getByRole("img", { name: "Cảnh trong Kiếp", description: /làng quê.*ban đêm.*trời mưa/ })).toBeTruthy();
  const lifeMap = within(screen.getByRole("region", { name: "Bản đồ Kiếp" }));
  expect(lifeMap.getAllByRole("listitem")).toHaveLength(1);
  expect(lifeMap.getByLabelText("1900 · Hạnh phúc 50")).toBeTruthy();
  expect(lifeMap.getByText(/kỳ vọng.*38/i)).toBeTruthy();
  const cohort = within(screen.getByRole("region", { name: "Người sinh cùng năm" }));
  for (const milestone of [90, 75, 50, 25, 10]) {
    expect(cohort.getByText(`${milestone}%`)).toBeTruthy();
  }
  expect(screen.getByText("Lan")).toBeTruthy();
  expect(screen.queryByRole("dialog", { name: "Thẻ quyết định" })).toBeNull();
  // A Pursuit that is not open in the year on screen is listed but dimmed and cannot be chosen.
  fireEvent.click(screen.getByRole("button", { name: "Đổi hướng đi" }));
  const lockedPicker = screen.getByRole("dialog", { name: "Chọn hướng đi" });
  expect((within(lockedPicker).getByRole("radio", { name: /Buôn bán/ }) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(within(lockedPicker).getByRole("button", { name: "Đóng" }));
  const moneyPanel = screen.getByRole("region", { name: "Tiền" });
  expect(within(moneyPanel).getByText(/^Bảng này ghi/)).toBeTruthy();
  // Each amount is a figure plus the currency name, inside one <dd>, or a small line.
  const amount = (text: string) => within(moneyPanel).getAllByText((_, el) => ["DD", "SMALL"].includes(el?.tagName ?? "") && (el?.textContent ?? "").startsWith(text));
  expect(amount("60 đồng")).toHaveLength(1);
  expect(within(moneyPanel).getByText(/· 10 đồng mỗi tháng$/)).toBeTruthy();
  expect(within(moneyPanel).getAllByTitle(/^36 đồng/)).toHaveLength(1);
  expect(within(moneyPanel).getByTitle("36 đồng · 144 đô la theo giá hiện nay")).toBeTruthy();
  expect(screen.getAllByText("Miền Bắc · Nông thôn").length).toBeGreaterThan(0);
  const facts = within(screen.getByRole("region", { name: "Dữ kiện địa phương" }));
  expect(facts.getByText("5.000.000")).toBeTruthy();
  expect(facts.getByText("Gapminder")).toBeTruthy();
  const noteToggle = screen.getByRole("button", { name: "Ghi chú lịch sử" });
  expect(noteToggle.getAttribute("aria-pressed")).toBe("false");
  expect(screen.queryByText("Các làng ven sông góp công đắp đê.")).toBeNull();
  fireEvent.click(noteToggle);
  expect(screen.getByText("Các làng ven sông góp công đắp đê.")).toBeTruthy();
  fireEvent.click(screen.getAllByRole("button", { name: "Chi tiêu và đầu tư" })[0]!);
  const spending = screen.getByRole("dialog", { name: "Chi tiêu và đầu tư" });
  expect(within(spending).getByText(/^Số tiền tính theo/)).toBeTruthy();
  await expectAccessible(container);
  await act(async () => { await new Promise((resolve) => setTimeout(resolve, 200)); });
  expect(screen.queryByText("Vì vận may.")).toBeNull();
  expect(amount("60 đồng")).toHaveLength(1);
  expect(within(spending).getByText("60 đô la theo giá hiện nay")).toBeTruthy();
  fireEvent.click(within(spending).getByRole("button", { name: /Xe đạp/ }));
  expect(await within(spending).findByText("Bạn mua xe đạp.")).toBeTruthy();
  expect(lifeMap.getByLabelText("1900 · Hạnh phúc 52")).toBeTruthy();
  expect(screen.getByText("Hạnh phúc", { selector: "dt" }).nextElementSibling?.getAttribute("title")).toBe("52");
  expect(within(moneyPanel).getAllByText("Xe đạp")).toHaveLength(2);
  expect(screen.queryByText("Vì vận may.")).toBeNull();
  fireEvent.click(within(spending).getAllByRole("button", { name: "Đóng" })[0]!);
  expect(await screen.findByText("Vì vận may.")).toBeTruthy();
  expect(cohort.getByText("97% người sinh cùng năm với bạn còn sống")).toBeTruthy();
  const yearFeed = screen.getByRole("list", { name: "Dòng năm" });
  const feed = within(yearFeed);
  expect(await feed.findByText(/^10 rúp cũ ăn 1 rúp mới\./)).toBeTruthy(); // the line reveals on the year clock
  expect(feed.getByText("Phần đến 3.000 đơn vị tiền cũ được đổi theo tỷ lệ 1 đổi 1.")).toBeTruthy();
  expect(feed.getByText("Phần trên 3.000 đến 10.000 đơn vị tiền cũ được đổi theo tỷ lệ 1,5 đổi 1.")).toBeTruthy();
  expect(feed.getByText("Phần trên 10.000 đơn vị tiền cũ được đổi theo tỷ lệ 2 đổi 1.")).toBeTruthy();
  expect(screen.getByRole("region", { name: "Nghề nghiệp" }).textContent).toContain("Thợ cả");
  // The year is 150 ms of real time: pause while setting the Focus and the Pursuit, as a player would, so a slow runner
  // cannot start 1902 between the two and date them a year late.
  fireEvent.click(screen.getByRole("button", { name: "Tạm dừng" }));
  const focus = within(screen.getByRole("group", { name: "Trọng tâm" })).getByRole("button", { name: /^Sức khỏe/ });
  fireEvent.click(focus);
  await act(async () => { await new Promise((resolve) => setTimeout(resolve, 0)); });
  expect(focus.getAttribute("aria-pressed")).toBe("true");
  expect(fake.workCalls).toEqual([expect.objectContaining({ atYear: 1901, action: "focus", target: "health" })]);
  // "Đổi hướng đi" opens the picker: choose the main Pursuit, skip the secondary one, confirm.
  fireEvent.click(screen.getByRole("button", { name: "Đổi hướng đi" }));
  const picker = screen.getByRole("dialog", { name: "Chọn hướng đi" });
  fireEvent.click(within(picker).getByRole("radio", { name: /Buôn bán/ }));
  fireEvent.click(within(picker).getByRole("button", { name: "Tiếp tục" }));
  fireEvent.click(within(picker).getByRole("button", { name: "Xác nhận" }));
  fireEvent.click(within(screen.getByRole("banner")).getByRole("button", { name: "Tiếp tục" }));

  const skip = screen.getByRole<HTMLButtonElement>("button", { name: "Đến quyết định tiếp theo" });
  await waitFor(() => expect(skip.disabled).toBe(false));
  skip.focus();
  fireEvent.click(skip);
  const card = await screen.findByRole("dialog", { name: "Thẻ quyết định" });
  expect(card.contains(document.activeElement)).toBe(true);
  const yearsIn = (list: HTMLElement) =>
    // One row per event, newest first: read each row's year, oldest first, once per year.
    [...new Set(within(list).getAllByRole("listitem").map((line) => line.dataset.year ?? "").filter(Boolean).reverse())];
  expect(yearsIn(yearFeed)).toEqual(["1900", "1901", "1902"]);
  expect(lifeMap.getAllByRole("listitem")).toHaveLength(3);
  expect(lifeMap.getByLabelText("1901 · Hạnh phúc 35").style.backgroundColor)
    .not.toBe(lifeMap.getByLabelText("1902 · Hạnh phúc 75").style.backgroundColor);
  expect(fake.pursuitCalls).toEqual([expect.objectContaining({ main: "trade", atYear: 1901 })]);
  expect(screen.getByText("Rủi ro cao")).toBeTruthy();
  expect(screen.queryByText("Kiếp đã kết thúc")).toBeNull();

  fireEvent.click(screen.getAllByRole("button", { name: "Chi tiêu và đầu tư" })[0]!);
  const moveDialog = screen.getByRole("dialog", { name: "Chi tiêu và đầu tư" });
  let finishMove: () => void = () => {};
  fake.moveReady = new Promise<void>((resolve) => { finishMove = resolve; });
  const auto = screen.getByRole<HTMLButtonElement>("button", { name: vi.controls.auto, hidden: true });
  try {
    // Moving to another Territory asks for a second press.
    fireEvent.click(within(moveDialog).getByRole("button", { name: /Chuyển vào miền Nam/ }));
    fireEvent.click(within(moveDialog).getByRole("button", { name: /Chuyển vào miền Nam/ }));
    fireEvent.click(within(moveDialog).getAllByRole("button", { name: "Đóng" })[0]!);
    expect(auto.disabled).toBe(true);
  } finally {
    finishMove();
  }
  expect((await screen.findAllByText("Miền Nam · Thành thị")).length).toBeGreaterThan(0);
  expect(facts.getByText("Miền Nam · 1902")).toBeTruthy();
  expect(facts.getByText("3.000.000")).toBeTruthy();
  expect(facts.getByText("ước tính")).toBeTruthy();
  expect(screen.getByText("Bến cảng đón thêm tàu buôn.")).toBeTruthy();
  expect(screen.getByText("Chợ phiên họp ngay bên bến đò.")).toBeTruthy();
  fireEvent.click(noteToggle);
  expect(screen.queryByText("Bến cảng đón thêm tàu buôn.")).toBeNull();
  expect(await screen.findByRole("dialog", { name: "Thẻ quyết định" })).toBeTruthy();
  await waitFor(() => expect(auto.disabled).toBe(false));

  const beforeAuto = [...fake.chosen];
  const startAuto = () => fireEvent.click(screen.getByRole("button", { name: "Tự động" }));
  // Date too: the year clock measures an interrupted stretch with Date.now(), so on a slow runner real time would leak
  // into the fake one and end a year early.
  clock.useFakeTimers({ toFake: ["setTimeout", "clearTimeout", "Date"] });
  const random = clock.spyOn(Math, "random").mockReturnValue(0.75);
  try {
    startAuto();
    expect(screen.getByRole("status").textContent).toBe("Tự động chọn…");
    expect(screen.queryByRole("button", { name: "Chi tiêu và đầu tư" })).toBeNull();
    expect(screen.queryByRole("dialog", { name: "Chi tiêu và đầu tư" })).toBeNull();
    fireEvent.keyDown(document.body, { key: "Escape" });
    await act(() => clock.advanceTimersByTimeAsync(2_000));
    expect(fake.chosen).toEqual(beforeAuto);

    startAuto();
    fireEvent.pointerDown(document.body, { pointerType: "touch" });
    await act(() => clock.advanceTimersByTimeAsync(2_000));
    expect(fake.chosen).toEqual(beforeAuto);

    startAuto();
    await act(() => clock.advanceTimersByTimeAsync(1_999));
    expect(fake.chosen).toEqual(beforeAuto);
    await act(() => clock.advanceTimersByTimeAsync(1));
    expect(fake.chosen).toEqual([...beforeAuto, "job:potter"]);
    await act(() => clock.advanceTimersByTimeAsync(150));
    expect(screen.getByRole("main", { name: "Màn hình chết" })).toBeTruthy();
    expect(screen.getByRole("img", { name: "Chân dung của bạn, 3 tuổi" })).toBeTruthy();
    // Auto mode stops at the death screen: the player reads it and goes on to Judgment, then turns auto on again.
    await act(() => clock.advanceTimersByTimeAsync(3_000));
    expect(screen.getByRole("main", { name: "Màn hình chết" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Vào Phán xét" }));
    await act(() => clock.advanceTimersByTimeAsync(1));
    startAuto();
    const judgment = screen.getByRole("dialog", { name: "Phán xét" });
    expect(screen.getByRole("img", { name: "Chân dung của bạn, 3 tuổi" })).toBeTruthy();
    const judgmentFeed = screen.getByRole("list", { name: "Dòng năm" });
    expect(yearsIn(judgmentFeed)).toEqual(["1900", "1901", "1903"]); // 1902 only held the decision card, which leaves no ledger line
    expect(within(judgmentFeed).getByText("Bạn qua đời vì bệnh lao.")).toBeTruthy();
    expect(screen.getByText("Vì tay nghề vững vàng.")).toBeTruthy();
    expect(screen.getAllByText("An Bình").length).toBeGreaterThan(0);
    // The Nam Tào card shows sex · Temperament · Gifts on one meta line.
    expect(screen.getAllByText(/Nữ/).length).toBeGreaterThan(0);
    expect(screen.getAllByText(/Ham tìm hiểu/).length).toBeGreaterThan(0);
    expect(screen.getAllByText("Tay nghề").length).toBeGreaterThan(0);
    expect(screen.getByRole("region", { name: "Di sản" })).toBeTruthy();
    expect(screen.getByText("Dấu ấn lịch sử")).toBeTruthy();
    expect(within(judgment).getByText(/^Tôn giáo khi qua đời/)).toBeTruthy();
    expect(judgment.textContent).toContain("Cõi giới: Cõi Âm");
    await act(() => clock.advanceTimersByTimeAsync(1_999));
    expect(fake.chosen).toEqual([...beforeAuto, "job:potter"]);
    await act(() => clock.advanceTimersByTimeAsync(1));
    expect(fake.chosen).toEqual([...beforeAuto, "job:potter", "continue"]);
    fireEvent.keyDown(document.body, { key: "Escape" });
    await act(() => clock.advanceTimersByTimeAsync(1));
    // Afterlife year 1 has begun and shown its line (at half of its 150 ms), but has not ended.
    await act(() => clock.advanceTimersByTimeAsync(100));
    expect(screen.getByText("Sương mù phủ kín mọi lối đi.")).toBeTruthy();
    // Year 1's rank, checked on the fake clock so a busy machine cannot run past it; year 2 (Âm sai) has not begun.
    expect(screen.getByRole("img", { name: "Chân dung Linh hồn của bạn: Quan trường cõi âm, bậc Quỷ sai canh giữ" })).toBeTruthy();
    expect(screen.queryByRole("img", { name: "Chân dung Linh hồn của bạn: Quan trường cõi âm, bậc Âm sai" })).toBeNull();
  } finally {
    random.mockRestore();
    clock.useRealTimers();
  }

  // The Afterlife runs on the same clock with the Realm's stats and Realm Pursuits; the Pursuit that
  // opens the Rebirth Gate can be picked while the clock runs.
  expect(screen.getByText(/^Ở Hậu kiếp, thời gian/)).toBeTruthy();
  expect(screen.getByRole("region", { name: "Tiền ở Hậu kiếp" }).textContent).toContain("12 Tiền âm phủ");
  let loseBatchResponse: () => void = () => {};
  fake.cappedBatchResponse = new Promise<void>((resolve) => { loseBatchResponse = resolve; });
  fireEvent.click(screen.getAllByRole("button", { name: "Chi tiêu và đầu tư" })[0]!);
  const realmDialog = screen.getByRole("dialog", { name: "Chi tiêu và đầu tư" });
  fireEvent.click(within(realmDialog).getByRole("button", { name: /Thuê người dẫn đường/ }));
  await waitFor(() => expect(screen.getByRole("region", { name: "Tiền ở Hậu kiếp" }).textContent).toContain("7 Tiền âm phủ"));
  fireEvent.click(within(realmDialog).getAllByRole("button", { name: "Đóng" })[0]!);
  expect(screen.getByText("Hồn lực")).toBeTruthy();
  expect(screen.getByText("Cõi Âm · Năm thứ 1")).toBeTruthy();

  // The Role, its rank and the quest log show beside the clock; the mortal-world crossing is a scene of
  // its own, apart from the Realm: it carries the mortal year, the Territory and the living Figure.
  const afterlifeFeed = screen.getByRole("list", { name: "Dòng năm" });
  const skipAfterlife = screen.getByRole<HTMLButtonElement>("button", { name: vi.controls.nextDecision });
  try {
    fireEvent.click(skipAfterlife);
    await waitFor(() => expect(fake.afterlifeCursors).toEqual([3]));
    expect(yearsIn(afterlifeFeed).at(-1)).toBe("1");
  } finally {
    loseBatchResponse();
  }
  await screen.findByText(vi.lifeActionFailed);
  await waitFor(() => expect(skipAfterlife.disabled).toBe(false));
  expect(yearsIn(afterlifeFeed).at(-1)).toBe("1");
  fireEvent.click(skipAfterlife);
  const crossing = await screen.findByRole("dialog", { name: "Cảnh dương gian" });
  // The retried batch is applied once: Afterlife year 1 appears once, years 2–3 are quiet or hold only the crossing card.
  expect(yearsIn(afterlifeFeed).filter((y) => y === "1")).toHaveLength(1);
  expect(fake.afterlifeCursors).toEqual([3, 3, 4]);
  expect(screen.getByRole("region", { name: "Vai trò" }).textContent).toContain("Âm sai (2/3)");
  const rankedPortrait = "Chân dung Linh hồn của bạn: Quan trường cõi âm, bậc Âm sai";
  expect(screen.getByRole("img", { name: rankedPortrait })).toBeTruthy();
  expect(screen.getByText("Âm phủ – Lục Đạo · Cõi Âm")).toBeTruthy();
  expect(screen.getByRole("region", { name: "Nhật ký nhiệm vụ" }).textContent).toContain("Qua ranh giới hai cõi");
  expect(crossing.textContent).toContain("Năm 1921 · Vương quốc Anh");
  expect(crossing.textContent).toContain("Hà (Con, 12 tuổi)");
  expect(screen.queryByRole("dialog", { name: "Thẻ quyết định" })).toBeNull();
  const watch = within(crossing).getByRole("button", { name: "Lặng lẽ đứng nhìn" });
  watch.focus();
  fireEvent.keyDown(watch, { key: "1" });
  expect(await screen.findByText("Bạn trở về cõi âm.")).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Đổi hướng đi" }));
  const realmPicker = screen.getByRole("dialog", { name: "Chọn hướng đi" });
  expect(within(realmPicker).getByRole("radio", { name: /Lang thang trong sương/ })).toBeTruthy();
  expect(within(realmPicker).queryByRole("button", { name: "Tiếp tục" })).toBeNull(); // a Soul picks no secondary Pursuit
  fireEvent.click(within(realmPicker).getByRole("radio", { name: /Đến Cửa luân hồi/ }));
  fireEvent.click(within(realmPicker).getByRole("button", { name: "Xác nhận" }));

  // The Rebirth Gate lists its options with their costs.
  const gate = await screen.findByRole("dialog", { name: "Cửa luân hồi" });
  expect(screen.getByRole("img", { name: rankedPortrait })).toBeTruthy();
  expect(screen.getAllByText("An Bình").length).toBeGreaterThan(0);
  expect(fake.pursuitCalls[1]).toEqual(expect.objectContaining({ main: "shadow_gate", atYear: 4 }));
  expect(gate.textContent).toContain("Cái giá là một tuổi thơ lam lũ.");
  expect(gate.textContent).toContain("Cái giá là một khởi đầu không có chút của cải nào.");
  fireEvent.click(screen.getByText(town.label));

  // A fourth Imprint: the player drops one of their choice.
  const drop = await screen.findByRole("dialog", { name: "Dấu ấn quá nhiều" });
  expect(drop.textContent).toContain("Phúc ấm");
  fireEvent.click(screen.getByText("Buông bỏ Vết hằn khổ đau"));

  // The next Life starts with its own birth page, carrying the Imprints.
  fireEvent.click(await screen.findByRole("button", { name: "Bắt đầu Kiếp này" }));
  expect(await screen.findByText("Bạn chào đời lần nữa.")).toBeTruthy();
  expect(screen.queryByText(/^Bảng này ghi/)).toBeNull();
  const rebornMap = within(screen.getByRole("region", { name: "Bản đồ Kiếp" }));
  expect(rebornMap.getAllByRole("listitem")).toHaveLength(1);
  expect(rebornMap.getByLabelText("1921 · Hạnh phúc 50")).toBeTruthy();
  expect(fake.chosen).toEqual(["invest:1900:asset:bicycle", moveSpend.choiceId, "job:potter", "continue", realmSpend.choiceId, "watch", "industrial_town", "scar"]);
  expect(screen.getByRole("region", { name: "Dấu ấn" }).textContent).toContain("Hồn vỡ");

  unmount();
  const kalpa = scene("kalpa", "Vượt Đại kiếp", "Bạn bước sang Đại kiếp mới.", [["continue", "Bước tiếp"]]);
  const kalpaLife = view(0, 2075, 70, { stage: "kalpa", pending: kalpa });
  const kalpaApi = {
    ...fake,
    getLife: async () => ({ life: kalpaLife }),
    advance: async () => ({ life: kalpaLife, years: [] }),
  } as unknown as Api;
  render(
    <QueryClientProvider client={new QueryClient()}>
      <App api={kalpaApi} initialLifeId="kalpa-life" />
    </QueryClientProvider>,
  );
  expect(await screen.findByRole("img", { name: "Đại kiếp", description: /ba cõi vừa tàn.*thế giới mới/i })).toBeTruthy();
}, 60_000 * Number(import.meta.env.CLV_TIMEOUT_SCALE ?? 1)); // two real-clock waits for a year to pass on a slow CI runner
