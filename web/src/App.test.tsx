import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { App } from "./App";
import { vi } from "./i18n";
import type { Api } from "./api";
import { MS_PER_YEAR } from "./useLifeRun";

afterEach(cleanup);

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
  skills, pursuitMain: "daily", pursuitSecondary: "", pursuits, figures: [mother], deeds: [], imprints: [], ...extra,
});
const y = (year: number, extra: object = {}) => ({
  year, age: year - 1900, entries: [], stats, skills, figures: [], openPursuits: ["daily", "trade"], ...extra,
});
const ay = (n: number, extra: object = {}) => ({
  year: n, age: n, entries: [], realmId: "shadow", realmStats: { essence: 70 - n, memory: 0, merit: 30 },
  openPursuits: ["shadow_wander", "shadow_gate"], ...extra,
});
const scene = (eventId: string, title: string, text: string, choices: [string, string][]) => ({
  eventId, title, text, choices: choices.map(([id, label]) => ({ id, label, risk: "" })),
});
const card = {
  eventId: "d", title: "Ngã rẽ", text: "Chọn đi.",
  choices: [{ id: "a", label: "Đi học", risk: "high" }],
};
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

// Fake server: Life 1 stops at a decision card and dies, the Judgment scene sends the Soul to the
// Realm, the Realm's Pursuit opens the Rebirth Gate, a fourth Imprint asks which to drop, and the
// next Life starts.
const fake = {
  startLife: async ({ name = "" }: { name?: string }) => {
    fake.firstName = name;
    return { life: view(0, 1900, 0, { identity: identity(name) }) };
  },
  firstName: "",
  advance: async ({ lifeId: _ }: { lifeId: string }) => {
    void _;
    switch (fake.phase) {
      case "life1":
        return {
          life: view(0, 1902, 2, {
            identity: identity(fake.firstName),
          }),
          years: [
            y(1900, { entries: [{ text: "Bạn chào đời." }], figures: [mother], openPursuits: ["daily"] }),
            y(1901, { entries: [{ text: "Bạn nhặt được tiền.", explanation: "Vì vận may." }] }),
            y(1902, { decision: card }),
          ],
        };
      case "dead":
        return {
          life: view(1, 1903, 3, {
            status: 2, legacy, stage: "judgment", pending: judgmentScene, identity: identity(fake.firstName),
            judgment: { faith: "buddhist", dissolution: false, realm: "shadow", realmName: "Cõi Âm", text: judgmentScene.text },
          }),
          years: [y(1903, { died: true, entries: [{ text: "Bạn đã qua đời." }] })],
        };
      case "afterlife":
        return {
          life: view(2, 2, 2, { stage: "afterlife", realm: shadow, role, quests, pursuits: realmPursuits, pursuitMain: "shadow_wander", figures: [] }),
          years: [ay(1, { entries: [{ text: "Sương mù phủ kín mọi lối đi." }] }), ay(2, { decision: crossingCard })],
        };
      case "crossed":
        return {
          life: fake.last,
          years: [ay(3, { entries: [{ text: "Bạn trở về cõi âm." }] })],
        };
      case "life2":
        return {
          life: view(4, 1921, 0, { birthYear: 1921, imprints: held.slice(0, 2).concat([imprint("blessing", "Phúc ấm", "positive", 2)]) }),
          years: [y(1921, { entries: [{ text: "Bạn chào đời lần nữa." }], figures: [mother] })],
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
        stage: "gate", realm: shadow, pursuits: realmPursuits, pursuitMain: "shadow_gate", pending: gateScene,
        gate: { forced: false, options: gateOptions },
      });
      return { life: fake.last, years: [ay(3, { entries: [{ text: "Cửa luân hồi mở ra trước mặt bạn." }] })] };
    }
    return { life: view(1, 1902, 2, { pursuitMain: req.main }), years: [y(1901), y(1902, { decision: card })] };
  },
  choose: async (req: { choiceId: string }) => {
    fake.chosen.push(req.choiceId);
    switch (fake.phase) {
      case "life1":
        fake.phase = "dead";
        fake.last = view(2, 1903, 3);
        return { life: fake.last, outcome: [{ text: "Bạn đi học.", explanation: "Vì học lực vững vàng." }] };
      case "afterlife": // the crossing card is answered
        fake.phase = "crossed";
        fake.last = view(4, 2, 2, { stage: "afterlife", realm: shadow, role, quests, pursuits: realmPursuits, pursuitMain: "shadow_wander", figures: [] });
        return { life: fake.last, outcome: [{ text: "Bạn đứng yên cho đến khi hơi thở cuối cùng tắt." }] };
      case "dead":
        fake.phase = "afterlife";
        fake.last = view(3, 0, 0, { stage: "afterlife", realm: shadow, pursuits: realmPursuits, pursuitMain: "shadow_wander", figures: [] });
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
  last: null as unknown,
  chosen: [] as string[],
  pursuitCalls: [] as { atYear: number; main: string }[],
} as unknown as Api & { firstName: string; phase: string; last: unknown; chosen: string[]; pursuitCalls: { atYear: number; main: string }[] };

test("a Soul plays Life → Judgment → Afterlife on the clock → Rebirth Gate → Imprint drop → next Life", async () => {
  expect(MS_PER_YEAR).toBe(15_000);
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
      <App api={fake} msPerYear={150} />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText("Tên Kiếp đầu (không bắt buộc)"), { target: { value: "An Bình" } });
  fireEvent.click(screen.getByText("Bắt đầu Kiếp"));
  expect(await screen.findByText("An Bình")).toBeTruthy();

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

  // The Life ends: the death screen shows the Legacy, then the Judgment scene.
  fireEvent.click(screen.getByText("Đi học"));
  expect(await screen.findByText("Vì học lực vững vàng.")).toBeTruthy();
  expect(await screen.findByText("Kiếp đã kết thúc")).toBeTruthy();
  expect(screen.getByText("An Bình")).toBeTruthy();
  expect(screen.getByText("Nữ")).toBeTruthy();
  expect(screen.getByText("Ham tìm hiểu")).toBeTruthy();
  expect(screen.getAllByText("Tay nghề")).toHaveLength(1);
  expect(screen.getByRole("region", { name: "Di sản" })).toBeTruthy();
  expect(screen.getByText("Dấu ấn lịch sử")).toBeTruthy();
  fireEvent.click(screen.getByText(vi.afterlife.toJudgment));
  const judgment = await screen.findByRole("region", { name: "Phán xét" });
  expect(judgment.textContent).toContain("Cõi giới: Cõi Âm");
  fireEvent.click(screen.getByText("Bước tiếp"));

  // The Afterlife runs on the same clock with the Realm's stats and Realm Pursuits; the Pursuit that
  // opens the Rebirth Gate can be picked while the clock runs.
  expect(await screen.findByText("Sương mù phủ kín mọi lối đi.")).toBeTruthy();
  expect(screen.getByText("Hồn lực")).toBeTruthy();
  expect(screen.getByText("Cõi Âm · Năm thứ 1")).toBeTruthy();

  // The Role, its rank and the quest log show beside the clock; the mortal-world crossing is a scene of
  // its own, apart from the Realm: it carries the mortal year, the Territory and the living Figure.
  const crossing = await screen.findByRole("region", { name: "Cảnh dương gian" });
  expect(screen.getByRole("region", { name: "Vai trò" }).textContent).toContain("Âm sai (2/3)");
  expect(screen.getByRole("region", { name: "Nhật ký nhiệm vụ" }).textContent).toContain("Qua ranh giới hai cõi");
  expect(crossing.textContent).toContain("Năm 1921 · Vương quốc Anh");
  expect(crossing.textContent).toContain("Hà (Con, 12 tuổi)");
  expect(screen.queryByRole("region", { name: "Thẻ quyết định" })).toBeNull();
  fireEvent.click(screen.getByText("Lặng lẽ đứng nhìn"));
  expect(await screen.findByText("Bạn trở về cõi âm.")).toBeTruthy();
  expect(screen.getAllByRole("option", { name: "Lang thang trong sương" }).length).toBeGreaterThan(0);
  expect(screen.queryByLabelText("Phụ")).toBeNull(); // Realm Pursuits that travel or open the Gate are main only
  fireEvent.change(screen.getByLabelText("Chính"), { target: { value: "shadow_gate" } });

  // The Rebirth Gate lists its options with their costs.
  const gate = await screen.findByRole("region", { name: "Cửa luân hồi" });
  expect(fake.pursuitCalls[1]).toEqual(expect.objectContaining({ main: "shadow_gate", atYear: 3 }));
  expect(gate.textContent).toContain("Cái giá là một tuổi thơ lam lũ.");
  expect(gate.textContent).toContain("Cái giá là một khởi đầu không có chút của cải nào.");
  fireEvent.click(screen.getByText(town.label));

  // A fourth Imprint: the player drops one of their choice.
  const drop = await screen.findByRole("region", { name: "Dấu ấn quá nhiều" });
  expect(drop.textContent).toContain("Phúc ấm");
  fireEvent.click(screen.getByText("Buông bỏ Vết hằn khổ đau"));

  // The next Life starts, carrying the Imprints.
  expect(await screen.findByText("Bạn chào đời lần nữa.")).toBeTruthy();
  expect(fake.chosen).toEqual(["a", "continue", "watch", "industrial_town", "scar"]);
  expect(screen.getByRole("region", { name: "Dấu ấn" }).textContent).toContain("Hồn vỡ");
}, 20_000);
