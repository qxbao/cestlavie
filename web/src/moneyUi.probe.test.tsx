// Loại đầu vào: màn hình 1280 px, màn hình 375 px, thu nhập hộ gia đình, tài sản ròng âm, của cải và phương tiện, cơ nghiệp đang sở hữu, mua của cải, mở cơ nghiệp, chi tiêu thường, chi tiêu có rủi ro, bán cơ nghiệp, bỏ thói quen, không đủ tiền, lời mời nông nghiệp, lời mời công nghiệp, lời mời dịch vụ, nghề nghiệp và bậc, trọng tâm công việc, trọng tâm cân bằng, trọng tâm gia đình và bạn bè, trọng tâm sức khỏe, trọng tâm hoàn thiện bản thân, trọng tâm sở thích, tiền âm phủ, đồng obol, vòng vàng, đổi tiền tỷ lệ 10:1, đổi tiền tỷ lệ 1:1, đổi tiền thời siêu lạm phát, nhãn chi tiêu tiếng Việt, hiệu năng đầu vào lớn
import { create } from "@bufbuild/protobuf";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";
import {
  ActOnWorkResponseSchema, AdvanceResponseSchema, AfterlifeMoneySchema, ChooseResponseSchema, EntrySchema,
  GetLifeResponseSchema, InvestmentViewSchema, LifeStatus, LifeViewSchema,
  ListSoulsResponseSchema, MoneyAmountSchema, MoneySchema, RealmViewSchema, WorkViewSchema, YearSchema,
  type LifeView, type Year,
} from "./gen/cestlavie/v1/life_pb";
import { vi as strings } from "./i18n";

const yearMs = 1_000;
const year = 1984;
const yearLine = "Bạn ghé chợ mua rau.";
const nextLine = "Mùa mưa năm ấy đến sớm.";
const spendLabel = /chi tiêu|tiêu tiền|đầu tư/iu;
const amount = (nominal: number) => create(MoneyAmountSchema, { nominal, real: nominal / 5 });
const money = create(MoneySchema, {
  year, currencyId: "vnd_1978", currencyUnit: "đồng Việt Nam", currencySymbol: "đ",
  netWorth: amount(876), yearlyIncome: amount(372), incomeRank: 83,
  lastYearChange: amount(47), savings: amount(294),
  budget: {
    food: amount(132), housing: amount(72), transport: amount(48), health: amount(24),
    other: amount(60), savings: amount(36),
  },
});

const holdings = create(InvestmentViewSchema, {
  assets: [
    { id: "rice_field", title: "Mảnh ruộng", value: 100 },
    { id: "bicycle", title: "Xe đạp", transport: "Đi xe đạp", value: 24 },
  ],
  businesses: [
    { id: "brick_kiln", title: "Lò gạch", scale: 2, value: 100, lastProfit: 19 },
    { id: "gambling_den", title: "Sòng bạc ngầm", dark: true, scale: 3, value: 160, lastProfit: -23 },
  ],
  habits: [{ id: "tobacco", title: "Hút thuốc", addicted: true }],
  options: [
    { id: "boat", kind: "asset", title: "Ghe gỗ", price: amount(117), affordable: true },
    { id: "tailor_shop", kind: "business", title: "Tiệm may", price: amount(239), affordable: true },
    { id: "doctor", kind: "spend", title: "Đi khám bệnh", price: amount(59), affordable: true },
    { id: "bribe", kind: "spend", title: "Lót tay để hồ sơ được xét", price: amount(41), affordable: true, dark: true, risk: "high" },
    { id: "brick_kiln", kind: "sell", title: "Bán Lò gạch", price: amount(0), affordable: true },
    { id: "tobacco", kind: "quit", title: "Bỏ thuốc lá", price: amount(0), affordable: true },
    { id: "house", kind: "asset", title: "Căn nhà", price: amount(932), affordable: false },
  ].map((option) => ({ ...option, choiceId: `invest:${year}:${option.kind}:${option.id}` })),
});

