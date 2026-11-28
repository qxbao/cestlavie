import { useEffect, useRef, useState } from "react";
import { playerError, type GameApi } from "../api";
import { ContextHint } from "../ContextHint";
import { LifeIdentity, SoulIdentity } from "../Identity";
import { vi } from "../i18n";
import { AfterlifeMoneyPanel, BusinessPanel, MoneyPanel } from "../MoneyPanel";
import { portraitCostume } from "../portrait";
import type { ScenePicture } from "../scene/SceneView";
import { ShareLifeButton } from "../ShareLifeButton";
import { FactsPanel, LifeMap, SidePanelLayout, SurvivalCurve } from "../SidePanels";
import { SpendDialog } from "../SpendDialog";
import { SPEEDS, type LifeRun } from "../useLifeRun";
import { RealmStatBars, LegacyPanel, SkillBars, StatBars } from "./bars";
import { DecisionCard, Scene } from "./DecisionCard";
import { FeedLine } from "./Feed";
import { FigureList, ImprintList, LivingList, PursuitPicker, QuestLog, RolePanel, WorkPanel } from "./panels";
import { Stage } from "./Stage";

/** The play screen of a Life or an Afterlife (docs/ui-design.md §5–6). */
export function PlayScreen({ run, features, online }: { run: LifeRun; features?: GameApi; online: boolean }) {
  const feedRef = useRef<HTMLOListElement>(null);
  const [showHistoryNotes, setShowHistoryNotes] = useState(false);
  useEffect(() => {
    const feed = feedRef.current;
    if (feed) feed.scrollTop = feed.scrollHeight;
  }, [run.feed.length]);
  const now = run.shown;
  const life = run.life!;
  const snapshot = run.snapshot;
  const atJudgment = run.stage === "judgment" && !!run.scene;
  const afterlifeScene = !!run.scene && (run.stage === "gate" || run.stage === "potion");
  const inAfterlife = !!(now?.realmId || snapshot?.realm || (afterlifeScene && life.realm));
  const inLife = !inAfterlife && !run.scene;
  const year = now?.year ?? (inAfterlife ? snapshot?.year ?? 0 : snapshot?.money?.year ?? life.birthYear);
  const age = now?.age ?? (inAfterlife ? year : year - life.birthYear);
  const money = inLife ? now ? now.money : snapshot?.money : undefined;
  const investments = inLife ? now ? now.investments : snapshot?.investments : undefined;
  const work = inLife ? now ? now.work : snapshot?.work : undefined;
  const residence = inLife ? now?.residence ?? snapshot?.residence : undefined;
  const wallet = inAfterlife
    ? afterlifeScene ? life.afterlifeMoney : now?.realmId ? life.afterlifeMoney ?? snapshot?.afterlifeMoney : snapshot?.afterlifeMoney
    : undefined;
  const afterlifeOptions = afterlifeScene ? life.afterlifeSpending : now ? now.afterlifeSpending : snapshot?.afterlifeSpending;
  const investmentCard = run.decision && investments?.pending && run.decision.eventId === investments.pending.eventId;
  const speaking = run.scene ?? run.decision;
  const stagePicture: ScenePicture = speaking?.picture ?? now?.picture ?? (inAfterlife ? {
    kind: "afterlife",
    realm: now?.realmId || snapshot?.realm?.id || life.realm?.id,
    soul: { role: life.role?.id, rankNo: life.role?.rankNo, ranks: life.role?.ranks },
  } : { kind: "life" });
  const stageLine = speaking?.text;
  const stageRealm = life.judgment?.realm === stagePicture.realm ? life.judgment?.realmName
    : life.realm?.id === stagePicture.realm ? life.realm?.name : undefined;
  const portraitResidence = now?.residence ?? (atJudgment ? life.residence : undefined) ?? snapshot?.residence;
  const lifePicture = stagePicture.kind === "life" ? stagePicture : now?.picture;
  const visibleRealm = stagePicture.realm || now?.realmId;
  const identityRealm = visibleRealm && snapshot?.realm?.id === visibleRealm ? snapshot.realm : life.realm ?? snapshot?.realm;
  const portraitSoul = (run.scene ? run.scene.picture : speaking?.picture ?? now?.picture)?.soul;
  const portraitRole = run.scene || now ? life.role : snapshot?.role;
  const notesShown = showHistoryNotes ? new Set<string>() : undefined;
  return (
    <main className="mx-auto flex w-full max-w-4xl flex-1 flex-col gap-4 p-4 md:min-h-0">
      <header className="flex flex-wrap items-center gap-3">
        <button className="rounded border border-page-border px-3 py-1" onClick={run.togglePause}>
          {run.paused ? "Tiếp tục" : "Tạm dừng"}
        </button>
        <button type="button" className="rounded border border-page-border px-3 py-1 disabled:opacity-50"
          disabled={!run.canSkip} onClick={run.skipToDecision}>
          {vi.controls.nextDecision}
        </button>
        {/* Releasing the stop button after pointerdown cancels auto without activating its replacement. */}
        {run.auto ? (
          <button key="stop-auto" type="button" className="rounded bg-amber-500 px-3 py-1 font-medium text-stone-900"
            onClick={run.stopAuto}>
            {vi.controls.stopAuto}
          </button>
        ) : (
          <button key="start-auto" type="button" className="rounded border border-page-border px-3 py-1 disabled:opacity-50"
            disabled={!run.canStartAuto} onClick={run.startAuto}>
            {vi.controls.auto}
          </button>
        )}
        {run.autoChoosing && <span role="status">{vi.controls.autoChoosing}</span>}
        <div className="flex gap-1" role="group" aria-label="Tốc độ">
          {SPEEDS.map((s) => (
            <button
              key={s}
              aria-pressed={run.speed === s}
              className={`rounded px-2 py-1 ${run.speed === s ? "bg-amber-500 text-stone-900" : "border border-page-border"}`}
              onClick={() => run.setSpeed(s)}
            >
              {s}×
            </button>
          ))}
        </div>
        <span className="text-page-muted">
          {inAfterlife
            ? `${life.realm?.name ?? ""} · ${vi.afterlife.yearInRealm} ${year}`
            : `${year} · ${age} tuổi`}
          {life.kalpa > 1 ? ` · ${vi.cycle.kalpa} ${life.kalpa}` : ""}
        </span>
        {residence && (
          <dl className="flex flex-wrap gap-x-2 text-sm text-page-muted">
            <dt>{vi.residence.label}</dt>
            <dd>{residence.territoryName} · {residence.kind === "urban" ? vi.residence.urban : vi.residence.rural}</dd>
          </dl>
        )}
        {inLife && life.birthLifeExpectancy > 0 && (
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={showHistoryNotes} onChange={(event) => setShowHistoryNotes(event.target.checked)} />
            {vi.sidePanels.historyNotes}
          </label>
        )}
        {!run.auto && (money || (wallet && (!run.scene || afterlifeScene))) && (
          <button type="button" className="rounded border border-page-amber-border px-3 py-1 text-page-amber disabled:opacity-50"
            disabled={run.skipping} onClick={run.openSpending}>
            {vi.money.spend}
          </button>
        )}
      </header>
      {features && (
        <ShareLifeButton key={`${life.lifeId}/${life.livesLived}`} api={features} lifeId={life.lifeId} lifeNo={life.livesLived}
          displayedYear={inLife ? year : life.money?.year ?? life.year} />
      )}
      <Stage picture={stagePicture} line={stageLine} turn={now?.year} realmName={stageRealm}
        worldScene={run.scene && (run.stage === "end" || run.stage === "kalpa") ? run.stage : undefined} />
      {inAfterlife && <ContextHint topic="afterlife" />}
      {life.identity && (inAfterlife
        ? <SoulIdentity name={life.identity.name} soul={portraitSoul} fallbackRole={portraitRole} realm={identityRealm}
          ghostly={stagePicture.kind === "crossing" || !!stagePicture.ghostly || run.decision?.scene === "crossing"} />
        : <LifeIdentity identity={life.identity} portrait={{
          age: atJudgment ? life.age : now?.age ?? snapshot?.age ?? life.age,
          work: atJudgment ? now?.work ?? life.work : work,
          ...portraitCostume(lifePicture, portraitResidence?.territory ?? life.territory,
            atJudgment ? life.year : year, now?.pictureTerritory),
        }} />)}
      {inAfterlife ? <RealmStatBars life={life} values={now?.realmStats} /> : <StatBars stats={now?.stats ?? life.stats} />}
      {run.scene && <Scene scene={run.scene} life={life} busy={run.busy || !online} auto={run.auto} onChoose={run.choose} />}
      {run.decision && !(investmentCard && run.spendingOpen) && (
        <DecisionCard decision={run.decision} busy={run.busy || !online} auto={run.auto} onChoose={investmentCard ? run.spend : run.choose} />
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-4 md:min-h-24 md:flex-row">
        <ol ref={feedRef} tabIndex={0} className="max-h-[35svh] min-w-0 shrink-0 space-y-1 overflow-y-auto wrap-anywhere md:max-h-none md:flex-1" aria-label="Dòng năm">
          {run.feed.map((item, i) => {
            const notes = notesShown && item.kind === "year" ? item.year.residence?.historyNotes?.filter((note) => {
              const key = `${item.lifeNo}/${note.id}`;
              if (notesShown.has(key)) return false;
              notesShown.add(key);
              return true;
            }) : undefined;
            return <FeedLine key={i} item={item} notes={notes?.length ? notes : undefined} />;
          })}
        </ol>
        <aside className="w-full min-w-0 shrink-0 space-y-4 wrap-anywhere md:w-72 md:overflow-y-auto">
          {inLife && life.birthLifeExpectancy > 0 && (
            <SidePanelLayout key={`${life.lifeId}/${life.livesLived}`}>
              <LifeMap birthYear={life.birthYear} lifeExpectancy={life.birthLifeExpectancy}
                happiness={now ? life.lifeHappiness.slice(0, age + 1) : snapshot?.lifeHappiness ?? []} />
              {!!life.cohortSurvival?.length && <SurvivalCurve survival={life.cohortSurvival} age={age} />}
              {residence?.facts && <FactsPanel facts={residence.facts} territoryName={residence.territoryName} />}
            </SidePanelLayout>
          )}
          {run.scene && run.stage === "judgment" && life.legacy && <LegacyPanel legacy={life.legacy} />}
          {money && <MoneyPanel money={money} investments={investments} />}
          {wallet && (
            <AfterlifeMoneyPanel
              wallet={wallet}
              balance={afterlifeScene ? wallet.balance : now?.afterlifeMoney ?? wallet.balance}
              income={afterlifeScene ? undefined : now?.afterlifeIncome}
            />
          )}
          {work && (
            <WorkPanel work={work} age={age} busy={run.busy || !!investmentCard} error={run.workError}
              hasOfferCard={run.decision?.eventId === "job_offer"} onAccept={run.acceptJob}
              onSearch={run.searchForWork} onFocus={run.setFocus} />
          )}
          {investments && <BusinessPanel businesses={investments.businesses ?? []} />}
          <PursuitPicker life={life} open={now?.openPursuits ?? []} busy={run.pursuitBusy} onChange={run.setPursuit} />
          {!inAfterlife && <SkillBars skills={now?.skills ?? life.skills ?? {}} />}
          {inAfterlife && <RolePanel life={life} />}
          {inAfterlife && <QuestLog life={life} />}
          {inAfterlife && <LivingList living={run.living} starving={life.starving} />}
          <FigureList roster={run.roster} year={year} />
          <ImprintList imprints={life.imprints ?? []} />
        </aside>
      </div>
      {run.error && <p role="alert" className="text-page-error">{playerError(run.error, vi.lifeActionFailed)}</p>}
      {run.spendingError && !run.spendingOpen && <p role="alert" className="text-page-error">{vi.money.spendError}</p>}
      {online && run.spendingOpen && (
        <SpendDialog
          unit={wallet?.name || money?.currencyUnit || money?.currencySymbol || ""}
          options={(inAfterlife ? afterlifeOptions : investments?.options) ?? []}
          outcome={run.spendOutcome}
          busy={run.busy}
          error={run.spendingError}
          onSpend={run.spend}
          onClose={run.closeSpending}
        >
          {investmentCard && investments.pending ? (
            <DecisionCard decision={investments.pending} busy={run.busy} onChoose={run.spend} showText />
          ) : null}
        </SpendDialog>
      )}
    </main>
  );
}
