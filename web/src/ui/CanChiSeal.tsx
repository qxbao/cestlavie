import { useId } from "react";

/** The son-red Can Chi seal (the birth page's and the Sổ Nam Tào page's): a round seal with a ring and the year's two
 *  words, its edge roughened like ink pressed into paper. Decoration: the caller names it for screen readers. */
export function CanChiSeal({ stem, branch, className }: { stem: string; branch: string; className?: string }) {
  const filter = `seal-rough-${useId().replace(/:/g, "")}`;
  return (
    <svg viewBox="0 0 100 100" aria-hidden="true" className={className}>
      <defs>
        <filter id={filter} x="-10%" y="-10%" width="120%" height="120%">
          <feTurbulence type="fractalNoise" baseFrequency="0.09" numOctaves="2" seed="4" result="noise" />
          <feDisplacementMap in="SourceGraphic" in2="noise" scale="3.5" />
        </filter>
      </defs>
      <g filter={`url(#${filter})`}>
        <circle cx="50" cy="50" r="46" fill="#ae2b1f" />
        <circle cx="50" cy="50" r="40" fill="none" stroke="#f4f0e8" strokeWidth="2.5" />
        <text x="50" y="47" textAnchor="middle" fontFamily="Alegreya, Georgia, serif" fontWeight="700" fontSize="25" fill="#f4f0e8">{stem}</text>
        <text x="50" y="73" textAnchor="middle" fontFamily="Alegreya, Georgia, serif" fontWeight="700" fontSize="25" fill="#f4f0e8">{branch}</text>
      </g>
    </svg>
  );
}
