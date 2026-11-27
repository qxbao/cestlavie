import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";
import { vi } from "../i18n";

/**
 * Dev-only content review page (docs/game-design.md, Content pipeline): lists the cards by file, filters
 * by status, sensitivity and text, lays a card out like an in-game card (choices, outcomes with their
 * share, effects, odds) and lets a human approve it or flag it with a note. It is only mounted in dev
 * builds (main.tsx) and talks to the dev-only API, which production servers do not register.
 * Keyboard: J/K or ↓/↑ move, A approves, F focuses the note to flag.
 */
export type ReviewCard = {
  key: string;
  kind: string;
  file: string;
  title: string;
  status: "draft" | "checked" | "reviewed";
  sensitive: boolean;
  brief: string;
  bucket: string;
  text: string; // the card in Vietnamese, compact (also what the AI reviewer reads)
  body?: CardBody; // the whole card as data
  verdict?: string;
  note?: string;
};

type Odds = { when?: string; mult?: number; why?: string };
type Outcome = {
  weight?: number;
  bad?: boolean;
  text?: string;
  effects?: Record<string, number>;
  skills?: Record<string, number>;
  deeds?: string[];
  odds?: Odds[];
  then?: string;
};
type Choice = { id?: string; label?: string; outcomes?: Outcome[] };
type CardBody = {
  title?: string;
  name?: string;
  text?: string;
  source?: string;
  when?: string;
  pursuits?: string[];
  scene?: string[];
  choices?: Choice[];
  outcomes?: Outcome[];
  figure_text?: string;
  refused_text?: string;
  [k: string]: unknown;
};

export type ReviewApi = {
  list(): Promise<ReviewCard[]>;
  decide(key: string, action: "approve" | "flag", note: string): Promise<ReviewCard>;
};

export const devReviewApi: ReviewApi = {
  async list() {
    const res = await fetch("/dev/review/cards");
    if (!res.ok) throw new Error(await res.text());
    return (await res.json()) as ReviewCard[];
  },
  async decide(key, action, note) {
    const res = await fetch("/dev/review/decision", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ key, action, note }),
    });
    if (!res.ok) throw new Error(await res.text());
    return (await res.json()) as ReviewCard;
  },
};

/** Afterlife (Cosmology) stats are named in content; the sample Cosmology's names, for reviewers. */
const afterlifeStats: Record<string, string> = { essence: "Hồn lực", merit: "Công đức", memory: "Ký ức tiền kiếp" };

const statLabel = (k: string): string =>
  (vi.stats as Record<string, string>)[k] ?? (vi.skills as Record<string, string>)[k] ?? afterlifeStats[k] ?? k;

/** A serif stack with complete Vietnamese glyphs (Georgia breaks stacked diacritics on Windows). */
const cardFont = { fontFamily: '"Noto Serif", "Times New Roman", "Liberation Serif", serif' };

