// Loại đầu vào: chân dung trong Kiếp theo tuổi và giới tính, tuổi lúc qua đời, chân dung tại Phán xét, Linh hồn giữ Vai trò, hồn lang thang, Linh hồn tại Cửa luân hồi

import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { App } from "./App";
import type { Api } from "./api";
import {
  AdvanceResponseSchema, GetLifeResponseSchema, LifeStatus, LifeViewSchema, YearSchema, type LifeView, type Year,
} from "./gen/cestlavie/v1/life_pb";

const name = "Nguyễn An Bình";
const mortalPicture = {
  kind: "life", setting: "village", era: "old", costume: "viet_old", weather: "rain", time: "day", season: "autumn",
};
const realm = { id: "ten_courts", name: "Thập Điện Diêm Vương", cosmology: "underworld" };
const role = {
  id: "underworld_service", name: "Quan trường cõi âm", rank: "collector", rankName: "Câu hồn sứ",
  rankNo: 3, ranks: 6, reigning: false, travel: ["own", "cosmology", "mortal"],
};
const soulPicture = { kind: "afterlife", realm: realm.id, soul: { role: role.id, rank: role.rank, rankNo: 3, ranks: 6 } };

const living = {
  lifeId: "portrait-life", birthYear: 1852, year: 1921, age: 69, status: LifeStatus.RUNNING, stage: "life",
  territory: "vietnam_north", territoryName: "Miền Bắc", polityName: "Đông Dương thuộc Pháp",
  identity: { name, sex: "female", temperament: "curious", gifts: ["craft"] },
} satisfies MessageInitShape<typeof LifeViewSchema>;
const judgment = {
  ...living, year: 1922, age: 70, status: LifeStatus.DEAD, stage: "judgment",
  deathLine: "Bạn qua đời trong giấc ngủ.",
  pending: {
    eventId: "judgment", title: "Phán xét", text: "Cán cân dừng lại.", choices: [{ id: "continue", label: "Bước tiếp" }],
    picture: { kind: "afterlife", realm: realm.id, focal: "throne" },
  },
} satisfies MessageInitShape<typeof LifeViewSchema>;

function open(life: LifeView, batch: Year[]) {
  const unexpected = async () => { throw new Error("Unexpected RPC in portrait probe"); };
  const api = {
    getLife: async () => create(GetLifeResponseSchema, { life }),
    advance: async () => create(AdvanceResponseSchema, { life, years: batch }),
    createGuestSoul: unexpected,
    startLife: unexpected,
    choose: unexpected,
    setPursuit: unexpected,
    actOnWork: unexpected,
    listSouls: unexpected,
    getChronicle: unexpected, getCycleMap: unexpected, getDailyLot: unexpected, getTurningPoints: unexpected, branchSoul: unexpected, getCohort: unexpected, getCohortPrivacy: unexpected, setCohortPrivacy: unexpected, starMoment: unexpected, deleteSoul: unexpected, restartSoul: unexpected, getImprintBook: unexpected,
  } satisfies Api;
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <App api={api} initialLifeId={life.lifeId} msPerYear={25} />
    </QueryClientProvider>,
  );
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

