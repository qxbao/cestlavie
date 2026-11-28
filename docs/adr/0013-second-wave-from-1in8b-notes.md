# ADR 0013 — Second wave from 1in8b's update notes

## Context

On 2026-11-28 we read all 548 versions of 1in8b's changelog (`docs/reference/1in8b-update-notes.md`). It shows a game that grew by sourced rates, consistency fixes, multi-year arcs and fewer interruptions. The user settled twelve points the same day (Q1–Q12 of that round). They land after the six phase 9c arcs now on worktrees (Pursuit picker, love & family, schooling, emigration, Cơ nghiệp, check speed) are merged.

## Decision

**Engine**
1. **Stats fade (hedonic adaptation).** Gains in Happiness and Relations fade over one to two years, losses fade more slowly, and Focus moves the level the stats return to. The rates are content data. This needs a balance re-run.
2. **Repetition control.**
   - A repeated Moment is recorded only the first time or when something changes.
   - Quiet years may pass with fewer lines.
   - Stories this Soul has not seen come first across Lives.
   - Small choices have cooldowns and a per-Life cap.
   - A repeated ask reuses the first answer.
   - A card whose answer is obvious from the Life's state is decided automatically and leaves a record line.
3. **Household context.** One derived view says, for each year, who lives with the player, who is abroad, and whether the player is in school, in service, in prison or in care. `when` reads it, and contentlint rejects lines whose wording contradicts it ("gọi điện từ xa" for someone in the household, *vợ/chồng* for a cohabiting partner).
4. **Illness arcs.** Long illnesses go from symptoms to diagnosis, treatment, survival or death, and they are Life facts. Chronic conditions are found at a check-up. Screening can catch a disease early. An *Ăn uống* lifestyle row trades cost against risk. Social ties change mortality: living alone or with few ties raises the hazard.
5. **The material world by era.** A bank account, a stock exchange, electricity, then TV, fridge, phone and video calls exist only from their years in each Territory, as world data. State-allocated housing applies in its eras. In crisis years cash loses value while gold and dollars keep theirs.
6. **Late life and debt.**
   - Retiring: retire, retire early or keep working; forced retirement comes with a reason.
   - Care and family: elder-care choices, a will, pocket money to grown children, asking grown children for help.
   - Debt ends somewhere: a credit cap, cut-backs, asset sales, garnishment, bankruptcy by law.
7. **Friends and kin.** A best friend; closeness deepens with time together and drifts with silence; "keep a distance" switches off closeness events until a reconciliation; grief scales with attachment and years together, with a remembrance a year or two later.

**Arcs (second wave)**

8. Extend the four arcs with the Tier B items of the notes:
   - love and family: fertility, childcare, custody, affairs, twins, sibling name rules;
   - schooling: retakes, night school, and "how much is still missing" on unaffordable paths;
   - emigration: re-licensing abroad, labour-export abuse and ways out, deportation bars;
   - Cơ nghiệp: a hard year before closure, taking over a parent's business;
   - work: the civil-service exam, introduced offers.

**UI**

9. The UI gets the following:
   - The player can star Moments (*Kỷ niệm*), and starred ones lead the Chronicle.
   - "Đến quyết định tiếp theo" stops on big events.
   - A notice appears when fast-forward passes a turning point.
   - A stats explainer.
   - A "looking back" view at death: a line for each child, and where the adult years went.
   - A second tap on big or destructive actions.

**Safety**

10. These are the safety rules:
    - A "Bớt cảnh nặng" setting removes heavy scenes.
    - Help lines appear beside hard moments; the numbers are verified before release.
    - Suicide and sexual violence are never a choice, and their method or reason is never shown.
    - **Assisted dying is a choice**, unlike 1in8b. It is offered only where and when the law allows it, only with a terminal or unbearable illness, never under 18, and it is told without judgment. The Afterlife's Judgment reads it as each Cosmology would.

**Deviations kept**

11. These three stay different from 1in8b, recorded in the deviation register:
    - Dark paths keep an expected success comparable to bright paths, with the price paid in the Afterlife; 1in8b's "crime never pays" is not followed, but its way-back-after-prison arc is.
    - Six Territories instead of 172.
    - No paid keepsakes or memorial village.

**Content**

12. A Vietnamese history wave with personal choices: land reform, the subsidy era and ration books, re-education camps, leaving by boat, labour export to Eastern Europe, Đổi Mới. The disputed-event rule applies: name what happened, give the local name and an estimate range, and say who sees it which way. It goes through the content pipeline (draft → AI pass → human review).

**Order:** 1 → 2 → 3 → 4 → 5, then 8, with 6, 7, 9, 10 and 12 slotted by conflict risk. Each engine step changes the golden replay and needs the slow balance tests.

## Considered options

- **Copy 1in8b's sensitive-content policy wholesale.** Rejected for assisted dying, because C'est la vie is about choices and their Judgment, and where the law allows it the choice is real.
- **Chase 1in8b's country count.** Rejected: depth per Territory is the product.
