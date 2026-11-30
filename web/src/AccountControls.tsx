import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { playerError, type AccountSession, type GameApi } from "./api";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";
import { Notice } from "./ui/Notice";

const toastMs = 8_000;

type Provider = AccountSession["providers"][number];

/** The modal behind the menu's single "Đăng nhập" row: why to sign in, then one button per provider. */
function SignInDialog({ providers, busy, onPick, onClose }: {
  providers: Provider[]; busy: boolean; onPick: (provider: Provider) => void; onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (dialog.showModal) dialog.showModal();
    else dialog.open = true;
    return () => dialog.close?.();
  }, []);
  return createPortal(
    <dialog ref={ref} aria-label={vi.account.chooseProvider} aria-modal="true" className="confirm-dialog m-auto"
      onCancel={(event) => { event.preventDefault(); onClose(); }}
      onClick={(event) => { if (event.target === event.currentTarget) onClose(); }}>
      <h2 className="confirm-title">{vi.account.signIn}</h2>
      <p className="confirm-body">{vi.account.why}</p>
      <div className="signin-providers">
        {providers.map((provider) => (
          <button key={provider} type="button" className="btn btn-ghost signin-provider" disabled={busy} onClick={() => onPick(provider)}>
            <Icon name="signIn" />{vi.account.signInWith(vi.account.providers[provider])}
          </button>
        ))}
      </div>
      <div className="confirm-actions">
        <button type="button" className="btn btn-ghost" onClick={onClose}>{vi.cancel}</button>
      </div>
    </dialog>,
    document.querySelector<HTMLElement>(".game-shell") ?? document.body,
  );
}

/** The account items of the "⋯" menu (ShellMenu): one "Đăng nhập" row that opens the provider picker, or the signed-in
 *  email and "Đăng xuất". A failure is announced once, with a retry, and goes away by itself; it never stays on the page
 *  as a red line. */
export function AccountControls({ api }: { api: GameApi }) {
  const { data: session, error, errorUpdatedAt, refetch } = useQuery({ queryKey: ["account"], queryFn: api.session, retry: false });
  const signIn = useMutation({ mutationFn: api.signIn });
  const signOut = useMutation({ mutationFn: api.signOut });
  const [dismissed, setDismissed] = useState<string | null>(null);
  const [picking, setPicking] = useState(false);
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
          <p className="menu-note wrap-anywhere" title={session.email}>{session.email || vi.account.signedIn}</p>
          <button type="button" className="menu-item" disabled={signOut.isPending} onClick={() => signOut.mutate()}>
            <span className="menu-label"><Icon name="signOut" />{vi.account.signOut}</span>
          </button>
        </>
      ) : (
        !!session?.providers.length && (
          <button type="button" className="menu-item" disabled={signIn.isPending} onClick={() => setPicking(true)}>
            <span className="menu-label"><Icon name="signIn" />{vi.account.signIn}</span>
          </button>
        )
      )}
      {picking && !session?.signedIn && !!session?.providers.length && (
        <SignInDialog providers={session.providers} busy={signIn.isPending} onClose={() => setPicking(false)}
          onPick={(provider) => signIn.mutate(provider, { onError: () => setPicking(false) })} />
      )}
      {notice && (
        <Notice onRetry={retry} onClose={() => setDismissed(failureKey)}>{notice}</Notice>
      )}
    </div>
  );
}
