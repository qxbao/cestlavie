// Loại đầu vào: họ trang phục nghề trong danh mục, kiểu cũ, kiểu hiện đại, quân phục theo bảng màu lãnh thổ, cùng nghề đổi trang phục đã khai báo, thăng bậc, chưa nhận việc, mất việc, nghỉ hưu, nhân vật trong cảnh

import { readFileSync } from "node:fs";
import { create } from "@bufbuild/protobuf";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";
import {
  AdvanceResponseSchema, GetLifeResponseSchema, JobOfferSchema, LifeStatus, LifeViewSchema, WorkViewSchema, YearSchema,
} from "./gen/cestlavie/v1/life_pb";

const army = "army_service";
const catalogue = readFileSync("../content/occupations.yml", "utf8");
const authored = catalogue.split(/^ {2}-\s+id:\s*/mu).slice(1).flatMap((record) => {
  const id = /^\w+/u.exec(record)?.[0];
  const outfit = /^ {4}outfit:\s*["']?([\w-]+)/mu.exec(record)?.[1];
  return id && outfit ? [{ id, outfit }] : [];
});
const soldier = authored.find(({ id }) => id === army) ?? { id: army, outfit: "soldier" };
const representatives = authored.length ? authored.filter((job, i) => authored.findIndex(
  (other) => other.outfit === job.outfit,
) === i) : [
  { id: "rice_farmer", outfit: "farmer" },
  { id: "carpenter", outfit: "worker" },
  { id: "civil_office", outfit: "office" },
  { id: "wholesale_trade", outfit: "trader" },
  soldier,
  { id: "nurse", outfit: "healer" },
  { id: "gang_network", outfit: "underworld" },
  { id: "actor", outfit: "artist" },
];

const north1950 = { year: 1950, territory: "vietnam_north", costume: "viet_modern", era: "old" };
const north1956 = { ...north1950, year: 1956, era: "modern" };
const britain1944 = { year: 1944, territory: "uk", costume: "western_modern", era: "old" };
const frames = new WeakMap<HTMLCanvasElement, Uint8ClampedArray>();
const yearLine = "Chợ mở cửa từ sáng.";

beforeEach(() => {
  vi.stubGlobal("CanvasRenderingContext2D", class {});
  vi.stubGlobal("ResizeObserver", class {
    observe() {}
    unobserve() {}
    disconnect() {}
  });
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(function (this: HTMLCanvasElement) {
    return {
      createImageData: (width: number, height: number) => ({ data: new Uint8ClampedArray(width * height * 4) }),
      putImageData: ({ data }: ImageData) => { frames.set(this, data.slice()); },
    } as unknown as CanvasRenderingContext2D;
  });
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

function work(occupation = "", outfit = "", rank = "", retired = false) {
  return Object.assign(create(WorkViewSchema, { occupation, rank, retired, focus: "balanced" }), { outfit });
}

async function picture(
  setting: typeof north1950,
  shownWork?: ReturnType<typeof work>,
  age = 32,
) {
  const { year, territory, costume, era } = setting;
  const life = create(LifeViewSchema, {
    lifeId: "work-outfit-life", stage: "life", status: LifeStatus.RUNNING,
    year, birthYear: year - age, age, territory,
    identity: { name: "Nguyễn An Bình", sex: "male", temperament: "curious", gifts: ["craft"] },
  });
  const shown = create(YearSchema, {
    year, age, work: shownWork, entries: [{ text: yearLine }],
    picture: {
      kind: "life", setting: territory === "uk" ? "western_street" : "city", era, costume,
      time: "day", weather: "clear", season: "autumn", figures: [{ role: "friend", age: 29 }],
    },
  });
  const unexpected = async () => { throw new Error("Unexpected RPC in work outfit probe"); };
  const api = {
    getLife: async () => create(GetLifeResponseSchema, { life }),
    advance: vi.fn<Api["advance"]>()
      .mockResolvedValue(create(AdvanceResponseSchema, { life }))
      .mockResolvedValueOnce(create(AdvanceResponseSchema, { life, years: [shown] })),
    createGuestSoul: unexpected, startLife: unexpected, choose: unexpected, setPursuit: unexpected,
    actOnWork: unexpected, listSouls: unexpected, getChronicle: unexpected, getCycleMap: unexpected, getDailyLot: unexpected, getTurningPoints: unexpected, branchSoul: unexpected, getCohort: unexpected, getCohortPrivacy: unexpected, setCohortPrivacy: unexpected, starMoment: unexpected, deleteSoul: unexpected, restartSoul: unexpected,
    getImprintBook: unexpected,
  } satisfies Api;
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const view = render(
    <QueryClientProvider client={client}>
      <App api={api} initialLifeId={life.lifeId} msPerYear={10} />
    </QueryClientProvider>,
  );
  try {
    await screen.findByText(yearLine);
    const portrait = screen.getByRole("img", { name: "Chân dung của bạn, " + age + " tuổi" });
    const scene = screen.getAllByRole("img").find((image) => image instanceof HTMLCanvasElement && image !== portrait);
    const pixels = (canvas: Element | undefined) => {
      const data = canvas instanceof HTMLCanvasElement ? frames.get(canvas) : undefined;
      if (!data?.length) throw new Error("Expected the game to draw the Life portrait and diorama");
      return data;
    };
    return { portrait: pixels(portrait), scene: pixels(scene) };
  } finally {
    view.unmount();
    client.clear();
  }
}

const equalPixels = (left: Uint8ClampedArray, right: Uint8ClampedArray) =>
  left.length === right.length && left.every((channel, index) => channel === right[index]);

describe("Life portrait work outfits", () => {
  test.each(representatives)("$outfit: old and modern work clothes replace the costume", async ({ id, outfit }) => {
    const idleOld = await picture(north1950);
    const idleModern = await picture(north1956);
    const active = work(id, outfit, "entry");
    const old = await picture(north1950, active);
    const modern = await picture(north1956, active);

    expect.soft(equalPixels(old.portrait, idleOld.portrait), "old work clothes").toBe(false);
    expect.soft(equalPixels(modern.portrait, idleModern.portrait), "modern work clothes").toBe(false);
    expect.soft(equalPixels(old.portrait, modern.portrait), "the same costume palette has two cuts").toBe(false);
    expect.soft(equalPixels(old.scene, idleOld.scene), "the other Figure keeps the old costume").toBe(true);
    expect(equalPixels(modern.scene, idleModern.scene), "the other Figure keeps the modern costume").toBe(true);
  });

  test("Territory palette tints the same military cut", async () => {
    const active = work(soldier.id, soldier.outfit, "entry");
    const vn = await picture(north1950, active);
    const vnIdle = await picture(north1950);
    const uk = await picture(britain1944, active);
    const ukIdle = await picture(britain1944);
    let differentTint = false;
    for (let i = 0; i < vn.portrait.length; i += 4) {
      if (vn.portrait[i + 3] === 0 || uk.portrait[i + 3] === 0) continue;
      const vnColour = vn.portrait.subarray(i, i + 3);
      const ukColour = uk.portrait.subarray(i, i + 3);
      if (!equalPixels(vnColour, vnIdle.portrait.subarray(i, i + 3)) &&
          !equalPixels(ukColour, ukIdle.portrait.subarray(i, i + 3)) &&
          !equalPixels(vnColour, ukColour)) {
        differentTint = true;
        break;
      }
    }
    expect(differentTint, "pixels changed by the uniform pick up different Territory colours").toBe(true);
  });

  test("promotion keeps the same Occupation outfit", async () => {
    const junior = await picture(north1950, work(soldier.id, soldier.outfit, "entry"));
    const promoted = await picture(north1950, work(soldier.id, soldier.outfit, "lead"));
    expect(equalPixels(junior.portrait, promoted.portrait)).toBe(true);
  });

  test("the declared outfit controls the look of the same Occupation", async () => {
    const other = representatives.find(({ outfit }) => outfit !== soldier.outfit);
    if (!other) throw new Error("Expected two declared outfit styles");
    const uniform = await picture(north1950, work(soldier.id, soldier.outfit, "entry"));
    const changed = await picture(north1950, work(soldier.id, other.outfit, "entry"));
    expect(equalPixels(uniform.portrait, changed.portrait)).toBe(false);
  });

  test.each([
    { name: "job offer without a held job", job: { ...work(), offers: [create(JobOfferSchema, {
      id: soldier.id, name: "Phục vụ trong quân đội", pursuit: "military", sector: "services",
    })] } },
    { name: "lost job with a stale outfit", job: work("", soldier.outfit) },
    { name: "retired worker with a previous Occupation", job: work(soldier.id, soldier.outfit, "lead", true) },
  ])("$name: normal Territory costume", async ({ job }) => {
    const age = job.retired ? 68 : 32;
    const idle = await picture(north1956, undefined, age);
    const fallback = await picture(north1956, job, age);
    expect(equalPixels(idle.portrait, fallback.portrait)).toBe(true);
  });
});
