import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import type { GameApi } from "./api";
import { vi } from "./i18n";
import { landingText } from "./landing/strings";

const toastMs = 8_000;

/** A small menu in the top-right corner: sign in or out. A failure is announced once, with a retry, and goes away
 *  by itself; it never stays on the page as a red line. */
export function AccountControls({ api }: { api: GameApi }) {
  const { data: session, error, errorUpdatedAt, refetch } = useQuery({ queryKey: ["account"], queryFn: api.session, retry: false });
  const signIn = useMutation({ mutationFn: api.signIn });
  const signOut = useMutation({ mutationFn: api.signOut });
  const [open, setOpen] = useState(false);
  const [dismissed, setDismissed] = useState<string | null>(null);
  const menu = useRef<HTMLDivElement>(null);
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

  useEffect(() => {
    if (!open) return;
    const close = (event: Event) => {
      if (event.type === "keydown" ? (event as KeyboardEvent).key === "Escape" : !menu.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", close);
    document.addEventListener("keydown", close);
    return () => {
      document.removeEventListener("pointerdown", close);
      document.removeEventListener("keydown", close);
    };
  }, [open]);

  const retry = () => {
    setHashFailed(false);
    setDismissed(failureKey);
    if (error) void refetch();
    else if (signOut.isError) signOut.mutate();
    else if (signIn.isError && signIn.variables) signIn.mutate(signIn.variables);
  };

  if (!error && !hashFailed && !session?.signedIn && !session?.providers.length) return null;
  const itemClass = "block w-full px-3 py-2 text-left text-sm hover:bg-surface-2 disabled:opacity-50";
  return (
    <div ref={menu} className="relative">
      <button type="button" aria-haspopup="true" aria-expanded={open} onClick={() => setOpen(!open)}
        className="border-2 border-line bg-surface px-3 py-1 text-sm">
        {session?.signedIn ? vi.account.signedIn : vi.account.signIn}
      </button>
      {open && (
        <div role="group" aria-label={vi.account.signIn}
          className="absolute right-0 top-full z-40 mt-1 w-56 border-2 border-line bg-surface shadow-[3px_3px_0_0_var(--color-line)]">
          {session?.signedIn ? (
            <button type="button" className={itemClass} disabled={signOut.isPending} onClick={() => signOut.mutate()}>
              {vi.account.signOut}
            </button>
          ) : session?.providers.map((provider) => (
            <button key={provider} type="button" className={itemClass} disabled={signIn.isPending}
              onClick={() => signIn.mutate(provider)}>
              {vi.account.signIn} · {vi.account.providers[provider]}
            </button>
          ))}
        </div>
      )}
      {notice && (
        <div role="alert" className="absolute right-0 top-full z-50 mt-1 flex w-72 max-w-[calc(100vw-1.5rem)] items-center gap-2 border-2 border-son bg-surface p-2 text-sm shadow-[3px_3px_0_0_var(--color-son)]">
          <span className="flex-1">{notice}</span>
          <button type="button" className="border-2 border-line px-2 py-0.5" onClick={retry}>{landingText.retry}</button>
          <button type="button" aria-label={vi.dismissHint} className="px-1" onClick={() => setDismissed(failureKey)}>×</button>
        </div>
      )}
    </div>
  );
}
