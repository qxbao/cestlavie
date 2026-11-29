import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { playerError, type GameApi } from "./api";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";
import { Notice } from "./ui/Notice";

const toastMs = 8_000;

/** The account items of the "⋯" menu (ShellMenu): sign in or out. A failure is announced once, with a retry, and goes away
 *  by itself; it never stays on the page as a red line. */
export function AccountControls({ api }: { api: GameApi }) {
  const { data: session, error, errorUpdatedAt, refetch } = useQuery({ queryKey: ["account"], queryFn: api.session, retry: false });
  const signIn = useMutation({ mutationFn: api.signIn });
  const signOut = useMutation({ mutationFn: api.signOut });
  const [dismissed, setDismissed] = useState<string | null>(null);
  const [hashFailed, setHashFailed] = useState(() => window.location.hash === "#sign-in-failed");

  // Each failure raises its notice once; closing it, retrying or waiting clears it.
  const failure = signIn.isError ? vi.account.signInFailed : signOut.isError ? vi.account.signOutFailed
    : error ? playerError(error, vi.account.sessionFailed) : hashFailed ? vi.account.signInFailed : null;
  const failureKey = failure && `${failure}:${errorUpdatedAt}:${signIn.submittedAt}:${signOut.submittedAt}`;
  const notice = failure && failureKey !== dismissed ? failure : null;
  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setDismissed(failureKey), toastMs);
    return () => clearTimeout(timer);
  }, [notice, failureKey]);

  const retry = () => {
    setHashFailed(false);
    setDismissed(failureKey);
    if (error) void refetch();
    else if (signOut.isError) signOut.mutate();
    else if (signIn.isError && signIn.variables) signIn.mutate(signIn.variables);
  };

  if (!error && !hashFailed && !session?.signedIn && !session?.providers.length) return null;
  return (
    <div className="menu-section" role="group" aria-label={vi.menu.account}>
      <p className="menu-heading" aria-hidden="true">{vi.menu.account}</p>
      {session?.signedIn ? (
        <>
          <p className="menu-note">{vi.account.signedIn}</p>
          <button type="button" className="menu-item" disabled={signOut.isPending} onClick={() => signOut.mutate()}>
            <span className="menu-label"><Icon name="signOut" />{vi.account.signOut}</span>
          </button>
        </>
      ) : (
        <>
          {!!session?.providers.length && <p className="menu-note">{vi.account.why}</p>}
          {session?.providers.map((provider) => (
            <button key={provider} type="button" className="menu-item" disabled={signIn.isPending}
              onClick={() => signIn.mutate(provider)}>
              <span className="menu-label"><Icon name="signIn" />{vi.account.signInWith(vi.account.providers[provider])}</span>
            </button>
          ))}
        </>
      )}
      {notice && (
        <Notice onRetry={retry} onClose={() => setDismissed(failureKey)}>{notice}</Notice>
      )}
    </div>
  );
}