const offers = [
  { id: "field_worker", name: "Làm ruộng thuê", pursuit: "daily", sector: "agriculture" },
  { id: "carpenter", name: "Làm mộc", pursuit: "daily", sector: "industry" },
  { id: "shop_assistant", name: "Trông cửa hàng", pursuit: "trade", sector: "services" },
] as const;
const focusOptions = [
  { id: "balanced", name: "Cân bằng", default: true, effects: [] },
  { id: "work", name: "Công việc", effects: [{ key: "skill:craft", direction: 1 }] },
  { id: "family-friends", name: "Gia đình và bạn bè", effects: [{ key: "relations", direction: 1 }] },
  { id: "health", name: "Sức khỏe", effects: [{ key: "health", direction: 1 }] },
  { id: "self-improvement", name: "Trau dồi bản thân", effects: [{ key: "skill:scholarship", direction: 1 }] },
  { id: "hobby", name: "Sở thích", effects: [{ key: "happiness", direction: 1 }] },
];
const work = create(WorkViewSchema, { offers: [...offers], focus: "balanced", focusOptions });
const employed = create(WorkViewSchema, {
  occupation: "field_worker", occupationName: "Làm ruộng thuê",
  rank: "worker", rankName: "Người làm ruộng lành nghề", focus: "balanced", focusOptions,
});
const birthYear = 1951;
const adult = create(LifeViewSchema, {
  lifeId: "L1", birthYear, year, age: year - birthYear, status: LifeStatus.RUNNING,
  stage: "life", decisionNo: 7, contentVersion: "test", territory: "vietnam_south",
  territoryName: "Nam Bộ", money, investments: holdings, work,
});

function lifeYear(life: LifeView, date: number, text: string) {
  return create(YearSchema, {
    year: date, age: date - life.birthYear, entries: [{ text }],
    money: life.money && { ...life.money, year: date }, work: life.work, investments: life.investments,
  });
}

beforeEach(() => vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }));
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

async function tick(ms: number) {
  await act(() => vi.advanceTimersByTimeAsync(ms));
}

async function openRun(life = adult, years: Year[] = [lifeYear(life, life.year, yearLine), lifeYear(life, life.year + 1, nextLine)]) {
  const choose = vi.fn<Api["choose"]>(async () => create(ChooseResponseSchema, { life, outcome: [{ text: "Bạn đã chọn xong." }] }));
  const actOnWork = vi.fn<Api["actOnWork"]>(async ({ action, target }) => {
    const offer = offers.find((entry) => entry.id === target);
    const updated = action === "focus" ? { ...work, focus: target ?? "" }
      : { ...employed, occupation: target ?? "", occupationName: offer?.name ?? "" };
    const next = { ...life, work: updated, decisionNo: life.decisionNo + 1 };
    return create(ActOnWorkResponseSchema, { life: next, years: [lifeYear(next, life.year + 1, nextLine)] });
  });
  const advance = vi.fn<Api["advance"]>()
    .mockResolvedValue(create(AdvanceResponseSchema, { life }))
    .mockResolvedValueOnce(create(AdvanceResponseSchema, { life, years }));
  const api = {
    listSouls: async () => create(ListSoulsResponseSchema, {
      souls: [{ lifeId: life.lifeId, status: "running", stage: life.stage, livesLived: 1,
        birthYear: life.birthYear, territoryName: life.territoryName }],
    }),
    getLife: async () => create(GetLifeResponseSchema, { life }),
    advance, choose, actOnWork,
  } satisfies Pick<Api, "listSouls" | "getLife" | "advance" | "choose" | "actOnWork">;
  const client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } });
  render(<QueryClientProvider client={client}><App api={api as unknown as Api} msPerYear={yearMs} /></QueryClientProvider>);
  await tick(20);
  await tick(20);
  fireEvent.click(screen.getByRole("button", { name: strings.cycle.continue }));
  await tick(20);
  await tick(20);
  return { choose, actOnWork };
}

const feed = () => screen.getByLabelText("Dòng năm");
const visibleText = (element = screen.getByRole("main")) => (element.textContent ?? "").normalize("NFC");

function openView(name: RegExp) {
  const opener = screen.queryAllByRole("tab", { name })[0] ?? screen.queryAllByRole("button", { name })[0];
  if (opener) fireEvent.click(opener);
}

function openSpend() {
  // The Spend & invest button sits both under the Focus pills and in the Money panel: either opens the dialog.
  if (screen.queryAllByRole("button", { name: spendLabel }).length === 0) openView(/^(?:tiền|tài chính|túi tiền)$/iu);
  fireEvent.click(screen.getAllByRole("button", { name: spendLabel })[0]!);
  return screen.getByRole("dialog");
}

