import { useLayoutEffect, useRef, useState } from "react";

/** A segmented switch (the speed control): the options share one track, and a single accent thumb slides to the
 *  chosen one. The thumb is measured from the chosen button, so labels of any width line up. */
export function SpeedSwitch<T extends string | number>({ options, value, onChange, label, format }: {
  options: readonly T[]; value: T; onChange: (value: T) => void; label: string; format: (value: T) => string;
}) {
  const track = useRef<HTMLDivElement>(null);
  const [thumb, setThumb] = useState<{ left: number; width: number } | null>(null);
  useLayoutEffect(() => {
    const measure = () => {
      const button = track.current?.querySelector<HTMLButtonElement>('button[aria-pressed="true"]');
      if (button) setThumb({ left: button.offsetLeft, width: button.offsetWidth });
    };
    measure();
    const observer = typeof ResizeObserver === "function" ? new ResizeObserver(measure) : undefined;
    if (track.current) observer?.observe(track.current);
    return () => observer?.disconnect();
  }, [value]);
  return (
    <div ref={track} className="switch-track" role="group" aria-label={label}>
      {thumb && <span aria-hidden="true" className="switch-thumb" style={{ transform: `translateX(${thumb.left}px)`, width: thumb.width }} />}
      {options.map((option) => (
        <button key={option} type="button" className="switch-option" aria-pressed={option === value} onClick={() => onChange(option)}>
          {format(option)}
        </button>
      ))}
    </div>
  );
}
