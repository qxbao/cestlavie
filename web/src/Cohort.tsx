import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Api } from "./api";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";

/** The Cohort Chronicle (Chronicle.tsx): anonymous figures of other players' Lives of the same birthplace and decade.
 *  Shows nothing for a cohort under five Lives (the server returns zero). */
export function CohortLine({ api, territory, birthYear, place }: {
  api: Pick<Api, "getCohort">; territory: string; birthYear: number; place: string;
}) {
  const cohort = useQuery({
    queryKey: ["cohort", territory, Math.floor(birthYear / 10)],
    queryFn: () => api.getCohort({ territory, birthYear }), enabled: !!territory, retry: false, staleTime: 10 * 60_000,
  });
  const c = cohort.data;
  if (!c || c.lives === 0) return null;
  return (
    <p className="text-sm text-fg-2">
      {vi.cohort.line(c.lives, place, c.decade, c.medianAge, c.realms.map((r) => r.name))}
    </p>
  );
}

/** "Góp vào thống kê đồng lứa" (count my Soul in the cohort figures): a switch for the "⋯" menu (stored with the account, on the server). */
export function CohortPrivacyToggle({ api }: { api: Pick<Api, "getCohortPrivacy" | "setCohortPrivacy"> }) {
  const client = useQueryClient();
  const privacy = useQuery({ queryKey: ["cohortPrivacy"], queryFn: () => api.getCohortPrivacy({}), retry: false });
  const set = useMutation({
    mutationFn: (priv: boolean) => api.setCohortPrivacy({ private: priv }),
    onSuccess: (res) => client.setQueryData(["cohortPrivacy"], res),
  });
  if (!privacy.data) return null;
  const counted = !privacy.data.private;
  return (
    <button type="button" aria-pressed={counted} disabled={set.isPending} onClick={() => set.mutate(counted)} className="menu-item">
      <span className="menu-label"><Icon name="cohort" />{vi.cohort.counted}</span>
      <span aria-hidden="true" className="menu-switch" />
    </button>
  );
}
