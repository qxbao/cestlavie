import { BirthMap } from "./BirthMap";
import { useMemo, useState, type CSSProperties } from "react";
import type { LifeView } from "../gen/cestlavie/v1/life_pb";
import { label, vi } from "../i18n";
import { landingText } from "../landing/strings";
import { canChi } from "./canChi";
import { birthText } from "./strings";
import "./birth.css";
import { prefersReducedMotion } from "../readingPreferences";

const placeNames = Object.values(landingText.options.territories);

/** The reel of a lot drawing: filler names, ending on the real result. The order is fixed by the year so a
 *  re-render never reshuffles the drum. */
function reelOf<T>(pool: readonly T[], result: T, seed: number, length = 24): T[] {
  const reel: T[] = [];
  for (let i = 0; i < length - 1; i++) reel.push(pool[(seed * 7 + i * 5 + (i >> 2)) % pool.length]!);
  reel.push(result);
  return reel;
}

function Reel({ items, kind }: { items: readonly (string | number)[]; kind: "place" | "year" }) {
  return (
    <div className={`birth-window birth-window-${kind}`}>
      <ol className="birth-reel" style={{ "--rows": items.length } as CSSProperties}>
        {items.map((item, i) => <li key={i}>{item}</li>)}
      </ol>
    </div>
  );
}

function Seal({ year }: { year: number }) {
  const { stem, branch } = canChi(year);
  return (
    <div className="birth-seal" role="img" aria-label={birthText.sealLabel(stem, branch)}>
      <span className="birth-ink" aria-hidden="true" />
      <svg viewBox="0 0 100 100" aria-hidden="true">
        <defs>
          <filter id="birth-rough" x="-10%" y="-10%" width="120%" height="120%">
            <feTurbulence type="fractalNoise" baseFrequency="0.09" numOctaves="2" seed="4" result="noise" />
            <feDisplacementMap in="SourceGraphic" in2="noise" scale="3.5" />
          </filter>
        </defs>
        <g filter="url(#birth-rough)">
          <circle cx="50" cy="50" r="46" fill="#ae2b1f" />
          <circle cx="50" cy="50" r="40" fill="none" stroke="#f4f0e8" strokeWidth="2.5" />
          <text x="50" y="47" textAnchor="middle" fontFamily="Alegreya, Georgia, serif" fontWeight="700" fontSize="25" fill="#f4f0e8">{stem}</text>
          <text x="50" y="73" textAnchor="middle" fontFamily="Alegreya, Georgia, serif" fontWeight="700" fontSize="25" fill="#f4f0e8">{branch}</text>
        </g>
      </svg>
    </div>
  );
}


interface Fact { name: string; value: string }

function factsOf(life: LifeView): Fact[] {
  const figures = life.figures ?? [];
  const t = birthText.facts;
  const kind = life.residence?.kind;
  const place = kind ? ` · ${kind === "urban" ? vi.residence.urban : kind === "rural" ? vi.residence.rural : kind}` : "";
  const mother = figures.some((f) => f.role === "mother");
  const father = figures.some((f) => f.role === "father");
  const siblings = figures.filter((f) => f.role === "sibling").length;
  // The figure at birth, the same the Life map and the Life record show (the residence facts follow the year on screen).
  const expectancy = life.birthLifeExpectancy || life.residence?.facts?.lifeExpectancy?.value;
  const income = birthText.income(life.incomeFifth);
  const facts: Fact[] = [
    ...(life.territoryName ? [{ name: t.territory, value: `${life.territoryName}${place}` }] : []),
    ...(life.polityName ? [{ name: t.polity, value: life.polityName }] : []),
    ...(life.standing ? [{ name: t.standing, value: birthText.standings[life.standing] ?? life.standing }] : []),
    ...(income ? [{ name: t.household, value: birthText.incomeLine(income) }] : []),
    ...(figures.length ? [{ name: t.family, value: `${birthText.parents(mother, father)} · ${birthText.siblings(siblings)}` }] : []),
    ...(life.faith ? [{ name: t.faith, value: label(vi.faiths, life.faith) }] : []),
    ...(expectancy ? [{ name: t.lifeExpectancy, value: birthText.years(Math.round(expectancy)) }] : []),
  ];
  return facts;
}

/** The birth of a Life: a lot drawing for the Territory and year, then Nam Tào's ledger page unrolls and is
 *  stamped with the Can Chi year, with the facts of the birth. "Bắt đầu Kiếp này" turns the page into play.
 *  The caller holds the clock while this shows. */
export function BirthSequence({ life, onBegin }: { life: LifeView; onBegin: () => void }) {
  const [skipped, setSkipped] = useState(false);
  const [turning, setTurning] = useState(false);
  const [reduced] = useState(() => prefersReducedMotion(true));
  const fast = skipped || reduced;
  const places = useMemo(() => reelOf(placeNames, life.territoryName, life.birthYear), [life.territoryName, life.birthYear]);
  const years = useMemo(() => {
    const pool = Array.from({ length: 226 }, (_, i) => 1850 + i);
    return reelOf(pool, life.birthYear, life.birthYear + 3, 18);
  }, [life.birthYear]);
  const facts = factsOf(life);

  const begin = () => {
    if (turning) return;
    if (reduced) {
      onBegin();
      return;
    }
    setTurning(true);
    window.setTimeout(onBegin, 420);
  };

  return (
    <main className={`birth ${fast ? "birth-fast" : ""} ${turning ? "birth-turning" : ""}`} aria-label={birthText.pageTitle}>
      {!fast && (
        <div className="birth-drum" aria-label={birthText.drumLabel} role="status">
          <p className="birth-drum-title" aria-hidden="true">{birthText.drawing}</p>
          <div className="birth-drum-frame" aria-hidden="true">
            <Reel items={places} kind="place" />
            <Reel items={years} kind="year" />
          </div>
          <button type="button" className="btn btn-ghost birth-skip" onClick={() => setSkipped(true)}>{birthText.skip}</button>
        </div>
      )}
      <div className="birth-book">
        <div className="birth-rod" aria-hidden="true" />
        <div className="birth-unroll">
          <div className="birth-page">
            <header className="birth-head">
              <div>
                <p className="birth-kicker">{birthText.pageTitle}</p>
                <h1 className="birth-name">{life.identity?.name || life.territoryName}</h1>
                <p className="birth-year">{birthText.yearAt(life.birthYear)} · {canChi(life.birthYear).name}</p>
              </div>
              <Seal year={life.birthYear} />
            </header>
            <p className="birth-scribe">{birthText.scribe}</p>
            {life.birthOneIn > 0 && (
              <div className="birth-odds">
                <BirthMap territory={life.territory} label={birthText.mapLabel(life.territoryName)} />
                <p>{birthText.odds(life.birthOneIn, life.territoryName, life.birthYear)}</p>
              </div>
            )}
            <dl className="birth-facts">
              {facts.map((fact, i) => (
                <div key={fact.name} style={{ "--i": i } as CSSProperties}>
                  <dt>{fact.name}</dt>
                  <dd>{fact.value}</dd>
                </div>
              ))}
            </dl>
            <div className="birth-actions">
              <button type="button" className="btn btn-primary birth-begin" onClick={begin}>{birthText.begin}</button>
            </div>
          </div>
        </div>
        <div className="birth-rod" aria-hidden="true" />
      </div>
    </main>
  );
}
