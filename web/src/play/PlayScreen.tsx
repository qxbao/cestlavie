import { useLayoutEffect, useRef, useState } from "react";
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
import type { LifeRun } from "../useLifeRun";
import { RealmStatBars, LegacyPanel, SkillBars, StatBars } from "./bars";
import { DecisionCard, Scene } from "./DecisionCard";
import { Feed } from "./Feed";
import { Hud, Toolbar } from "./Hud";
import { FigureList, ImprintList, LivingList, PursuitPicker, QuestLog, RolePanel, WorkPanel } from "./panels";
import { realmLight } from "./realmLight";
import { Stage } from "./Stage";
import { play } from "./strings";
import { TabBar, type Tab } from "./TabBar";
import "./play.css";

const LIFE_TABS: Tab[] = [
  { id: "feed", label: play.lifeTabs.feed }, { id: "self", label: play.lifeTabs.self },
  { id: "family", label: play.lifeTabs.family }, { id: "world", label: play.lifeTabs.world },
  { id: "money", label: play.lifeTabs.money },
];
const AFTERLIFE_TABS: Tab[] = [
  { id: "feed", label: play.afterlifeTabs.feed }, { id: "soul", label: play.afterlifeTabs.soul },
  { id: "quests", label: play.afterlifeTabs.quests }, { id: "living", label: play.afterlifeTabs.living },
  { id: "money", label: play.afterlifeTabs.money },
];

/** The play screen of a Life or an Afterlife (docs/ui-design.md §5–6): one page scroll, a sticky HUD, tabs below
 *  1024 px and three columns from 1024 px. Every tab stays in the DOM; CSS hides the inactive ones on mobile. */
