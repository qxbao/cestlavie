import type { ReactNode } from "react";
import type { GameApi } from "../api";
import type { LifeView } from "../gen/cestlavie/v1/life_pb";
import { label, vi } from "../i18n";
import { compactMoney, compactNumber, nominalMoney } from "../money";
import { StatBars } from "../play/bars";
import { ShareLifeButton } from "../ShareLifeButton";
import { LifeMap, SurvivalCurve } from "../SidePanels";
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

/** The life record page: facts, Legacy, the life map and survival curve, the people, the moments and sharing. */
export function LifeRecord({ life, moments, features }: { life: LifeView; moments: Moment[]; features?: GameApi }) {
  const residence = life.residence;
  const money = life.money;
  const unit = money?.currencyUnit || money?.currencySymbol || "";
  const children = life.figures.filter((f) => f.role === "child").length;
  const living = life.figures.filter((f) => f.alive && f.role !== "enemy" && f.role !== "accomplice" && f.role !== "ex").length;
  const pursuit = life.pursuits.find((p) => p.id === life.pursuitMain)?.name;
  const work = life.work;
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
          <LifeMap birthYear={life.birthYear} lifeExpectancy={life.birthLifeExpectancy} happiness={life.lifeHappiness} />
        )}
        {life.cohortSurvival.length > 1 && <SurvivalCurve survival={life.cohortSurvival} age={life.age} />}
      </div>

      {moments.length > 1 && (
        <Section title={strings.record.memories}>
          <ol className="space-y-3">
            {moments.map((m) => (
              <li key={m.id} className="grid grid-cols-[5.5rem_1fr] gap-3">
                <span className="font-pixel text-xl leading-tight text-son">{m.year}<br /><span className="text-fg-2">{vi.sidePanels.age(m.age)}</span></span>
                <p className="font-display text-lg leading-snug">{m.line}</p>
              </li>
            ))}
          </ol>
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

      <Section title={strings.record.endStats}>
        <StatBars stats={life.stats} />
      </Section>

      {features && (
        <Section title={strings.record.share}>
          <ShareLifeButton api={features} lifeId={life.lifeId} lifeNo={life.livesLived} displayedYear={life.year} />
        </Section>
      )}
    </div>
  );
}
