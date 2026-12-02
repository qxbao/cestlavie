import "./riskMark.css";

const LEVELS = { low: 1, medium: 2, high: 3, reckless: 4 } as const;
export type RiskLevel = keyof typeof LEVELS;

/** The one look of a risk (a choice's odds, a spend row, a business's closure): a row of four small lozenges, as many
 *  inked as the risk is high, then its word in the same colour. Never a filled chip (docs/ui-design.md "Risk marks"). */
export function RiskMark({ level, children, className = "" }: { level: string; children: string; className?: string }) {
  const n = LEVELS[level as RiskLevel] ?? 1;
  return (
    <span className={`risk-mark ${className}`} data-risk={level}>
      <span className="risk-pips" aria-hidden="true">
        {[1, 2, 3, 4].map((i) => <span key={i} data-on={i <= n || undefined} />)}
      </span>
      {children}
    </span>
  );
}
