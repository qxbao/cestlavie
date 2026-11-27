import { useMutation, useQuery } from "@tanstack/react-query";
import type { GameApi } from "./api";
import { vi } from "./i18n";

export function AccountControls({ api }: { api: GameApi }) {
  const { data: session, error } = useQuery({ queryKey: ["account"], queryFn: api.session, retry: false });
  const signIn = useMutation({ mutationFn: api.signIn });
  const signOut = useMutation({ mutationFn: api.signOut });
  const failed = signIn.isError || window.location.hash === "#sign-in-failed";
  const buttonClass = "rounded border border-page-border px-3 py-1 disabled:opacity-50";
  if (!error && !failed && !session?.signedIn && !session?.providers.length) return null;
  return (
    <section className="mt-4 space-y-2" aria-label={vi.account.signIn}>
      <div className="flex flex-wrap items-center justify-center gap-2">
        {session?.signedIn ? (
          <>
            <span className="text-sm text-page-ink">{vi.account.signedIn}</span>
            <button type="button" className={buttonClass} disabled={signOut.isPending} onClick={() => signOut.mutate()}>
              {vi.account.signOut}
            </button>
          </>
        ) : session?.providers.map((provider) => (
          <button
            key={provider}
            type="button"
            className={buttonClass}
            disabled={signIn.isPending}
            onClick={() => signIn.mutate(provider)}
          >
            {vi.account.signIn} · {vi.account.providers[provider]}
          </button>
        ))}
      </div>
      {error && <p role="alert" className="text-page-error">{vi.account.sessionFailed}</p>}
      {failed && <p role="alert" className="text-page-error">{vi.account.signInFailed}</p>}
      {signOut.isError && <p role="alert" className="text-page-error">{vi.account.signOutFailed}</p>}
    </section>
  );
}