function closeSpend(dialog: HTMLElement) {
  const close = within(dialog).queryAllByRole("button", { name: /đóng|quay lại|hủy|thoát/iu })[0];
  if (close) fireEvent.click(close);
  else fireEvent.keyDown(dialog, { key: "Escape" });
  expect(screen.queryByRole("dialog")).toBeNull();
}

// Use the visible title as a button name or as the label of a nearby action.
function findAction(container: HTMLElement, title: string) {
  const scope = within(container);
  const button = scope.queryAllByRole("button", { name: (name) => name.includes(title) })[0];
  if (button) return button;
  const label = scope.queryAllByText(title)[0];
  for (let row = label?.parentElement; row && row !== container; row = row.parentElement) {
    const actions = within(row).queryAllByRole("button");
    if (actions.length === 1) return actions[0];
    if (actions.length > 1) break;
  }
  return undefined;
}

function clickAction(container: HTMLElement, title: string) {
  const action = findAction(container, title);
  expect(action, `Action for ${title}`).toBeDefined();
  fireEvent.click(action!);
}

function checkAmounts(text: string, amounts: number[]) {
  for (const value of amounts) {
    const formatted = String(value).replace("-", "[-−]\\s*");
    expect(text, `Displayed value ${value}`).toMatch(new RegExp(`(?<!\\d)${formatted}(?!\\d)`, "u"));
  }
}

// jsdom can exercise the controls at the supplied width but does not compute CSS layout.
test.each([1280, 375])("màn hình %i px: Money panel and Spend dialog pause and resume playback", async (width) => {
  vi.stubGlobal("innerWidth", width);
  await openRun();
  await tick(yearMs);
  expect(within(feed()).getByText(yearLine)).toBeTruthy();
  if (!/thu nhập/iu.test(visibleText())) openView(/^(?:tiền|tài chính|túi tiền)$/iu);
  const summary = visibleText();
  expect(summary).toMatch(/tài sản ròng|giá trị ròng|tổng tài sản/iu);
  expect(summary).toMatch(/thu nhập/iu);
  expect(summary).toMatch(/tháng/iu);
  expect(summary).toMatch(/tiết kiệm|để dành/iu);
  checkAmounts(summary, [876, 372, 31, 47, 294]);

  const dialog = openSpend();
  expect(visibleText(dialog)).toContain("Đi khám bệnh");
  for (let i = 0; i < 4; i += 1) await tick(yearMs);
  expect(within(feed()).queryByText(nextLine), "queued year while Spend is open").toBeNull();
  closeSpend(dialog);
  await tick(yearMs + 100);
  expect(within(feed()).getByText(nextLine)).toBeTruthy();
});

test("thu nhập hộ gia đình: the child sees the household's income", async () => {
  const child = {
    ...adult, year: birthYear, age: 0, work: undefined, investments: undefined,
    money: create(MoneySchema, { ...money, year: birthYear, householdIncome: true, yearlyIncome: amount(204) }),
  };
  await openRun(child);
  await tick(yearMs);
  expect(visibleText()).toMatch(/gia đình|thu nhập nhà/iu);
  checkAmounts(visibleText(), [204, 17]);
});

test("tài sản ròng âm: net debt and the yearly loss retain their signs", async () => {
  const indebted = { ...adult, money: create(MoneySchema, {
    ...money, netWorth: amount(-746), lastYearChange: amount(-47), savings: amount(0), debt: amount(746),
  }) };
  await openRun(indebted);
  await tick(yearMs);
  checkAmounts(visibleText(), [-746, -47]);
});

test("của cải và phương tiện: holdings, transport and budget are shown", async () => {
  await openRun();
  await tick(yearMs);
  const text = visibleText();
  for (const holding of ["Mảnh ruộng", "Xe đạp", "Đi xe đạp"]) expect(text).toContain(holding);
  for (const category of [/ăn uống|thực phẩm/iu, /nhà ở|chỗ ở/iu, /đi lại|di chuyển/iu, /sức khỏe|y tế/iu, /khác/iu]) {
    expect(text).toMatch(category);
  }
  checkAmounts(text, [35, 19, 13, 6, 16, 10]);
});

