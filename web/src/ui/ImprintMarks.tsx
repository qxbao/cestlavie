import type { ImprintEffect } from "../gen/cestlavie/v1/life_pb";
import { imprintEffectLines } from "../play/imprintEffects";
import { label, vi } from "../i18n";
import { Icon } from "./icons";
import "./imprintMarks.css";

/** The one look of an Imprint everywhere (Sổ dấu ấn, the starting-Imprint inventory, the Dấu ấn panel, the toast):
 *  a lacquer seal whose ink is its kind (good jade, bad son red, mixed amber) and whose rim is its rarity (plain,
 *  a silver ring, gold leaf), never a coloured chip. `met={false}` draws the hollow seal of an Imprint not yet met;
 *  `kind="none"` the empty seal of "no Imprint". Decoration: the words beside it carry the meaning. */
export function ImprintSeal({ kind, rarity, met = true, size = "md" }: {
  kind: string; rarity?: string; met?: boolean; size?: "sm" | "md" | "lg";
}) {
  return (
    <span className="im-seal" data-kind={kind} data-rarity={rarity || undefined} data-met={met || undefined} data-size={size}
      aria-hidden="true">
      {kind !== "none" && <Icon name="imprints" className="im-seal-glyph" />}
    </span>
  );
}

/** The kind, rarity and length of an Imprint as one quiet line of words; each word stays whole and only the gaps wrap. */
export function ImprintTags({ kind, rarity, lives, className = "" }: {
  kind?: string; rarity?: string; lives?: number; className?: string;
}) {
  return (
    <span className={`im-tags ${className}`}>
      {kind && <span className="im-kind" data-kind={kind}>{label(vi.afterlife.kinds, kind)}</span>}
      {rarity && <span className="im-rarity" data-rarity={rarity}>{label(vi.afterlife.rarities, rarity)}</span>}
      {lives !== undefined && lives > 0 && <span className="im-lives">{vi.afterlife.imprintLasts(lives)}</span>}
    </span>
  );
}

/** What an Imprint is and does: its text, one line per effect, and where it came from (ADR 0022). */
export function ImprintDetail({ text, effects, origin }: { text: string; effects?: readonly ImprintEffect[]; origin?: string }) {
  const lines = imprintEffectLines(effects ?? []);
  return (
    <div className="im-detail">
      <p className="im-detail-text">{text}</p>
      {lines.length > 0 ? (
        <ul className="im-effects">{lines.map((line) => <li key={line}>{line}</li>)}</ul>
      ) : <p className="im-detail-quiet">{vi.afterlife.book.noEffects}</p>}
      {origin && <p className="im-detail-quiet">{origin}</p>}
    </div>
  );
}
