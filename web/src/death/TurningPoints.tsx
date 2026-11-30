import { useMutation, useQuery } from "@tanstack/react-query";
import { playerError, type Api } from "../api";
import { vi } from "../i18n";
import { Notice } from "../ui/Notice";

/**
 * "Xem lại ngã rẽ" (roadmap proposal 2026-11-29, settled 2026-11-30): the three answers that moved the Life most,
 * each with the card's other choices. Taking one replays the Soul up to that card, answers it otherwise and opens the
 * result as a new Soul (a branch); this Soul is left as it was.
 */
export function TurningPoints({ api, lifeId, onBranch }: {
  api: Pick<Api, "getTurningPoints" | "branchSoul">; lifeId: string; onBranch: (lifeId: string) => void;
}) {
  const labels = vi.turning;
  const points = useQuery({ queryKey: ["turning", lifeId], queryFn: () => api.getTurningPoints({ lifeId }), retry: false });
  const branch = useMutation({
    mutationFn: (args: { action: number; choiceId: string }) => api.branchSoul({ lifeId, ...args }),
    onSuccess: (res) => { if (res.life) onBranch(res.life.lifeId); },
  });
  const list = points.data?.points ?? [];
  if (list.length === 0) return null;
  return (
    <section aria-label={labels.title} className="space-y-3">
      <h2 className="border-b border-line pb-1 font-display text-2xl text-son">{labels.title}</h2>
      <p className="text-sm text-fg-2">{labels.intro}</p>
      <ol className="space-y-3">
        {list.map((p) => (
          <li key={p.action} className="rounded-xl bg-surface-2/60 p-3">
            <p className="font-display text-lg leading-snug">{labels.point(p.age, p.title, p.label)}</p>
            <div className="mt-2 flex flex-wrap gap-2">
              {p.others.map((c) => (
                <button key={c.id} type="button" className="btn btn-outline min-h-8 px-3 py-1 text-sm" disabled={branch.isPending}
                  onClick={() => branch.mutate({ action: p.action, choiceId: c.id })}>
                  {labels.instead(c.label)}
                </button>
              ))}
            </div>
          </li>
        ))}
      </ol>
      {branch.error && <Notice floating onClose={() => branch.reset()}>{playerError(branch.error, labels.failed)}</Notice>}
    </section>
  );
}