test("cơ nghiệp đang sở hữu: the Business view shows both enterprises", async () => {
  await openRun();
  await tick(yearMs);
  if (!visibleText().includes("Lò gạch")) openView(/cơ nghiệp/iu);
  expect(visibleText()).toContain("Lò gạch");
  expect(visibleText()).toContain("Sòng bạc ngầm");
});

test.each([
  ["mua của cải", "Ghe gỗ"], ["mở cơ nghiệp", "Tiệm may"], ["chi tiêu thường", "Đi khám bệnh"],
  ["chi tiêu có rủi ro", "Lót tay để hồ sơ được xét"], ["bán cơ nghiệp", "Bán Lò gạch"], ["bỏ thói quen", "Bỏ thuốc lá"],
] as const)("%s: the player can select the quoted option", async (_type, title) => {
  const { choose } = await openRun();
  await tick(yearMs);
  const dialog = openSpend();
  const option = holdings.options.find((quote) => quote.title === title)!;
  if (option.risk) expect(visibleText(dialog)).toMatch(/rủi ro cao/iu);
  clickAction(dialog, title);
  await tick(20);
  const confirm = screen.queryByRole("button", { name: /^(?:xác nhận|đồng ý)$|bấm lần nữa/iu });
  if (!choose.mock.calls.length && confirm) {
    fireEvent.click(confirm);
    await tick(20);
  }
  expect(choose).toHaveBeenCalledWith(expect.objectContaining({ lifeId: adult.lifeId, choiceId: option.choiceId }));
});

test("không đủ tiền: an unaffordable purchase cannot be submitted", async () => {
  const { choose } = await openRun();
  await tick(yearMs);
  const action = findAction(openSpend(), "Căn nhà");
  if (action) {
    fireEvent.click(action);
    await tick(20);
  }
  expect(choose).not.toHaveBeenCalled();
});

test.each([
  ["lời mời nông nghiệp", offers[0]], ["lời mời công nghiệp", offers[1]], ["lời mời dịch vụ", offers[2]],
] as const)("%s: accepting the offer reaches the public Work action", async (_type, offer) => {
  const { actOnWork } = await openRun();
  await tick(yearMs / 2); // mid-year: the HUD already shows the year in progress, 1984
  clickAction(screen.getByRole("main"), offer.name);
  await tick(20);
  expect(actOnWork).toHaveBeenCalledWith(expect.objectContaining({ action: "accept", target: offer.id, atYear: year }));
});

test("nghề nghiệp và bậc: the employed Life displays both names", async () => {
  await openRun({ ...adult, work: employed });
  await tick(yearMs);
  expect(visibleText()).toContain(employed.occupationName);
  expect(visibleText()).toContain(employed.rankName);
});

test.each([
  ["công việc", "work", /công việc|làm việc/iu, /^work$/u],
  ["cân bằng", "balanced", /cân bằng/iu, /^balanced?$/u],
  ["gia đình và bạn bè", "family-friends", /gia đình|bạn bè/iu, /^(?:family(?:[-_](?:and_)?friends)?|relationships)$/u],
  ["sức khỏe", "health", /sức khỏe/iu, /^health$/u],
  ["hoàn thiện bản thân", "self-improvement", /bản thân|học hỏi|trau dồi/iu, /^(?:self[-_]improvement|improvement|learn)$/u],
  ["sở thích", "hobby", /sở thích/iu, /^(?:hobby|hobbies)$/u],
] as const)("trọng tâm %s: selecting it applies the dated Focus action", async (_label, id, name, target) => {
  const { actOnWork } = await openRun({ ...adult, work: { ...work, focus: id === "balanced" ? "work" : "balanced" } });
  await tick(yearMs / 2); // mid-year: the HUD already shows the year in progress, 1984
  const picker = screen.queryByRole("combobox", { name: /trọng tâm/iu });
  if (picker instanceof HTMLSelectElement) {
    const option = within(picker).getByRole("option", { name }) as HTMLOptionElement;
    fireEvent.change(picker, { target: { value: option.value } });
  } else {
    const trigger = picker ?? screen.queryByRole("button", { name: /trọng tâm/iu });
    if (trigger) fireEvent.click(trigger);
    const option = screen.queryByRole("option", { name }) ?? screen.queryByRole("radio", { name })
      ?? screen.queryByRole("menuitemradio", { name }) ?? screen.getByRole("button", { name });
    fireEvent.click(option);
  }
  await tick(20);
  expect(actOnWork).toHaveBeenCalledWith(expect.objectContaining({ action: "focus", target: expect.stringMatching(target), atYear: year }));
});

