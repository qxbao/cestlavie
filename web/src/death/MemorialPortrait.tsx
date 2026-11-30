import { useLayoutEffect, useMemo, useRef } from "react";
import { vi } from "../i18n";
import { blit } from "../scene/blit";
import { composePortrait, type LifePortraitAppearance } from "../scene/composePortrait";

/** The dead Life's portrait in a frame, drained of colour. Its alt text is the same as the play screen's. */
export function MemorialPortrait({ sex, portrait }: { sex: string; portrait: LifePortraitAppearance }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const { age, costume, era, work } = portrait;
  const { occupation, outfit, retired } = work ?? {};
  const frame = useMemo(() => composePortrait({
    kind: "life", sex, age, costume, era,
    work: occupation && outfit ? { occupation, outfit, retired: !!retired } : undefined,
  }), [age, sex, costume, era, occupation, outfit, retired]);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, frame);
  }, [frame]);
  return (
    <canvas ref={canvas} width={96} height={96} role="img" aria-label={vi.identity.lifePortrait(age)}
      className="pixel-image w-16 shrink-0 rounded-lg bg-black outline outline-1 outline-gold/60 [filter:grayscale(0.55)_sepia(0.2)]" />
  );
}
