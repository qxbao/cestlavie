import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { playerError, type GameApi } from "../api";
import { ContextHint } from "../ContextHint";
import { LifeIdentity, SoulIdentity } from "../Identity";
import { vi } from "../i18n";
import { AfterlifeMoneyPanel, BusinessCard, MoneyPanel, nominalFactor } from "../MoneyPanel";
import { portraitCostume } from "../portrait";
import type { ScenePicture } from "../scene/SceneView";
import { ShareLifeButton } from "../ShareLifeButton";
import { CycleMap } from "../CycleMap";
import { FactsPanel, HistoryNotesSwitch, LifeMap, SidePanelLayout, SurvivalCurve } from "../SidePanels";
import { SpendDialog } from "../SpendDialog";
import { BusinessDialog } from "../BusinessDialog";
import type { LifeRun } from "../useLifeRun";
import { DeedsPanel, RealmStatBars, LegacyPanel, SkillBars, StatBars } from "./bars";
import { DecisionCard, Scene } from "./DecisionCard";
import { Feed } from "./Feed";
import { Hud } from "./Hud";
import { FocusChips } from "./FocusChips";
import { FigureList, ImprintList, KarmaList, LivingList, QuestLog, RolePanel, WorkPanel } from "./panels";
import { PathCard } from "./PathCard";
import { realmLight } from "./realmLight";
import { HelpProvider } from "../safety";
import { Stage } from "./Stage";
import { play } from "./strings";
import { TabBar, type Tab } from "./TabBar";
import { RunNotice } from "./RunNotice";
import { ImprintToasts } from "./ImprintToasts";
import { usePlayShortcuts } from "./shortcuts";
import { ShortcutList } from "./ShortcutList";
import "./play.css";
import "./extras.css";
import { Notice } from "../ui/Notice";
import { Icon } from "../ui/icons";

const HOUSEHOLD = new Set(["mother", "father", "sibling", "spouse", "child"]);
const LIFE_TABS: Tab[] = [
  { id: "feed", label: play.lifeTabs.feed, icon: "feed" }, { id: "self", label: play.lifeTabs.self, icon: "self" },
  { id: "family", label: play.lifeTabs.family, icon: "family" }, { id: "world", label: play.lifeTabs.world, icon: "world" },
  { id: "money", label: play.lifeTabs.money, icon: "money" },
];
const AFTERLIFE_TABS: Tab[] = [
  { id: "feed", label: play.afterlifeTabs.feed, icon: "feed" }, { id: "soul", label: play.afterlifeTabs.soul, icon: "soul" },
  { id: "quests", label: play.afterlifeTabs.quests, icon: "quests" }, { id: "living", label: play.afterlifeTabs.living, icon: "living" },
  { id: "money", label: play.afterlifeTabs.money, icon: "money" },
];

/** The play screen of a Life or an Afterlife (docs/ui-design.md §5–6): one page scroll, a sticky HUD, tabs below
 *  1024 px and three columns from 1024 px. Every tab stays in the DOM; CSS hides the inactive ones on mobile. */
