// Loại đầu vào: đánh dấu một dòng sổ làm kỷ niệm, bỏ dấu, và hết chỗ sau 12 dòng.

import { create } from "@bufbuild/protobuf";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { EntrySchema, YearSchema } from "../gen/cestlavie/v1/life_pb";
import type { FeedItem } from "../useLifeRun";
import { Feed } from "./Feed";

afterEach(cleanup);

const feed: FeedItem[] = [{
  kind: "year", lifeNo: 1,
  year: create(YearSchema, { year: 1920, age: 12, entries: [create(EntrySchema, { text: "Bạn học cách nhóm bếp." })] }),
}];

test("a ledger row can be starred with the keyboard-reachable button, and stars past the limit are refused", () => {
  const onStar = vi.fn();
  const { rerender } = render(<Feed feed={feed} showNotes={false} kept={[]} onStar={onStar} />);
  fireEvent.click(screen.getByRole("button", { name: "Đánh dấu làm kỷ niệm" }));
  expect(onStar).toHaveBeenCalledWith({ lifeNo: 1, year: 1920, age: 12, afterlife: false, text: "Bạn học cách nhóm bếp." });

  const kept = Array.from({ length: 12 }, (_, i) => ({ lifeNo: 1, year: 1900 + i, afterlife: false, text: `Dòng ${i}` }));
  rerender(<Feed feed={feed} showNotes={false} kept={kept} onStar={onStar} />);
  expect((screen.getByRole("button", { name: "Đánh dấu làm kỷ niệm" }) as HTMLButtonElement).disabled).toBe(true);

  rerender(<Feed feed={feed} showNotes={false} kept={[...kept.slice(1), { lifeNo: 1, year: 1920, afterlife: false, text: "Bạn học cách nhóm bếp." }]} onStar={onStar} />);
  expect(screen.getByRole("button", { name: "Bỏ đánh dấu kỷ niệm" }).getAttribute("aria-pressed")).toBe("true");
});
