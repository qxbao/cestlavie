import { useState, type ReactNode } from "react";
import type { GameApi } from "../api";
import type { FocusShare, Figure, LifeView } from "../gen/cestlavie/v1/life_pb";
import { label, vi } from "../i18n";
import { compactMoney, compactNumber, nominalMoney } from "../money";
import { StatBars } from "../play/bars";
import { ShareLifeButton } from "../ShareLifeButton";
import { LifeMap, SurvivalCurve } from "../SidePanels";
import type { LifePortraitAppearance } from "../scene/composePortrait";
import { EpitaphButton } from "./EpitaphButton";
import { TurningPoints } from "./TurningPoints";
import { LegacyRadar } from "./LegacyRadar";
import type { Moment } from "./highlights";
import { strings } from "./strings";


function Fact({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="rounded-xl bg-surface-2/60 p-3">
      <dt className="font-pixel text-lg leading-none text-fg-2">{name}</dt>
      <dd className="mt-1 font-display text-lg leading-snug">{children}</dd>
    </div>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section aria-label={title} className="space-y-3">
      <h2 className="border-b border-line pb-1 font-display text-2xl text-son">{title}</h2>
      {children}
    </section>
  );
}

/** "Mai, 34 tuổi · Nam, mất lúc 5 tuổi": one line per child, as they stand at the end of the Life. */
function ChildLines({ kids }: { kids: Figure[] }) {
  if (kids.length === 0) return <p className="text-fg-2">{strings.record.noChildren}</p>;
  return (
    <ul className="grid gap-x-6 gap-y-1 sm:grid-cols-2">
      {kids.map((c) => <li key={c.id} className="border-b border-line/60 py-1">{strings.record.childLine(c.name, c.age, c.alive)}</li>)}
    </ul>
  );
}

/** "Gia đình & bạn bè (45%), Nghề nghiệp (30%) và Học hỏi (15%)": the three Focuses that took the most adult years. */
function adultYearsLine(shares: readonly FocusShare[]): string {
  const total = shares.reduce((sum, f) => sum + f.years, 0);
  const top = shares.slice(0, 3).map((f) => `${f.name} (${Math.round((f.years / total) * 100)}%)`);
  const list = top.length > 1 ? `${top.slice(0, -1).join(", ")} và ${top.at(-1)}` : top[0] ?? "";
  return strings.record.adultYears(list);
}

