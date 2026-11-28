import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import type { GameApi } from "./api";
import { vi } from "./i18n";
import { landingText } from "./landing/strings";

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
    : error ? vi.account.sessionFailed : hashFailed ? vi.account.signInFailed : null;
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
    <div className="grid gap-2">
      {session?.signedIn ? (
        <button type="button" className="menu-item" disabled={signOut.isPending} onClick={() => signOut.mutate()}>
          {vi.account.signOut}
        </button>
      ) : session?.providers.map((provider) => (
        <button key={provider} type="button" className="menu-item" disabled={signIn.isPending}
          onClick={() => signIn.mutate(provider)}>
          <span>{vi.account.signIn}</span>
          <span className="text-sm text-fg-2">{vi.account.providers[provider]}</span>
        </button>
      ))}
      {notice && (
        <div role="alert" className="flex items-center gap-2 rounded-xl border border-son bg-surface-2 p-2 text-sm">
          <span className="min-w-0 flex-1">{notice}</span>
          <button type="button" className="btn btn-ghost min-h-8 px-3 py-1" onClick={retry}>{landingText.retry}</button>
          <button type="button" aria-label={vi.dismissHint} className="btn btn-ghost min-h-8 w-8 p-0" onClick={() => setDismissed(failureKey)}>×</button>
        </div>
      )}
    </div>
  );
}
