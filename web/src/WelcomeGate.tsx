import { useEffect, useRef, useState, type ReactNode } from "react";
import { deviceHasSeen, markDeviceSeen } from "./devicePreferences";
import { vi } from "./i18n";

const welcomeKey = "cestlavie.welcome";

export function WelcomeGate({ children }: { children: (openWelcome: () => void) => ReactNode }) {
  const [acknowledged, setAcknowledged] = useState(() => deviceHasSeen(welcomeKey));
  const [reopened, setReopened] = useState(false);
  const showing = !acknowledged || reopened;
  const heading = useRef<HTMLHeadingElement>(null);
  const home = useRef<HTMLDivElement>(null);
  const returningHome = useRef(false);
  useEffect(() => {
    if (showing) {
      heading.current?.focus();
    } else if (returningHome.current) {
      returningHome.current = false;
      home.current?.querySelector<HTMLElement>("main h1")?.focus();
    }
  }, [showing]);

  if (!showing) {
    return <div className="contents" ref={home}>{children(() => setReopened(true))}</div>;
  }

  return (
    <main className="mx-auto w-full max-w-xl space-y-4 px-4 py-6 sm:px-8">
      <h1 className="text-3xl font-semibold">C'est la vie</h1>
      <p>{vi.welcome.intro}</p>
      <h2 ref={heading} tabIndex={-1} className="text-xl font-semibold">{vi.welcome.warning}</h2>
      <p>{vi.welcome.themes}</p>
      <p>{vi.welcome.boundaries}</p>
      <button
        type="button"
        className="rounded bg-amber-500 px-4 py-2 font-medium text-stone-900"
        onClick={() => {
          returningHome.current = true;
          if (!acknowledged) {
            markDeviceSeen(welcomeKey);
            setAcknowledged(true);
          }
          setReopened(false);
        }}
      >
        {acknowledged ? vi.share.home : vi.welcome.acknowledge}
      </button>
    </main>
  );
}
