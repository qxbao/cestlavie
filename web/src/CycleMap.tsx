import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { playerError, type Api } from "./api";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";

/**
 * The Cycle map ("Dấu chân luân hồi", docs/game-design.md "Cycle map"): where one Soul (lifeId) or every Soul of the
 * account has been born, by Territory and period, which Faiths it lived and which Realms it reached, with one line
 * naming the rarest birthplace not yet met. Never a score: nothing is counted towards anything. Folded until opened,
 * and fetched only then.
 */
export function CycleMap({ api, lifeId, lives }: { api: Pick<Api, "getCycleMap">; lifeId?: string; lives?: number }) {
  const [open, setOpen] = useState(false);
  const labels = vi.cycleMap;
  const map = useQuery({
    queryKey: ["cycleMap", lifeId ?? "", lives ?? 0],
    queryFn: () => api.getCycleMap({ lifeId: lifeId ?? "" }),
    enabled: open, retry: false,
  });
  const data = map.data;
  const cells = data ? data.territories.length * data.periods.length : 0;
  const met = data ? data.territories.reduce((n, t) => n + t.lives.filter((c) => c > 0).length, 0) : 0;
  const faithsMet = new Map((data?.faiths ?? []).map((f) => [f.id, f.count]));
  return (
    <section aria-label={lifeId ? labels.title : labels.accountTitle} className="panel p-4">
      <details className="fold" onToggle={(e) => setOpen((e.target as HTMLDetailsElement).open)}>
        <summary>
          <span>
            <span className="panel-title block"><Icon name="cycleMap" className="panel-icon" />{lifeId ? labels.title : labels.accountTitle}</span>
            {data && <span className="block text-sm text-fg-2">{labels.summary(data.lives, met, cells)}</span>}
          </span>
        </summary>
        {map.isPending && open && <p className="mt-3 text-sm text-fg-2">…</p>}
        {map.error && <p className="mt-3 text-sm text-fg-2">{playerError(map.error, labels.loadFailed)}</p>}
        {data && (
          <div className="mt-3 space-y-4">
            {data.rarest && <p className="cycle-rarest">{data.rarest}</p>}
            <div>
              <h3 className="cycle-heading">{labels.places}</h3>
              <div className="cycle-grid-scroll">
                <table className="cycle-grid">
                  <thead>
                    <tr>
                      <th scope="col"><span className="sr-only">{labels.territory}</span></th>
                      {data.periods.map((p) => <th key={p} scope="col" title={p}>{labels.shortPeriod(p)}</th>)}
                    </tr>
                  </thead>
                  <tbody>
                    {data.territories.map((t) => (
                      <tr key={t.id}>
                        <th scope="row">{t.name}</th>
                        {t.lives.map((n, i) => {
                          const rarest = t.id === data.rarestTerritory && i === data.rarestPeriod;
                          return (
                            <td key={data.periods[i]} className={n > 0 ? "cycle-met" : rarest ? "cycle-rarest-cell" : undefined}
                              aria-label={`${t.name}, ${data.periods[i]}: ${n > 0 ? labels.livesHere(n) : rarest ? labels.rarestCell : labels.notYet}`}>
                              <span aria-hidden="true">{n > 0 ? n : rarest ? "?" : ""}</span>
                            </td>
                          );
                        })}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
            <div>
              <h3 className="cycle-heading">{labels.faiths}</h3>
              <ul className="cycle-chips">
                {(Object.keys(vi.faiths) as (keyof typeof vi.faiths)[]).map((id) => {
                  const n = faithsMet.get(id) ?? 0;
                  return <li key={id} className={n > 0 ? "cycle-chip cycle-met" : "cycle-chip"}>{vi.faiths[id]}{n > 0 && <b> · {n}</b>}</li>;
                })}
              </ul>
            </div>
            <div>
              <h3 className="cycle-heading">{labels.realms}</h3>
              <div className="space-y-2">
                {data.cosmologies.map((c) => {
                  const reached = c.realms.filter((r) => r.count > 0);
                  const unmet = c.realms.filter((r) => r.count === 0);
                  return (
                    <div key={c.id}>
                      <p className="text-sm"><span className="font-medium">{c.name}</span> <span className="text-fg-2">· {reached.length}/{c.realms.length}</span></p>
                      {reached.length > 0 && (
                        <ul className="cycle-chips mt-1">
                          {reached.map((r) => <li key={r.id} className="cycle-chip cycle-met">{r.name} <b>· {r.count}</b></li>)}
                        </ul>
                      )}
                      {unmet.length > 0 && (
                        <details className="cycle-unmet">
                          <summary>{labels.unmetRealms(unmet.length)}</summary>
                          <ul className="cycle-chips mt-1">{unmet.map((r) => <li key={r.id} className="cycle-chip">{r.name}</li>)}</ul>
                        </details>
                      )}
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        )}
      </details>
    </section>
  );
}