/** The release-gate group of a card (server review.Group): its brief bucket, or its file. */
const groupOf = (c: ReviewCard) =>
  c.bucket && c.bucket !== "unbucketed" ? c.bucket : c.file.replace(/^.*\//, "").replace(/\.ya?ml$/, "");

/** Share of a group a human must approve (server review.SampleShare). */
const SAMPLE_SHARE = 0.2;

/** A stable pseudo-random order, so the same sample comes back after a reload. */
const hash = (s: string) => [...s].reduce((h, ch) => (Math.imul(h, 31) + ch.charCodeAt(0)) | 0, 7);

/** The cards a human still has to read in a group: every sensitive card, plus enough others to reach the sample. */
function sampleOf(list: ReviewCard[]): Set<string> {
  const need = Math.ceil(SAMPLE_SHARE * list.length) - list.filter((c) => c.status === "reviewed" && !c.sensitive).length;
  const pending = list.filter((c) => c.status !== "reviewed" && !c.sensitive).sort((a, b) => hash(a.key) - hash(b.key));
  return new Set([
    ...list.filter((c) => c.sensitive && c.status !== "reviewed").map((c) => c.key),
    ...pending.slice(0, Math.max(0, need)).map((c) => c.key),
  ]);
}

export function ReviewPage({ api = devReviewApi }: { api?: ReviewApi }) {
  const queryClient = useQueryClient();
  const cards = useQuery({ queryKey: ["review-cards"], queryFn: () => api.list() });
  const [status, setStatus] = useState<"pending" | "reviewed" | "">("pending");
  const [sampleGroup, setSampleGroup] = useState("");
  const [sensitiveOnly, setSensitiveOnly] = useState(false);
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState("");
  const [note, setNote] = useState("");
  const noteRef = useRef<HTMLTextAreaElement>(null);

  const all = useMemo(() => cards.data ?? [], [cards.data]);
  const q = search.trim().toLowerCase();
  // Every group of the release gate (unfiltered), and the sample each one still needs from a human.
  const allGroups = useMemo(() => {
    const m = new Map<string, ReviewCard[]>();
    for (const c of all) m.set(groupOf(c), [...(m.get(groupOf(c)) ?? []), c]);
    return m;
  }, [all]);
  const samples = useMemo(() => new Map([...allGroups].map(([g, list]) => [g, sampleOf(list)])), [allGroups]);
  const shown = useMemo(
    () =>
      all.filter(
        (c) =>
          (status === "" || (status === "pending" ? c.status !== "reviewed" : c.status === status)) &&
          (!sampleGroup || (groupOf(c) === sampleGroup && samples.get(sampleGroup)?.has(c.key))) &&
          (!sensitiveOnly || c.sensitive) &&
          (!q || c.key.toLowerCase().includes(q) || c.title.toLowerCase().includes(q) || c.text.toLowerCase().includes(q)),
      ),
    [all, status, sampleGroup, samples, sensitiveOnly, q],
  );
  const groups = useMemo(() => {
    const m = new Map<string, ReviewCard[]>();
    for (const c of shown) m.set(groupOf(c), [...(m.get(groupOf(c)) ?? []), c]);
    return [...m.entries()];
  }, [shown]);
  const card = all.find((c) => c.key === selected) ?? shown[0];
  const index = card ? shown.findIndex((c) => c.key === card.key) : -1;

  const reviewed = all.filter((c) => c.status === "reviewed").length;
  const checked = all.filter((c) => c.status === "checked").length;
  const sensitiveLeft = all.filter((c) => c.sensitive && c.status !== "reviewed").length;
  const sampleLeft = [...samples.values()].reduce((n, s) => n + s.size, 0);

  const move = (d: number) => {
    if (!shown.length) return;
    const next = shown[Math.min(shown.length - 1, Math.max(0, index + d))];
    if (!next) return;
    setSelected(next.key);
    setNote("");
  };

  const decide = useMutation({
    mutationFn: (v: { action: "approve" | "flag" }) => api.decide(card!.key, v.action, note),
    onSuccess: async () => {
      // Go on to the next card of the list as it was, so the reviewer keeps their place.
      const next = shown[index + 1] ?? shown[index - 1];
      setNote("");
      setSelected(next && next.key !== card?.key ? next.key : "");
      await queryClient.invalidateQueries({ queryKey: ["review-cards"] });
    },
  });
  const canFlag = !!card && !decide.isPending && note.trim() !== "";

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLInputElement;
      if (typing) {
        if (e.key === "Escape") (e.target as HTMLElement).blur();
        return;
      }
      if (e.key === "j" || e.key === "ArrowDown") {
        e.preventDefault();
        move(1);
      } else if (e.key === "k" || e.key === "ArrowUp") {
        e.preventDefault();
        move(-1);
      } else if (e.key === "a" && card && !decide.isPending) {
        decide.mutate({ action: "approve" });
      } else if (e.key === "f") {
        e.preventDefault();
        noteRef.current?.focus();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  return (
    <main className="flex h-screen flex-col bg-stone-950 text-stone-200">
      <header className="border-b border-stone-800 px-5 py-3">
        <div className="flex flex-wrap items-baseline gap-x-6 gap-y-1">
          <h1 className="text-lg font-semibold text-stone-100">Duyệt nội dung</h1>
          <span className="text-sm text-stone-400">
            {reviewed}/{all.length} thẻ đã duyệt · {checked} đã qua AI
            <span className="ml-2 text-amber-200">· còn {sampleLeft} thẻ phải đọc trước khi phát hành</span>
            {sensitiveLeft > 0 && <span className="ml-2 text-rose-300">(trong đó {sensitiveLeft} nhạy cảm)</span>}
          </span>
          <span className="ml-auto hidden text-xs text-stone-500 md:inline">
            <Kbd>J</Kbd>/<Kbd>K</Kbd> chuyển thẻ · <Kbd>A</Kbd> duyệt · <Kbd>F</Kbd> gắn cờ · <Kbd>Esc</Kbd> thoát ô nhập
          </span>
        </div>
        <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-stone-800" aria-hidden>
          <div
            className="h-full bg-emerald-500 transition-all"
            style={{ width: `${reviewed + sampleLeft ? (100 * reviewed) / (reviewed + sampleLeft) : 100}%` }}
          />
        </div>
      </header>

      {cards.error && (
        <p role="alert" className="m-4 rounded border border-rose-800 bg-rose-950 p-3 text-rose-200">
          Không tải được danh sách thẻ: {String(cards.error)}
        </p>
      )}

      <div className="flex min-h-0 flex-1">
        <aside className="flex w-80 shrink-0 flex-col border-r border-stone-800">
          <div className="space-y-2 border-b border-stone-800 p-3">
            <input
              type="search"
              aria-label="Tìm"
              placeholder="Tìm theo mã, tiêu đề, nội dung…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="w-full rounded bg-stone-900 px-2.5 py-1.5 text-sm outline-none ring-1 ring-stone-700 placeholder:text-stone-500 focus:ring-amber-500"
            />
            <div className="flex items-center gap-1 text-xs" role="group" aria-label="Trạng thái">
              {(
                [
                  ["pending", "Chờ duyệt"],
                  ["reviewed", "Đã duyệt"],
                  ["", "Tất cả"],
                ] as const
              ).map(([v, label]) => (
                <button
                  key={label}
                  type="button"
                  aria-pressed={status === v}
                  onClick={() => {
                    setStatus(v);
                    setSampleGroup("");
                  }}
                  className={`rounded px-2 py-1 ${status === v ? "bg-stone-700 text-stone-100" : "text-stone-400 hover:bg-stone-800"}`}
                >
                  {label}
                </button>
              ))}
              <label className="ml-auto flex items-center gap-1 text-stone-400">
                <input type="checkbox" checked={sensitiveOnly} onChange={(e) => setSensitiveOnly(e.target.checked)} />
                Nhạy cảm
              </label>
            </div>
            <p className="text-xs text-stone-500">
              {shown.length} / {all.length} thẻ
              {sampleGroup && (
                <button type="button" onClick={() => setSampleGroup("")} className="ml-2 text-amber-300 hover:underline">
                  · đang xem mẫu của {sampleGroup} (bỏ lọc)
                </button>
              )}
            </p>
          </div>
          <nav aria-label="Danh sách thẻ" className="flex-1 overflow-y-auto pb-6">
            {groups.map(([group, list]) => (
              <section key={group}>
                <h2 className="sticky top-0 flex items-center bg-stone-950/95 px-3 pb-1 pt-3 text-[11px] font-semibold uppercase tracking-wider text-stone-500">
                  <span>
                    {group} <span className="font-normal">({list.length})</span>
                  </span>
                  {(samples.get(group)?.size ?? 0) > 0 && sampleGroup !== group && (
                    <button
                      type="button"
                      onClick={() => setSampleGroup(group)}
                      title="Chỉ hiện các thẻ người phải đọc: thẻ nhạy cảm và mẫu ngẫu nhiên 20% của nhóm"
                      className="ml-auto rounded bg-amber-900/50 px-1.5 py-0.5 normal-case tracking-normal text-amber-200 hover:bg-amber-800/60"
                    >
                      Mẫu 20% · {samples.get(group)?.size}
                    </button>
                  )}
                </h2>
                <ul>
                  {list.map((c) => (
                    <li key={c.key}>
                      <button
                        type="button"
                        onClick={() => {
                          setSelected(c.key);
                          setNote("");
                        }}
                        aria-current={c.key === card?.key}
                        className={`flex w-full items-start gap-2 px-3 py-1.5 text-left text-sm ${
                          c.key === card?.key ? "bg-stone-800 text-stone-100" : "text-stone-300 hover:bg-stone-900"
                        }`}
                      >
                        <span
                          className={`mt-1.5 h-2 w-2 shrink-0 rounded-full ${
                            c.status === "reviewed"
                              ? "bg-emerald-500"
                              : c.verdict === "flag"
                                ? "bg-amber-400"
                                : c.status === "checked"
                                  ? "bg-sky-500"
                                  : "bg-stone-600"
                          }`}
                          aria-hidden
                        />
                        <span className="min-w-0 flex-1">
                          <span className="block truncate">{c.title || c.key}</span>
                          <span className="block truncate font-mono text-[11px] text-stone-500">{c.key}</span>
                        </span>
                        {c.sensitive && <span className="mt-0.5 rounded bg-rose-900/60 px-1 text-[10px] text-rose-200">nhạy cảm</span>}
                      </button>
                    </li>
                  ))}
                </ul>
              </section>
            ))}
            {!cards.isLoading && shown.length === 0 && <p className="p-4 text-sm text-stone-500">Không còn thẻ nào khớp bộ lọc.</p>}
          </nav>
        </aside>

        <section aria-label="Thẻ" className="min-w-0 flex-1 overflow-y-auto">
          {card ? (
            <div className="mx-auto max-w-3xl p-6">
              <div className="mb-3 flex flex-wrap items-center gap-2 text-xs">
                <Chip tone={card.status === "reviewed" ? "green" : card.status === "checked" ? "sky" : "stone"}>
                  {card.status === "reviewed" ? "Đã duyệt" : card.status === "checked" ? "Đã qua AI" : "Bản nháp"}
                </Chip>
                {samples.get(groupOf(card))?.has(card.key) && <Chip tone="amber">Cần người đọc</Chip>}
                {card.sensitive && <Chip tone="rose">Nhạy cảm</Chip>}
                <Chip tone="stone">{card.kind === "history_note" ? vi.sidePanels.historyNotes : card.kind}</Chip>
                <span className="font-mono text-stone-500">
                  {card.file} · {card.key}
                </span>
                <span className="ml-auto text-stone-500">
                  {index + 1}/{shown.length}
                </span>
              </div>

              <CardView card={card} />

              {card.verdict && (
                <p className={`mt-4 rounded border p-3 text-sm ${card.verdict === "flag" ? "border-amber-800 bg-amber-950/40 text-amber-200" : "border-stone-700 text-stone-300"}`}>
                  Lần duyệt trước: {card.verdict === "flag" ? "gắn cờ" : "duyệt"}
                  {card.note ? ` — ${card.note}` : ""}
                </p>
              )}

              <div className="sticky bottom-0 mt-6 border-t border-stone-800 bg-stone-950 pb-4 pt-4">
                <textarea
                  ref={noteRef}
                  aria-label="Ghi chú"
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  placeholder="Ghi chú (bắt buộc khi gắn cờ): sai chính tả, sai lịch sử, giọng văn, hệ quả vô lý…"
                  rows={2}
                  className="w-full rounded bg-stone-900 p-2.5 text-sm outline-none ring-1 ring-stone-700 placeholder:text-stone-500 focus:ring-amber-500"
                />
                <div className="mt-2 flex items-center gap-2">
                  <button
                    type="button"
                    disabled={decide.isPending}
                    onClick={() => decide.mutate({ action: "approve" })}
                    className="rounded bg-emerald-600 px-4 py-2 text-sm font-semibold text-white hover:bg-emerald-500 disabled:opacity-40"
                  >
                    Duyệt
                  </button>
                  <button
                    type="button"
                    disabled={!canFlag}
                    onClick={() => decide.mutate({ action: "flag" })}
                    className="rounded bg-amber-600 px-4 py-2 text-sm font-semibold text-stone-950 hover:bg-amber-500 disabled:opacity-40"
                  >
                    Gắn cờ
                  </button>
                  <span className="ml-2 text-xs text-stone-500">Duyệt xong sẽ tự chuyển sang thẻ kế tiếp.</span>
                </div>
                {decide.error && (
                  <p role="alert" className="mt-2 text-sm text-rose-300">
                    {String(decide.error)}
                  </p>
                )}
              </div>
            </div>
          ) : (
            <p className="p-8 text-stone-500">{cards.isLoading ? "Đang tải…" : "Chọn một thẻ ở cột bên trái."}</p>
          )}
        </section>
      </div>
    </main>
  );
}

/** The card laid out like an in-game decision card, plus what a reviewer needs to judge it. */
function CardView({ card }: { card: ReviewCard }) {
  const b = card.body;
  if (!b) return <pre className="whitespace-pre-wrap rounded bg-stone-900 p-4 text-sm">{card.text}</pre>;
  return (
    <article className="rounded-lg border border-stone-700 bg-stone-900 p-5">
      <h2 style={cardFont} className="text-2xl text-stone-100">{b.title ?? b.name ?? (card.kind === "history_note" ? vi.sidePanels.historyNotes : card.title)}</h2>
      {b.text && (
        <p style={cardFont} className="mt-2 text-lg leading-relaxed text-stone-200">
          {b.text}
        </p>
      )}
      {b.figure_text && <Extra label="Khi có nhân vật">{b.figure_text}</Extra>}
      {b.refused_text && <Extra label="Khi bị từ chối">{b.refused_text}</Extra>}

      <dl className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-stone-400">
        {b.when && (
          <Meta label="Điều kiện">
            <code className="text-stone-300">{b.when}</code>
          </Meta>
        )}
        {b.pursuits && <Meta label="Hướng đi">{b.pursuits.join(", ")}</Meta>}
        {b.scene && <Meta label="Cảnh">{b.scene.join(", ")}</Meta>}
        {b.source && <Meta label={vi.sidePanels.source}>{b.source}</Meta>}
        {card.brief && <Meta label="Brief">{card.brief}</Meta>}
      </dl>

      {b.choices?.map((ch, i) => (
        <div key={ch.id ?? i} className="mt-4 rounded border border-stone-700 bg-stone-950/50">
          <div className="border-b border-stone-800 px-3 py-2 font-semibold text-amber-200">▸ {ch.label ?? ch.id}</div>
          <Outcomes list={ch.outcomes} />
        </div>
      ))}
      {!b.choices && b.outcomes && (
        <div className="mt-4 rounded border border-stone-700 bg-stone-950/50">
          <div className="border-b border-stone-800 px-3 py-2 text-xs uppercase tracking-wider text-stone-500">Kết cục tự động</div>
          <Outcomes list={b.outcomes} />
        </div>
      )}
    </article>
  );
}

function Outcomes({ list }: { list?: Outcome[] }) {
  if (!list?.length) return null;
  const total = list.reduce((s, o) => s + (o.weight ?? 1), 0);
  return (
    <ul className="divide-y divide-stone-800">
      {list.map((o, i) => (
        <li key={i} className="px-3 py-2.5">
          <div className="flex gap-3">
            <span className={`w-10 shrink-0 text-right font-mono text-xs ${o.bad ? "text-rose-300" : "text-emerald-300"}`} title="Tỉ lệ gốc, trước khi tính các hệ số">
              {Math.round((100 * (o.weight ?? 1)) / total)}%
            </span>
            <div className="min-w-0 flex-1">
              <p className="text-stone-200">{o.text ?? <span className="italic text-stone-500">(không có lời kể)</span>}</p>
              <div className="mt-1 flex flex-wrap gap-1">
                {Object.entries(o.effects ?? {}).map(([k, v]) => (
                  <Delta key={k} label={statLabel(k)} value={v} invert={k === "heat"} />
                ))}
                {Object.entries(o.skills ?? {}).map(([k, v]) => (
                  <Delta key={k} label={statLabel(k)} value={v} />
                ))}
                {o.deeds?.map((d) => (
                  <Chip key={d} tone="violet">
                    hành vi: {d}
                  </Chip>
                ))}
                {o.then && <Chip tone="stone">→ {o.then}</Chip>}
              </div>
              {o.odds && o.odds.length > 0 && (
                <ul className="mt-1 space-y-0.5 text-xs text-stone-400">
                  {o.odds.map((m, j) => (
                    <li key={j}>
                      ×{m.mult} khi <code className="text-stone-300">{m.when}</code>
                      {m.why && <> — “Vì {m.why}”</>}
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        </li>
      ))}
    </ul>
  );
}

function Delta({ label, value, invert = false }: { label: string; value: number; invert?: boolean }) {
  const good = invert ? value < 0 : value > 0;
  return (
    <span className={`rounded px-1.5 py-0.5 text-xs ${good ? "bg-emerald-950 text-emerald-300" : "bg-rose-950 text-rose-300"}`}>
      {label} {value > 0 ? "+" : ""}
      {value}
    </span>
  );
}

function Chip({ tone, children }: { tone: "green" | "rose" | "stone" | "violet" | "sky" | "amber"; children: React.ReactNode }) {
  const tones = {
    sky: "bg-sky-950 text-sky-300",
    amber: "bg-amber-950 text-amber-300",
    green: "bg-emerald-950 text-emerald-300",
    rose: "bg-rose-950 text-rose-300",
    stone: "bg-stone-800 text-stone-300",
    violet: "bg-violet-950 text-violet-300",
  };
  return <span className={`rounded px-1.5 py-0.5 text-xs ${tones[tone]}`}>{children}</span>;
}

function Meta({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex gap-1">
      <dt className="text-stone-500">{label}:</dt>
      <dd>{children}</dd>
    </div>
  );
}

function Extra({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <p className="mt-2 border-l-2 border-stone-600 pl-3 text-sm text-stone-300">
      <span className="text-xs text-stone-500">{label}: </span>
      {children}
    </p>
  );
}

function Kbd({ children }: { children: React.ReactNode }) {
  return <kbd className="rounded border border-stone-700 bg-stone-900 px-1 font-mono text-[10px] text-stone-300">{children}</kbd>;
}