/** The life record page: facts, Legacy, the life map and survival curve, the people, the moments and sharing. */
export function LifeRecord({ life, moments, features, portrait, onBranch }: {
  life: LifeView; moments: Moment[]; features?: GameApi; portrait?: LifePortraitAppearance;
  /** Opens a "what if" branch made from this Life's turning points. */
  onBranch?: (lifeId: string) => void;
}) {
  const [shareUrl, setShareUrl] = useState<string>();
  const kept = moments.find((m) => m.kind === "kept") ?? moments.find((m) => m.kind === "milestone" || m.kind === "choice");
  const residence = life.residence;
  const money = life.money;
  const unit = money?.currencyUnit || money?.currencySymbol || "";
  const children = life.figures.filter((f) => f.role === "child").length;
  const living = life.figures.filter((f) => f.alive && f.role !== "enemy" && f.role !== "accomplice" && f.role !== "ex").length;
  const pursuit = life.pursuits.find((p) => p.id === life.pursuitMain)?.name;
  const work = life.work;
  const kids = life.figures.filter((f) => f.role === "child");
  const people = life.figures.filter((f) => f.role !== "enemy" || !f.alive).slice(0, 10);
  const worth = money?.netWorth;
  return (
    <div className="mx-auto w-full max-w-4xl space-y-8 p-5 md:p-8">
      <Section title={strings.record.facts}>
        <dl className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          <Fact name={strings.record.occupation}>
            {work?.occupationName
              ? `${work.occupationName}${work.rankName ? ` · ${work.rankName}` : ""}${work.retired ? ` (${strings.record.retired})` : ""}`
              : strings.record.noOccupation}
          </Fact>
          <Fact name={strings.record.residence}>
            {residence?.territoryName ?? life.territoryName}
            {residence?.kind && ` · ${residence.kind === "urban" ? vi.residence.urban : vi.residence.rural}`}
          </Fact>
          <Fact name={vi.chronicle.faith}>{label(vi.faiths, life.faith)}</Fact>
          <Fact name={strings.record.lifespan}>
            {life.birthLifeExpectancy > 0
              ? strings.record.lifespanValue(life.age, Math.round(life.birthLifeExpectancy))
              : `${life.age} ${vi.figures.age}`}
          </Fact>
          <Fact name={strings.record.family}>{strings.record.familyValue(children, living)}</Fact>
          <Fact name={strings.record.wealthLeft}>
            {worth && worth.nominal > 0
              ? <><span title={nominalMoney(worth.nominal, unit)}>{compactMoney(worth.nominal, unit)}</span><small className="block font-sans text-xs text-fg-2">{vi.money.realDollars(compactNumber(worth.real))}</small></>
              : strings.record.noWealth}
          </Fact>
          {money && money.incomeRank > 0 && (
            <Fact name={vi.money.incomeRank}>{vi.money.incomePercentile(String(money.incomeRank))}</Fact>
          )}
          {pursuit && <Fact name={vi.pursuit.title}>{pursuit}</Fact>}
          {life.deeds.length > 0 && <Fact name={strings.record.deeds}>{strings.record.deedsValue(life.deeds.length)}</Fact>}
        </dl>
      </Section>

      {life.legacy && (
        <Section title={strings.record.legacy}>
          <LegacyRadar legacy={life.legacy} />
        </Section>
      )}

      <div className="grid gap-4 md:grid-cols-2">
        {life.lifeHappiness.length > 0 && life.birthLifeExpectancy > 0 && (
          <LifeMap birthYear={life.birthYear} lifeExpectancy={life.birthLifeExpectancy} happiness={life.lifeHappiness}
            age={life.age} sex={life.identity?.sex} place={life.territoryName} />
        )}
        {life.cohortSurvival.length > 1 && <SurvivalCurve survival={life.cohortSurvival} age={life.age} />}
      </div>

      {moments.length > 1 && (
        <Section title={strings.record.memories}>
          <ol className="space-y-3">
            {moments.map((m) => (
              <li key={m.id} className="grid grid-cols-[5.5rem_1fr] gap-3">
                <span className="font-pixel text-xl leading-tight text-son">{m.kind === "kept" && <span aria-label={strings.kinds.kept}>★ </span>}{m.year}<br /><span className="text-fg-2">{vi.sidePanels.age(m.age)}</span></span>
                <p className="font-display text-lg leading-snug">{m.line}</p>
              </li>
            ))}
          </ol>
        </Section>
      )}

      {(kids.length > 0 || life.focusYears.length > 0 || life.age >= 18) && (
        <Section title={strings.record.lookBack}>
          <ChildLines kids={kids} />
          {life.focusYears.length > 0 && <p className="font-display text-lg leading-snug">{adultYearsLine(life.focusYears)}</p>}
        </Section>
      )}

      {people.length > 0 && (
        <Section title={strings.record.people}>
          <ul className="grid gap-x-6 gap-y-1 text-sm sm:grid-cols-2">
            {people.map((f) => (
              <li key={f.id} className="flex justify-between gap-2 border-b border-line/60 py-1">
                <span>{f.name}</span>
                <span className="text-fg-2">
                  {label(vi.roles, f.role)} · {f.age} {vi.figures.age}{f.alive ? "" : ` · ${vi.figures.dead}`}
                </span>
              </li>
            ))}
          </ul>
        </Section>
      )}

      {features && onBranch && <TurningPoints api={features} lifeId={life.lifeId} onBranch={onBranch} />}

      <Section title={strings.record.endStats}>
        <StatBars stats={life.stats} />
      </Section>

      {features && (
        <Section title={strings.record.share}>
          <ShareLifeButton api={features} lifeId={life.lifeId} lifeNo={life.livesLived} displayedYear={life.year} onLink={setShareUrl} />
        </Section>
      )}
      <EpitaphButton data={{
        name: life.identity?.name ?? "", sex: life.identity?.sex ?? "", birthYear: life.birthYear, deathYear: life.year,
        age: life.age, place: life.territoryName, legacy: life.legacy, lotDay: life.lotDay || undefined, url: shareUrl,
        moment: kept && { year: kept.year, line: kept.line }, portrait,
      }} />
    </div>
  );
}
