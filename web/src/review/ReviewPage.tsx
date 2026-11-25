import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

/**
 * Dev-only content review page (docs/game-design.md, Content pipeline): lists the cards by bucket, filters
 * by status and sensitivity, shows a card in full and lets a human approve it or flag it with a note.
 * It is only mounted in dev builds (main.tsx) and talks to the dev-only API, which production servers do
 * not register. Its own labels are English: it is a developer tool, not player-facing.
 */
export type ReviewCard = {
  key: string;
  kind: string;
  file: string;
  title: string;
  status: "draft" | "reviewed";
  sensitive: boolean;
  brief: string;
  bucket: string;
  text: string; // the card in Vietnamese: title, text, choices, outcomes
  verdict?: string;
  note?: string;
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

export function ReviewPage({ api = devReviewApi }: { api?: ReviewApi }) {
  const queryClient = useQueryClient();
  const cards = useQuery({ queryKey: ["review-cards"], queryFn: () => api.list() });
  const [bucket, setBucket] = useState("");
  const [status, setStatus] = useState("");
  const [sensitiveOnly, setSensitiveOnly] = useState(false);
  const [selected, setSelected] = useState("");
  const [note, setNote] = useState("");
  const decide = useMutation({
    mutationFn: (v: { action: "approve" | "flag" }) => api.decide(selected, v.action, note),
    onSuccess: () => {
      setNote("");
      return queryClient.invalidateQueries({ queryKey: ["review-cards"] });
    },
  });

  const all = cards.data ?? [];
  const buckets = [...new Set(all.map((c) => c.bucket))].sort();
  const shown = all.filter(
    (c) => (!bucket || c.bucket === bucket) && (!status || c.status === status) && (!sensitiveOnly || c.sensitive),
  );
  const card = all.find((c) => c.key === selected);

  return (
    <main className="mx-auto max-w-5xl p-4">
      <h1 className="text-xl font-bold">Content review (dev)</h1>
      <div className="my-3 flex flex-wrap items-center gap-3">
        <label>
          Bucket{" "}
          <select value={bucket} onChange={(e) => setBucket(e.target.value)}>
            <option value="">all</option>
            {buckets.map((b) => (
              <option key={b} value={b}>
                {b}
              </option>
            ))}
          </select>
        </label>
        <label>
          Status{" "}
          <select value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="">all</option>
            <option value="draft">draft</option>
            <option value="reviewed">reviewed</option>
          </select>
        </label>
        <label>
          <input type="checkbox" checked={sensitiveOnly} onChange={(e) => setSensitiveOnly(e.target.checked)} /> sensitive only
        </label>
        <span>
          {shown.length} of {all.length} cards
        </span>
      </div>
      {cards.error && <p role="alert">{String(cards.error)}</p>}
      <div className="grid grid-cols-2 gap-4">
        <ul aria-label="cards">
          {shown.map((c) => (
            <li key={c.key}>
              <button type="button" className={c.key === selected ? "font-bold" : ""} onClick={() => setSelected(c.key)}>
                {c.key} — {c.title} [{c.status}
                {c.sensitive ? ", sensitive" : ""}]
              </button>
            </li>
          ))}
        </ul>
        {card && (
          <section aria-label="card">
            <h2 className="font-bold">
              {card.key} ({card.kind}, {card.status}
              {card.sensitive ? ", sensitive" : ""})
            </h2>
            <p className="text-sm">
              {card.file} · bucket {card.bucket}
            </p>
            <pre className="whitespace-pre-wrap">{card.text}</pre>
            {card.verdict && (
              <p>
                Last human verdict: {card.verdict}
                {card.note ? ` — ${card.note}` : ""}
              </p>
            )}
            <textarea aria-label="note" value={note} onChange={(e) => setNote(e.target.value)} className="block w-full border" />
            <button type="button" disabled={decide.isPending} onClick={() => decide.mutate({ action: "approve" })}>
              Approve
            </button>{" "}
            <button type="button" disabled={decide.isPending || !note.trim()} onClick={() => decide.mutate({ action: "flag" })}>
              Flag
            </button>
            {decide.error && <p role="alert">{String(decide.error)}</p>}
          </section>
        )}
      </div>
    </main>
  );
}