export function PlayScreen({ run, features, online, onChronicle }: { run: LifeRun; features?: GameApi; online: boolean; onChronicle?: () => void }) {
  const root = useRef<HTMLDivElement>(null);
  const [showHistoryNotes, setShowHistoryNotes] = useState(false);
  const [tab, setTab] = useState("feed");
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
  const moneyUnit = money?.currencyUnit || money?.currencySymbol || "";
  const investments = inLife ? now ? now.investments : snapshot?.investments : undefined;
  const work = inLife ? now ? now.work : snapshot?.work : undefined;
  const residence = inLife ? now?.residence ?? snapshot?.residence : undefined;
  const wallet = inAfterlife
    ? afterlifeScene ? life.afterlifeMoney : now?.realmId ? life.afterlifeMoney ?? snapshot?.afterlifeMoney : snapshot?.afterlifeMoney
    : undefined;
  // One balance for the panel and the Spend dialog, so they never disagree.
  const walletBalance = wallet ? (afterlifeScene ? wallet.balance : now?.afterlifeMoney ?? wallet.balance) : 0n;
  const afterlifeOptions = afterlifeScene ? life.afterlifeSpending : now ? now.afterlifeSpending : snapshot?.afterlifeSpending;
  const investmentCard = run.decision && investments?.pending && run.decision.eventId === investments.pending.eventId;
  const speaking = run.scene ?? run.decision;
  const stagePicture: ScenePicture = speaking?.picture ?? now?.picture ?? (inAfterlife ? {
    kind: "afterlife",
    realm: now?.realmId || snapshot?.realm?.id || life.realm?.id,
    soul: { role: life.role?.id, rankNo: life.role?.rankNo, ranks: life.role?.ranks },
  } : { kind: "life" });
  // The Life stands in its own scene, among the household the engine sends.
  const scenePicture = stagePicture.kind === "life" ? { ...stagePicture, self: { age, sex: life.identity?.sex } } : stagePicture;
  const stageLine = speaking?.text;
  const stageRealm = life.judgment?.realm === stagePicture.realm ? life.judgment?.realmName
    : life.realm?.id === stagePicture.realm ? life.realm?.name : undefined;
  const portraitResidence = now?.residence ?? (atJudgment ? life.residence : undefined) ?? snapshot?.residence;
  const lifePicture = stagePicture.kind === "life" ? stagePicture : now?.picture;
  const visibleRealm = stagePicture.realm || now?.realmId;
  const identityRealm = visibleRealm && snapshot?.realm?.id === visibleRealm ? snapshot.realm : life.realm ?? snapshot?.realm;
  const portraitSoul = (run.scene ? run.scene.picture : speaking?.picture ?? now?.picture)?.soul;
  const portraitRole = run.scene || now ? life.role : snapshot?.role;

  // The skin follows the Soul: sơn mài lacquer in the Afterlife (tinted by the Realm), giấy điệp paper in a Life.
  const skin = inAfterlife ? "afterlife" : "life";
  const light = inAfterlife ? realmLight(identityRealm) : undefined;
  useLayoutEffect(() => {
    const shell = root.current?.closest(".game-shell");
    if (!shell) return;
    shell.setAttribute("data-skin", skin);
    if (light) shell.setAttribute("data-realm-light", light);
    else shell.removeAttribute("data-realm-light");
    return () => {
      shell.removeAttribute("data-skin");
      shell.removeAttribute("data-realm-light");
    };
  }, [skin, light]);
  const [shownSkin, setShownSkin] = useState(skin);
  const [wash, setWash] = useState(0);
  if (shownSkin !== skin) {
    setShownSkin(skin);
    setWash((n) => n + 1);
  }

  // The big turns of the Life shown on its map: the age of each marriage, child, move or divorce.
  const lifeMarks = useMemo(() => {
    const marks: Record<number, string> = {};
    for (const item of run.feed) {
      if (item.kind === "year" && item.lifeNo === (life.livesLived ?? 0) && item.year.majorKind && item.year.age >= 0) {
        if (vi.sidePanels.mapMarks[item.year.majorKind]) marks[item.year.age] = item.year.majorKind;
      }
    }
    return marks;
  }, [run.feed, life.livesLived]);
  const tabs = inAfterlife ? AFTERLIFE_TABS : LIFE_TABS;
  const active = tabs.some((t) => t.id === tab) ? tab : "feed";
  const pane = (id: string) => (active === id ? "space-y-3" : "hidden space-y-3 lg:block");
  const lifeExpectancy = inLife ? life.birthLifeExpectancy : 0;
  const place = residence ? `${residence.territoryName} · ${residence.kind === "urban" ? vi.residence.urban : vi.residence.rural}` : undefined;
  // The household: the living family Figures, aged to the shown year.
  const passed = Math.max(0, year - (run.roster?.year ?? year));
  const household = inLife ? (run.roster?.figures ?? []).filter((f) => f.alive && !f.apart && HOUSEHOLD.has(f.role)) : [];
  const where = residence ? `${residence.kind === "urban" ? vi.residence.urban : vi.residence.rural} ${residence.territoryName}` : "";
  const caption = inLife ? play.caption.line(where, household.map((f) => f.role)) : undefined;
  // Sổ đời shows the current Life only: from its first year on (its Afterlife years carry the same number).
  const firstOfLife = run.feed.findIndex((item) => item.kind === "year" && item.lifeNo === (life.livesLived ?? 0));
  const currentFeed = useMemo(() => firstOfLife < 0 ? [] : run.feed.slice(firstOfLife), [run.feed, firstOfLife]);
  const canSpend = !run.auto && (money || (wallet && (!run.scene || afterlifeScene)));
  usePlayShortcuts(run, !!canSpend);
  const spendButton = canSpend ? (
    <>
    <ContextHint topic="spend" />
    <button type="button" className="btn btn-outline w-full" disabled={run.skipping} aria-keyshortcuts="S" title={play.shortcuts.hint(vi.money.spend, "S")} onClick={run.openSpending}>
      <Icon name="spend" />{vi.money.spend}
    </button>
    </>
  ) : undefined;
  // "Định hướng" leads the column, above "Quan hệ"; Occupation and Skills fold inside it.
  const pathCard = (
    <PathCard life={life} open={now?.openPursuits ?? []} age={age} busy={run.pursuitBusy} onChange={run.setPursuit} onChoosing={run.holdForPursuit}>
      {!inAfterlife && age >= 6 && <ContextHint topic="pursuit" />}
      {work && (
        <WorkPanel work={work} age={age} busy={run.busy || !!investmentCard} error={run.workError}
          hasOfferCard={run.decision?.eventId === "job_offer"} onAccept={run.acceptJob} onSearch={run.searchForWork}
          owns={(investments?.businesses ?? []).map((business) => business.title)} />
      )}
      {!inAfterlife && <SkillBars skills={now?.skills ?? life.skills ?? {}} />}
    </PathCard>
  );
  // "Định hướng" matters every year, so on a phone it sits on the Sổ đời tab under the Focus chips, before the record
  // (the columns are `display: contents` there, so `order` moves it); on a desktop it leads the right column.
  const pathPane = (
    <div className={`max-lg:order-2 lg:col-span-2 xl:col-span-1 ${active === "feed" ? "" : "hidden lg:block"}`}>{pathCard}</div>
  );
  const menu = (
    <>
      {/* The way back to the home page mid-play (start another Soul, open a different one); a reload keeps this one. */}
      <button type="button" className="menu-item" onClick={run.leave}><span className="menu-label"><Icon name="home" />{vi.cycle.toList}</span></button>
      {/* The past Lives and Afterlives of every Soul, mid-play too (playtest 2026-12-01: five players looked for them in vain). */}
      {onChronicle && (
        <button type="button" className="menu-item" onClick={onChronicle}><span className="menu-label"><Icon name="chronicle" />{vi.chronicle.title}</span></button>
      )}
      {features && (
        <ShareLifeButton key={`${life.lifeId}/${life.livesLived}`} api={features} lifeId={life.lifeId} lifeNo={life.livesLived}
          displayedYear={inLife ? year : life.money?.year ?? life.year} menu />
      )}
      <ShortcutList />
    </>
  );

  return (
    <HelpProvider api={features} territory={life.territory}>
    <div ref={root} className="play-root flex min-h-dvh flex-1 flex-col">
      {wash > 0 && <div key={wash} className="skin-wash" data-to={skin} aria-hidden="true" />}
      <Hud run={run} inAfterlife={inAfterlife} age={age} year={year} name={life.identity?.name} realmName={life.realm?.name}
        kalpa={life.kalpa} place={place} lifeExpectancy={lifeExpectancy} features={features} menu={menu} />
      <main className="mx-auto flex w-full max-w-[1440px] flex-1 flex-col gap-3 px-4 pb-24 pt-3 lg:grid lg:grid-cols-[340px_minmax(0,1fr)] lg:items-start lg:px-6 lg:pb-10 xl:grid-cols-[340px_minmax(0,1fr)_340px]">
        {/* Centre: the scene with its caption, the focus pills, the ledger. */}
        <div className="contents lg:order-2 lg:flex lg:min-w-0 lg:flex-col lg:gap-3">
          <RunNotice notice={run.notice} onDismiss={run.dismissNotice} />
          <ImprintToasts notices={life.notices} />
          <Stage className={active === "feed" ? "" : "max-lg:hidden"} picture={scenePicture} place={caption} household={household.map((f) => play.caption.member(f.name, f.age + passed))} line={stageLine} turn={now?.year} realmName={stageRealm}
            worldScene={run.scene && (run.stage === "end" || run.stage === "kalpa") ? run.stage : undefined} />
          {inAfterlife && <ContextHint topic="afterlife" />}
          {!inAfterlife && life.livesLived === 1 && <ContextHint topic="firstLife" />}
          {run.scene && (
            <Scene scene={run.scene} life={life} autoPick={run.autoPick} busy={run.busy || !online} auto={run.auto} autoChoosing={run.autoChoosing}
              onChoose={run.choose} />
          )}
          {run.decision && !(investmentCard && run.spendingOpen) && (
            <DecisionCard decision={run.decision} autoPick={run.autoPick} busy={run.busy || !online} auto={run.auto} autoChoosing={run.autoChoosing}
              age={age} year={year} realmYear={inAfterlife ? age : undefined} unit={moneyUnit} onChoose={investmentCard ? run.spend : run.choose} />
          )}
          {run.scene && run.stage === "judgment" && life.legacy && <LegacyPanel legacy={life.legacy} />}
          {run.scene && run.stage === "judgment" && <DeedsPanel deeds={life.deeds ?? []} />}
          {work && (
            <div className={`panel px-4 py-3 max-lg:order-1 ${active === "feed" ? "" : "hidden lg:block"}`}>
              {!inAfterlife && age >= 6 && <ContextHint topic="focus" />}
              <FocusChips work={work} age={age} place={place} auto={run.auto} locked={!!investmentCard} pending={run.pendingFocus} onFocus={run.setFocus} />
              {/* 1in8b keeps "Spend & invest" under the Focus pills: the year's two choices sit together. */}
              {canSpend && (
                <button type="button" className="btn btn-outline mt-3" disabled={run.skipping} onClick={run.openSpending}>
                  <Icon name="spend" />{vi.money.spend}
                </button>
              )}
            </div>
          )}
          <div className={`max-lg:order-3 ${active === "feed" ? "" : "hidden lg:block"}`}>
            <Feed feed={currentFeed} showNotes={showHistoryNotes} revealed={run.revealed} kept={run.kept} onStar={online ? run.toggleMoment : undefined} />
          </div>
        </div>

        {/* Left: the person, the money, then the collapsed path. */}
        <div className="contents lg:order-1 lg:flex lg:min-w-0 lg:flex-col lg:gap-3">
          <div className={pane(inAfterlife ? "soul" : "self")}>
            {life.identity && (inAfterlife
              ? <SoulIdentity name={life.identity.name} soul={portraitSoul} fallbackRole={portraitRole} realm={identityRealm}
                ghostly={stagePicture.kind === "crossing" || !!stagePicture.ghostly || run.decision?.scene === "crossing"} />
              : <LifeIdentity identity={life.identity} birth={{ year: life.birthYear, place: life.territoryName }}
                residence={portraitResidence} work={atJudgment ? now?.work ?? life.work : work} faith={life.faith}
                incomeFifth={life.incomeFifth} facts={run.facts} portrait={{
                age: atJudgment ? life.age : now?.age ?? snapshot?.age ?? life.age,
                work: atJudgment ? now?.work ?? life.work : work,
                ...portraitCostume(lifePicture, portraitResidence?.territory ?? life.territory,
                  atJudgment ? life.year : year, now?.pictureTerritory),
              }} />)}
            {inAfterlife ? <RealmStatBars life={life} values={now?.realmStats} /> : <StatBars stats={now?.stats ?? life.stats} />}
            {inAfterlife && <RolePanel life={life} />}
          </div>
          <div className={pane("money")}>
            {money && <MoneyPanel money={money} investments={investments} action={spendButton} />}
            {wallet && (
              <AfterlifeMoneyPanel
                wallet={wallet}
                balance={walletBalance}
                income={afterlifeScene ? undefined : now?.afterlifeIncome}
                action={spendButton}
              />
            )}
            {investments && ((investments.businesses ?? []).length > 0 || (investments.options ?? []).some((option) => option.plan)) && (
              <BusinessCard businesses={investments.businesses ?? []} maxStakes={investments.maxStakes} unit={moneyUnit}
                factor={nominalFactor(money)} busy={run.busy || !!investmentCard || run.skipping} onOpen={run.openBusiness} />
            )}
          </div>
          <div className={pane(inAfterlife ? "soul" : "self")}>
            {inAfterlife && <ImprintList imprints={life.imprints ?? []} pending={life.pendingImprints ?? []} />}
          </div>
        </div>

        {/* Right: the people, then the world. */}
        <div className="contents lg:order-3 lg:col-span-2 lg:grid lg:min-w-0 lg:grid-cols-2 lg:items-start lg:gap-3 xl:col-span-1 xl:flex xl:flex-col xl:items-stretch">
          {inAfterlife ? (
            <>
              {pathPane}
              <div className={pane("quests")}><QuestLog life={life} /></div>
              <div className={pane("living")}>
                <LivingList living={run.living} starving={life.starving} text={life.starvingText} />
                <FigureList roster={run.roster} year={year} ageless />
              </div>
            </>
          ) : (
            <>
              {pathPane}
              <div className={`${pane("family")} lg:col-span-2 xl:col-span-1`}>
                <FigureList roster={run.roster} year={year} />
                <ImprintList imprints={life.imprints ?? []} pending={life.pendingImprints ?? []} />
                <KarmaList lines={life.karma ?? []} forgotten={life.karmaForgotten ?? 0} />
                {features && <CycleMap api={features} lifeId={life.lifeId} lives={life.livesLived} />}
              </div>
              <div className={`${pane("world")} lg:col-span-2 xl:col-span-1`}>
                {inLife && life.birthLifeExpectancy > 0 && (
                  <SidePanelLayout key={`${life.lifeId}/${life.livesLived}`}>
                    <LifeMap birthYear={life.birthYear} lifeExpectancy={life.birthLifeExpectancy} age={age}
                      happiness={now ? life.lifeHappiness.slice(0, age + 1) : snapshot?.lifeHappiness ?? []}
                      marks={lifeMarks} sex={life.identity?.sex} place={life.territoryName} />
                    {!!life.cohortSurvival?.length && <SurvivalCurve survival={life.cohortSurvival} age={age} />}
                    {residence?.facts && <FactsPanel facts={residence.facts} territoryName={residence.territoryName} />}
                    <HistoryNotesSwitch on={showHistoryNotes} onChange={setShowHistoryNotes} />
                  </SidePanelLayout>
                )}
              </div>
            </>
          )}
        </div>
        {run.error && <Notice floating>{playerError(run.error, vi.lifeActionFailed)}</Notice>}
        {run.spendingError && !run.spendingOpen && <Notice floating>{vi.money.spendError}</Notice>}
      </main>
      <TabBar tabs={tabs} active={active} onSelect={setTab} />
      {online && run.businessOpen && investments && (
        <BusinessDialog
          businesses={investments.businesses ?? []}
          maxStakes={investments.maxStakes}
          unit={moneyUnit}
          factor={nominalFactor(money)}
          saved={money?.savings?.nominal ?? 0}
          explore={(investments.options ?? []).find((option) => option.id === "explore_business")}
          outcome={run.spendOutcome}
          busy={run.busy}
          error={run.spendingError}
          onAction={run.spend}
          onClose={run.closeBusiness}
        />
      )}
      {online && run.spendingOpen && (
        <SpendDialog
          unit={wallet?.name || money?.currencyUnit || money?.currencySymbol || ""}
          income={inAfterlife ? undefined : money?.yearlyIncome?.nominal}
          saved={inAfterlife ? Number(walletBalance) : money?.savings?.nominal ?? 0}
          debt={inAfterlife ? 0 : money?.debt?.nominal ?? 0}
          options={(inAfterlife ? afterlifeOptions : investments?.options) ?? []}
          lifestyle={inAfterlife ? undefined : investments?.lifestyle}
          autos={inAfterlife ? undefined : investments?.autos}
          outcome={run.spendOutcome}
          busy={run.busy}
          error={run.spendingError}
          onSpend={run.spend}
          onClose={run.closeSpending}
        >
          {investmentCard && investments.pending ? (
            <DecisionCard decision={investments.pending} busy={run.busy} onChoose={run.spend} showText unit={moneyUnit} />
          ) : null}
        </SpendDialog>
      )}
    </div>
    </HelpProvider>
  );
}