test("Chân dung trong Kiếp theo tuổi và giới tính, lúc qua đời và tại Phán xét, Linh hồn có Vai trò, hồn lang thang và Cửa luân hồi", async () => {
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
  vi.stubGlobal("ResizeObserver", class {
    observe() {}
    unobserve() {}
    disconnect() {}
  });
  for (const { age, sex, year, costume } of [
    { age: 7, sex: "male", year: 1859, costume: "viet_old" },
    { age: 15, sex: "female", year: 1867, costume: "viet_old" },
    { age: 32, sex: "male", year: 1987, costume: "viet_modern" },
    { age: 69, sex: "female", year: 1921, costume: "viet_old" },
  ]) {
    const life = create(LifeViewSchema, { ...living, birthYear: year - age, year, age, identity: { ...living.identity, sex } });
    const lifeView = open(life, [create(YearSchema, {
      year, age, picture: {
        ...mortalPicture, costume, setting: costume === "viet_modern" ? "city" : "village",
        era: costume === "viet_modern" ? "modern" : "old",
      }, entries: [{ text: "Trời trở mưa từ sáng." }],
    })]);
    await screen.findByText("Trời trở mưa từ sáng.");
    expect.soft(screen.queryByRole("img", { name: `Chân dung của bạn, ${age} tuổi` }), `portrait at age ${age}`).not.toBeNull();
    lifeView.unmount();
  }

  const deathView = open(create(LifeViewSchema, judgment), [create(YearSchema, {
    year: 1922, age: 70, died: true, picture: mortalPicture, entries: [{ text: judgment.deathLine }],
  })]);
  const deathScreen = await screen.findByRole("main", { name: "Màn hình chết" });
  expect.soft(within(deathScreen).queryByRole("img", { name: "Chân dung của bạn, 70 tuổi" }), "portrait at death").not.toBeNull();
  fireEvent.click(within(deathScreen).getByRole("button", { name: "Vào Phán xét" }));
  await screen.findByRole("dialog", { name: "Phán xét" });
  expect.soft(screen.queryByRole("img", { name: "Chân dung của bạn, 70 tuổi" }), "portrait at Judgment").not.toBeNull();
  deathView.unmount();

  const rankedAlt = "Chân dung Linh hồn của bạn: Quan trường cõi âm, bậc Câu hồn sứ";
  const wandererAlt = "Chân dung Linh hồn của bạn: hồn lang thang";
  const subtitle = /Âm phủ(?:\s+[–-]\s+Lục Đạo)?\s+·\s+Thập Điện Diêm Vương/i;
  for (const variant of [
    { label: "ranked Soul in the Afterlife", stage: "afterlife", role, alt: rankedAlt, picture: soulPicture },
    { label: "wandering Soul in the Afterlife", stage: "afterlife", alt: wandererAlt, picture: { ...soulPicture, soul: {} } },
    { label: "ranked Soul at the Rebirth Gate", stage: "gate", role, alt: rankedAlt, picture: soulPicture },
  ]) {
    const atGate = variant.stage === "gate";
    const year = variant.role ? 34 : 2;
    const pending = atGate ? {
      eventId: "gate", title: "Cửa luân hồi", text: "Một Kiếp mới đang chờ.", picture: variant.picture,
      choices: [{ id: "stay", label: "Ở lại thêm" }],
    } : {
      eventId: "long_corridor", title: "Hành lang dài", text: "Cuối hành lang có ánh đèn.", picture: variant.picture,
      choices: [{ id: "keep_walking", label: "Bước tới" }],
    };
    const snapshot = create(LifeViewSchema, {
      ...judgment, stage: variant.stage, status: LifeStatus.RUNNING, year, age: year, realm, role: variant.role, pending,
    });
    const batch = atGate ? [] : [create(YearSchema, {
      year, age: year, realmId: realm.id, picture: variant.picture, decision: pending,
      entries: [{ text: "Bạn đi qua một hành lang dài." }],
    })];
    const view = open(snapshot, batch);
    if (atGate) await screen.findByRole("dialog", { name: "Cửa luân hồi" });
    else await screen.findByText("Bạn đi qua một hành lang dài.");
    expect.soft(screen.queryByRole("img", { name: variant.alt }), variant.label).not.toBeNull();
    expect.soft(screen.queryAllByText(name).length, `${variant.label}: last Life's name`).toBeGreaterThan(0);
    expect.soft(view.container.textContent, `${variant.label}: Cosmology and Realm`).toMatch(subtitle);
    if (variant.role) {
      expect.soft(screen.queryByRole("region", { name: "Vai trò" })?.textContent, variant.label).toContain(variant.role.rankName);
    }
    view.unmount();
  }
});