export function PlayScreen({ run, features, online }: { run: LifeRun; features?: GameApi; online: boolean }) {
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

  const tabs = inAfterlife ? AFTERLIFE_TABS : LIFE_TABS;
  const active = tabs.some((t) => t.id === tab) ? tab : "feed";
  const pane = (id: string) => (active === id ? "space-y-3" : "hidden space-y-3 lg:block");
  const sheetUp = !!(run.decision && !(investmentCard && run.spendingOpen)) || !!run.scene;
  const lifeExpectancy = inLife ? life.birthLifeExpectancy : 0;
  const place = residence ? `${residence.territoryName} · ${residence.kind === "urban" ? vi.residence.urban : vi.residence.rural}` : undefined;
  const canSpend = !run.auto && (money || (wallet && (!run.scene || afterlifeScene)));

  return (
    <div ref={root} className="play-root flex min-h-dvh flex-1 flex-col">
      {wash > 0 && <div key={wash} className="skin-wash" data-to={skin} aria-hidden="true" />}
      <Hud run={run} inAfterlife={inAfterlife} age={age} year={year} realmName={life.realm?.name} kalpa={life.kalpa}
        place={place} lifeExpectancy={lifeExpectancy} />
      <main className={`mx-auto flex w-full max-w-[1440px] flex-1 flex-col gap-3 px-3 pt-3 lg:grid lg:grid-cols-[320px_minmax(0,1fr)_340px] lg:items-start lg:gap-5 lg:px-6 lg:pb-8 ${sheetUp ? "pb-[62dvh]" : "pb-20"}`}>
        {/* Centre: the scene, the card, the ledger. */}
        <div className="contents lg:order-2 lg:flex lg:min-w-0 lg:flex-col lg:gap-3">
          <Stage picture={stagePicture} line={stageLine} turn={now?.year} realmName={stageRealm}
            worldScene={run.scene && (run.stage === "end" || run.stage === "kalpa") ? run.stage : undefined} />
          <Toolbar
            spend={canSpend && (
              <button type="button" className="pixel-btn" data-text disabled={run.skipping} onClick={run.openSpending}>
                {vi.money.spend}
              </button>
            )}
            notes={inLife && life.birthLifeExpectancy > 0 && (
              <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" className="size-4 accent-accent" checked={showHistoryNotes}
                  onChange={(event) => setShowHistoryNotes(event.target.checked)} />
                {vi.sidePanels.historyNotes}
              </label>
            )}
          >
            {features && (
              <ShareLifeButton key={`${life.lifeId}/${life.livesLived}`} api={features} lifeId={life.lifeId} lifeNo={life.livesLived}
                displayedYear={inLife ? year : life.money?.year ?? life.year} />
            )}
          </Toolbar>
          {inAfterlife && <ContextHint topic="afterlife" />}
          {run.scene && (
            <Scene scene={run.scene} life={life} busy={run.busy || !online} auto={run.auto} autoChoosing={run.autoChoosing}
              onChoose={run.choose} />
          )}
          {run.decision && !(investmentCard && run.spendingOpen) && (
            <DecisionCard decision={run.decision} busy={run.busy || !online} auto={run.auto} autoChoosing={run.autoChoosing}
              age={age} year={year} onChoose={investmentCard ? run.spend : run.choose} />
          )}
          {run.scene && run.stage === "judgment" && life.legacy && <LegacyPanel legacy={life.legacy} />}
          <div className={active === "feed" ? "" : "hidden lg:block"}>
            <Feed feed={run.feed} showNotes={showHistoryNotes} />
          </div>
        </div>

        {/* Left: the person, then the money. */}
        <div className="contents lg:order-1 lg:flex lg:min-w-0 lg:flex-col lg:gap-3">
          <div className={pane(inAfterlife ? "soul" : "self")}>
            {life.identity && (inAfterlife
              ? <SoulIdentity name={life.identity.name} soul={portraitSoul} fallbackRole={portraitRole} realm={identityRealm}
                ghostly={stagePicture.kind === "crossing" || !!stagePicture.ghostly || run.decision?.scene === "crossing"} />
              : <LifeIdentity identity={life.identity} birth={{ year: life.birthYear, place: life.territoryName }} portrait={{
                age: atJudgment ? life.age : now?.age ?? snapshot?.age ?? life.age,
                work: atJudgment ? now?.work ?? life.work : work,
                ...portraitCostume(lifePicture, portraitResidence?.territory ?? life.territory,
                  atJudgment ? life.year : year, now?.pictureTerritory),
              }} />)}
            {inAfterlife ? <RealmStatBars life={life} values={now?.realmStats} /> : <StatBars stats={now?.stats ?? life.stats} />}
            {inAfterlife && <RolePanel life={life} />}
            {work && (
              <WorkPanel work={work} age={age} busy={run.busy || !!investmentCard} error={run.workError}
                hasOfferCard={run.decision?.eventId === "job_offer"} onAccept={run.acceptJob}
                onSearch={run.searchForWork} onFocus={run.setFocus} />
            )}
            <PursuitPicker life={life} open={now?.openPursuits ?? []} busy={run.pursuitBusy} onChange={run.setPursuit} />
            {!inAfterlife && <SkillBars skills={now?.skills ?? life.skills ?? {}} />}
            {inAfterlife && <ImprintList imprints={life.imprints ?? []} />}
          </div>
          <div className={pane("money")}>
            {money && <MoneyPanel money={money} investments={investments} />}
            {wallet && (
              <AfterlifeMoneyPanel
                wallet={wallet}
                balance={afterlifeScene ? wallet.balance : now?.afterlifeMoney ?? wallet.balance}
                income={afterlifeScene ? undefined : now?.afterlifeIncome}
              />
            )}
            {investments && <BusinessPanel businesses={investments.businesses ?? []} />}
          </div>
        </div>

        {/* Right: the people, then the world. */}
        <div className="contents lg:order-3 lg:flex lg:min-w-0 lg:flex-col lg:gap-3">
          {inAfterlife ? (
            <>
              <div className={pane("quests")}><QuestLog life={life} /></div>
              <div className={pane("living")}>
                <LivingList living={run.living} starving={life.starving} />
                <FigureList roster={run.roster} year={year} />
              </div>
            </>
          ) : (
            <>
              <div className={pane("family")}>
                <FigureList roster={run.roster} year={year} />
                <ImprintList imprints={life.imprints ?? []} />
              </div>
              <div className={pane("world")}>
                {inLife && life.birthLifeExpectancy > 0 && (
                  <SidePanelLayout key={`${life.lifeId}/${life.livesLived}`}>
                    <LifeMap birthYear={life.birthYear} lifeExpectancy={life.birthLifeExpectancy}
                      happiness={now ? life.lifeHappiness.slice(0, age + 1) : snapshot?.lifeHappiness ?? []} />
                    {!!life.cohortSurvival?.length && <SurvivalCurve survival={life.cohortSurvival} age={age} />}
                    {residence?.facts && <FactsPanel facts={residence.facts} territoryName={residence.territoryName} />}
                  </SidePanelLayout>
                )}
              </div>
            </>
          )}
        </div>
        {run.error && <p role="alert" className="tone-hardship lg:order-4 lg:col-span-3">{playerError(run.error, vi.lifeActionFailed)}</p>}
        {run.spendingError && !run.spendingOpen && <p role="alert" className="tone-hardship lg:order-4 lg:col-span-3">{vi.money.spendError}</p>}
      </main>
      <TabBar tabs={tabs} active={active} onSelect={setTab} />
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
    </div>
  );
}