// On a real network a request takes a few hundred milliseconds. A Focus picked while another one is still on its way is
// shown as chosen at once, the chips stay usable, and the pick is sent once the first answer is in.
test("trọng tâm khi mạng chậm: a second pick during a pending request is kept and sent after it", async () => {
  const { actOnWork } = await openRun();
  let release = () => {};
  const firstAnswer = actOnWork.getMockImplementation()!;
  actOnWork.mockImplementationOnce((request) => new Promise((resolve) => { release = () => resolve(firstAnswer(request)); }));
  await tick(yearMs / 2);
  const chip = (name: string) => screen.getByRole("button", { name: new RegExp(`^${name}`, "u") });
  fireEvent.click(chip("Sức khỏe"));
  await tick(20);
  fireEvent.click(chip("Sở thích"));
  await tick(20);
  expect((chip("Sở thích") as HTMLButtonElement).disabled).toBe(false);
  expect(chip("Sở thích").getAttribute("aria-pressed")).toBe("true");
  expect(actOnWork).toHaveBeenCalledTimes(1);
  release();
  await tick(20);
  await tick(20);
  expect(actOnWork).toHaveBeenCalledTimes(2);
  expect(actOnWork).toHaveBeenLastCalledWith(expect.objectContaining({ action: "focus", target: "hobby" }));
});

test.each([
  ["tiền âm phủ", "underworld", "ten_courts", "Thập Điện Diêm Vương", "Tiền âm phủ", 3_200_000_000n, /3[.,]2\s*t[ỉỷ]|3\D?200\D?000\D?000/iu],
  ["đồng obol", "christianity", "purgatory", "Luyện Ngục", "Đồng obol", 17n, /\b17\b/u],
  ["vòng vàng", "norse", "valhalla", "Valhalla", "Vòng vàng", 29n, /\b29\b/u],
] as const)("%s: the balance is displayed in its Cosmology's currency", async (_label, currencyId, realmId, realmName, name, balance, number) => {
  const life = create(LifeViewSchema, {
    ...adult, stage: "afterlife", status: LifeStatus.DEAD, year: 1, age: 1, work: undefined, money: undefined,
    investments: undefined, realm: create(RealmViewSchema, { id: realmId, name: realmName, cosmology: currencyId }),
    afterlifeMoney: create(AfterlifeMoneySchema, { currencyId, name, balance, denominations: currencyId === "underworld" ? [1_000_000n, 100_000_000n] : [1n] }),
  });
  const realmYear = create(YearSchema, { year: 1, age: 1, realmId, afterlifeMoney: balance, entries: [{ text: "Bạn đặt chân đến cõi này." }] });
  await openRun(life, [realmYear]);
  await tick(yearMs);
  expect(visibleText().toLocaleLowerCase("vi")).toContain(name.toLocaleLowerCase("vi"));
  expect(visibleText()).toMatch(number);
});

const reforms = [
  { name: "đổi tiền tỷ lệ 10:1", date: 1985, territory: "vietnam_south", from: "vnd_1978", to: "vnd",
    rate: 10, units: "đồng Việt Nam", displayedRate: "10", expected: /\b10\b/u },
  { name: "đổi tiền tỷ lệ 1:1", date: 1971, territory: "uk", from: "gbp_predecimal", to: "gbp",
    rate: 1, units: "bảng Anh", displayedRate: "1", expected: /\b1\b/u },
  { name: "đổi tiền thời siêu lạm phát", date: 1948, territory: "china", from: "cn_fabi", to: "cn_gold_yuan",
    rate: 3_000_000, units: "nhân dân tệ", displayedRate: "3.000.000", expected: /3\s*triệu|3\D?000\D?000/iu },
] as const;

function conversionEntry({ from, to, rate, units, displayedRate }: typeof reforms[number]) {
  return create(EntrySchema, {
    eventId: "currency_conversion", title: "Đổi tiền",
    text: `Tiền của bạn được đổi theo tỷ lệ ${displayedRate} ${units} cũ ăn 1 ${units} mới.`,
    conversion: { from, to, rate, realNetWorth: 400, oldNominal: 86 * rate, newNominal: 86 },
  });
}

test.each(reforms)("$name: a conversion and its rate appear in the year feed", async (reform) => {
  const life = { ...adult, birthYear: reform.date - 33, year: reform.date, territory: reform.territory,
    money: create(MoneySchema, { ...money, year: reform.date, currencyId: reform.to, currencyUnit: reform.units }),
  };
  const yearWithConversion = lifeYear(life, reform.date, "Các cửa hàng mở cửa trở lại.");
  yearWithConversion.entries.push(conversionEntry(reform));
  await openRun(life, [yearWithConversion]);
  await tick(yearMs);
  const text = visibleText(feed());
  expect(text).toMatch(/đổi|chuyển đổi/iu);
  expect(text).toMatch(reform.expected);
  expect(text).not.toContain(reform.from);
});

function dictionaryStrings(value: unknown): string[] {
  if (typeof value === "string") return [value];
  return value && typeof value === "object" ? Object.values(value).flatMap(dictionaryStrings) : [];
}

test("nhãn chi tiêu tiếng Việt: the opening control uses copy from i18n", async () => {
  await openRun();
  await tick(yearMs);
  const labels = dictionaryStrings(strings).filter((label) => spendLabel.test(label));
  expect(screen.getAllByRole("button", { name: (name) => labels.includes(name) }).length).toBeGreaterThan(0);
});

test("Perf: hiệu năng đầu vào lớn trong dòng năm có đổi tiền", async () => {
  const reports = [
    "Khi chợ mở cửa, người bán mang thóc và rau từ các làng ven sông vào phố. Đến giữa buổi, nước dâng sát bậc đá. Vài nhà dời quầy lên cao rồi tiếp tục bán hàng đến chiều.",
    "Người trong xóm góp tre để sửa lại chiếc cầu. Một toán thợ đến từ bên kia sông, làm việc đến lúc con nước rút. Cuối buổi, mọi người mới dắt xe qua cầu về nhà.",
    "Đoàn tàu đến muộn vì mưa lớn. Trong lúc đợi, khách mua cơm và nước ở các hàng quán ven ga. Khi trời ngớt mưa, người gác ga mới báo giờ tàu chạy tiếp.",
  ];
  const entries = Array.from({ length: 5_000 }, (_, i) => create(EntrySchema, {
    eventId: `market_report_${i}`, text: `${reports[i % 3]} ${reports[(i + 1) % 3]}`,
  }));
  const last = "Chợ đóng cửa khi trời tối.";
  entries.push(create(EntrySchema, { text: last }));
  const encoder = new TextEncoder();
  const textBytes = entries.reduce((bytes, entry) => bytes + encoder.encode(entry.text).byteLength, 0);
  expect(textBytes).toBeGreaterThan(2_000_000);

  async function measure(withConversion: boolean) {
    const snapshot = lifeYear(adult, year, yearLine);
    const entry = conversionEntry(reforms[0]);
    snapshot.entries = [...entries, withConversion ? entry : { ...entry, conversion: undefined }];
    await openRun(adult, [snapshot]);
    const start = performance.now();
    // One line per timer step is not what is measured here: finish the year at once ("next decision").
    await tick(20);
    fireEvent.click(screen.getByRole("button", { name: strings.controls.nextDecision }));
    await tick(20);
    const elapsed = performance.now() - start;
    expect(within(feed()).getByText(last)).toBeTruthy();
    cleanup();
    return elapsed;
  }

  const control: number[] = [];
  const updated: number[] = [];
  for (let sample = 0; sample < 3; sample += 1) {
    control.push(await measure(false));
    updated.push(await measure(true));
  }
  const median = (samples: number[]) => samples.sort((a, b) => a - b)[1]!;
  expect(median(updated) / median(control)).toBeLessThanOrEqual(3);
  // The assertion is a ratio, so it holds on any machine; only the wall time grows. Six renders of 5,000 lines take
  // ~1.5 s here but passed 15 s on a 4-vCPU CI runner with every test file running in parallel.
}, 90_000 * Number(import.meta.env.CLV_TIMEOUT_SCALE ?? 1));
