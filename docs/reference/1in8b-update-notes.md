# 1in8b update notes — what C'est la vie can take

Source: 1in8b.life's English changelog, v0.4.41 (2026-10-06, first English release) to v0.10.96 (2026-11-28): 548 versions, read in full on 2026-11-28. The changelog is paraphrased here as mechanics, never copied (ADR 0010). Companion to `1in8b-teardown.md` (what the game looks like) and `1in8b-deviations.md` (where we differ on purpose).

Status tags: **have**, **partial**, **missing**, checked against the code on 2026-11-28. Six arcs are in flight on worktrees at the time of writing (Pursuit picker, love & family, schooling, emigration, Cơ nghiệp + spend mechanics, check speed). Items those arcs cover are marked *(in flight)*.

## How 1in8b grew

The notes show one working method, applied over two months:

1. **Real rates first.** Nearly every change sets an event to a sourced national rate by country, era, sex, age and household means: divorce timing, twins, autism, road deaths, suicide, layoffs, home ownership. They found errors by bulk-simulating about 20k lives against real statistics, for example 4.7% doctors against a real 0.7%, and lives reaching 110.
2. **Consistency fixes dominate.** About a third of all lines are "X no longer says Y when Z". Examples: a co-resident child "calling from far away", a cohabiting partner called "spouse", parents "overjoyed" after their deaths, school lines for a child out of school, TV before electricity.
3. **Arcs over single cards.** Big events become multi-year arcs with a choice at each step. Illness runs from symptoms to diagnosis, treatment and survival or death. Fertility runs from trying to treatment, adoption or acceptance. Debt runs from cut-backs to asset sales, garnishment and bankruptcy.
4. **Fewer interruptions.** They removed about 1 in 8 cards over time. Obvious answers are auto-decided with a record line, and repeat asks inherit the first answer. Small choices are capped per life and rested across lives, and repeated filler lines are written only the first time.
5. **Safety layer.** Sensitive events are never a choice where that would be wrong (suicide, sexual violence, assisted dying). They come with help lines by region and never appear on shared cards. A "leave out frightening scenes" setting is offered.

## Tier A — systems worth building (fit our architecture)

| # | Mechanic | 1in8b versions | CLV |
|---|---|---|---|
| A1 | **Hedonic adaptation**: good changes to Happiness and Relations fade over 1–2 years, hard ones linger, and Focus moves them, so adult stats stop sitting at 80–100 | 0.5.52 | missing (no decay in engine) |
| A2 | **Repetition control**: repeated Moments are recorded once or on change, quiet years let small days pass, stories a Soul has not yet seen come first across Lives, small choices get cooldowns and a per-life cap, repeat asks reuse the first answer, obvious cards are auto-decided with a record line | 0.10.85, 0.10.26, 0.6.35, 0.5.62, 0.5.74 | partial (Moments cooldown only) |
| A3 | **Illness arcs**: symptoms first, then the name at diagnosis. Long illnesses are known ahead, with treatment and family time. Chronic conditions (blood pressure, diabetes) are found only at a check-up. Screening sometimes cures early, survivorship lets lives continue, and a prodrome line comes before a long-illness death | 0.7.9, 0.6.12, 0.5.99, 0.6.74, 0.6.72, 0.10.96 | missing (death is a cause draw) |
| A4 | **Social ties affect mortality**: living alone or having few ties raises risk; no spouse or children at 60 is about 1–1.5 years shorter | 0.5.80 | missing |
| A5 | **Diminishing returns + background persists**: pay rises shrink near the occupation's ceiling, Focus effects on pay decay, Knowledge adds little near the top, family means shape starts, "effort widens the road but does not carry everyone to the top" | 0.5.87, 0.5.82, 0.5.47 | unsure |
| A6 | **Household context for guards**: one place that knows who lives with you, who is abroad, whether you are in school, in service, in prison or in care, so text never contradicts it | ~⅓ of all notes | partial (Figure.apart, facts) |
| A7 | **Era gating of the material world**: bank account (cash-only lives cannot save or invest), stock exchange existence, electricity, then TV, fridge, phone and video calls at national adoption pace, plus state housing allocation eras | 0.9.61, 0.9.59, 0.9.14, 0.9.70, 0.10.95 | partial (briefs only) |
| A8 | **Debt endgame**: credit capped by income and assets. At the cap you cut back (health and happiness cost), then sell assets, face garnishment, then bankruptcy by country law. The debt says where it came from | 0.10.64, 0.10.54, 0.4.50, 0.5.64, 0.7.3 | partial |
| A9 | **Late-life choices**: retire, retire early or keep working; forced retirement with the reason; elder care (visit, live with a child, care home); a will (equal, spouse first, home to one child, a cause); pocket money to grown children; asking grown children for help | 0.8.53, 0.6.22, 0.5.49, 0.5.70, 0.6.20, 0.5.90 | partial (inheritance only) |
| A10 | **Friends as a graph**: a best friend, closeness that deepens with shared time and drifts after silence, a friend can become a partner, losing an old friend weighs more | 0.10.87, 0.10.41, 0.10.51 | partial (friend Figures, no drift model) |
| A11 | **Estrangement**: choosing distance turns off later closeness events until a reconciliation | 0.10.45, 0.10.38 | missing |
| A12 | **Grief by closeness**: the weight of a loss scales with attachment and years together, with anniversary remembrance a year or two later | 0.8.41, 0.6.8 | partial |

## Tier B — arc extensions (fold into the in-flight arcs after merge)

**Love & family** *(arc in flight)*
- Fertility timeline: age-dependent yearly odds, two years of trying, then treatment, adoption, waiting or no children (0.5.94).
- Childcare choice at the first birthday when both parents work, carried to later children (0.5.61, 0.6.92).
- Marriage trouble has a stated cause (money, in-laws, housework, drink, work, affair), and the remedy depends on it (0.5.57). Divorce risk is highest in the first ten years (0.4.48).
- Custody at divorce, child support per child, bringing children back later (0.5.57, 0.6.19, 0.10.45).
- Affair arc: draw a line or keep meeting, at a cost in lies and money, and exposure shakes the marriage (0.6.6).
- Cohabitation where common. A cohabiting partner is never called "spouse" or "in-laws" (0.9.50, 0.8.53).
- A partner card "See more": plans, desired number of children, money brought in or debts owed (0.9.16, 0.7.4).
- Divorce splits marital property only; inherited and premarital assets go back to their owner (0.5.96).
- Twins (about 1 in 70) and name rules: no two living siblings with the same or similar name (0.6.31, 0.10.92).

**Schooling** *(arc in flight)*
- Entrance-exam retakes whose number depends on means and country; a poor family cannot carry a year without income (0.4.99, 0.6.1).
- Leaving school with a way back through an equivalency course or night school (bổ túc), and open university later in life (0.7.97, 0.5.4, 0.6.16).
- Greyed-out paths with the reason and the amount still needed (0.6.76).
- A child who is not in school gets no school lines (0.6.96).

**Emigration** *(arc in flight)*
- Licences must be re-earned abroad (doctor, nurse, pharmacist), with other work meanwhile (0.10.91, 0.8.40).
- Spouse and children wait at home or come along; a child is left with grandparents (0.7.56, 0.6.92).
- Migrant-worker abuse with ways out: a recruitment-fee debt, a passport held by the employer, a scam-compound offer seen through (0.8.45, 0.6.73). This matters for Vietnamese labour-export lives.
- Deportation bars return for years, so family weddings are watched from far away (0.7.91).
- Moving on to a third country; return home with children who mostly stay abroad (0.8.24, 0.6.1).

**Cơ nghiệp** *(arc in flight)*
- A hard year with a named cause comes before a closure. "Close the business" offers sell now or hold on (0.8.53).
- Taking over a parent's business when they age; more siblings means a lower chance (0.5.28).
- A sale is worth about 2.5 years of earnings. A small shop with no buyer sells only its fittings and stock (0.7.36).
- An employer-tied visa forbids starting a business (0.8.85).

**Work**
- Offers through a friend, ex-colleague or relative, saying who put you forward (0.8.39).
- "Look for another job" and "Try for the dream job" as free actions with cooldowns (0.5.13).
- Civil-service exam: a year of study, competition and age limits. State job assignment in socialist years (0.8.40). Both are strong for Vietnam.
- A job loss after a promotion restarts one step lower (0.10.64). Offers are never a pay cut, and only +5% or more counts (0.5.89).

## Tier C — UI and presentation

- **Starred moments** (*Kỷ niệm*): the player stars up to 12–16 lines, and these lead the Chronicle and the last moments (0.5.88, 0.8.37). Missing.
- **"Next decision" stops on big events** (a diagnosis, a death, a child's diagnosis) and ignores scrolling (0.8.47, 0.7.70). Partial: auto mode exists.
- **Fast-forward notices** at leaving school, moving country or changing residence (0.10.82). Missing.
- **"What do these mean?"**: a stats explainer ("higher raises the odds, never decides") (0.5.19). Missing.
- **Looking back** at death: what was gathered and what was kept, a line for each child's life, "where the adult years went" across Focus years, and the world this Life met (0.5.97, 0.5.82). Partial: Chronicle.
- **Life map** of the countries lived in and visited, on the death record (0.6.81). Missing (low value with six Territories).
- **Break suggestion** after two hours or late at night (0.8.59). Missing.
- **Second tap on big or destructive actions** (sell a home, move, close a business) (0.9.85, 0.7.70). Partial.

## Tier D — safety (we have dark paths, so this matters more for us)

- A **"leave out heavy scenes"** setting (suicide, sexual violence, drugs, graphic violence) (0.7.77).
- **Help lines** shown beside hard moments, by Territory. The numbers must be verified before shipping.
- **Never a choice:** suicide, sexual violence and assisted dying are never a card choice and never show a method or reason. Survivors' grief says it is no one's fault (0.6.36, 0.8.61).
- Sensitive lines never leave the device in any share feature (0.6.77). This fits `sensitive: true`.

## Tier E — content patterns (draft waves through the pipeline)

- **History reaching the person**, with choices at real rates (0.6.41, 0.5.78). Our briefs cover the setting. Candidate arcs for Vietnam: land reform, the subsidy era with ration books, re-education camps, boat departures, labour export to Eastern Europe, Đổi Mới. Under the disputed-event rule, name an event by what happened, give the local name and an estimate range, and say who sees it which way (0.10.34).
- **Era-correct names** of schools, offices and places, for example lớp 10 under the 10-year system, militsiya, Leningrad (0.10.96, 0.10.65).
- **Region-scoped disasters**: a famine, flood or quake hits only its region, and is a cause of death only there (0.9.70).
- **Crisis hedging**: in crisis years cash shrinks, while gold and dollars hold their value. This is very Vietnamese (0.6.69).
- **Parenting moments**: first word, a child's life questions whose answers nudge the child, a child begging for lessons (0.4.76, 0.5.90).
- **Old-age warm moments**, and funerals that follow faith and place (0.6.8, 0.4.79).
- **Pets**: begging for a puppy, naming it, yearly cost, illness in old age, a back-off after refusals (0.4.78, 0.4.86). Our content mentions pets, but there is no system.
- **Postpartum customs** such as ở cữ (0.9.85).
- **Disability and neurodiversity** at real rates, with lines that fit the body and no happiness cost from the disability itself (only from teasing) (0.6.49, 0.6.55). This is a large, careful wave.

## Not taken (deliberate deviations)

| 1in8b | C'est la vie | Why |
|---|---|---|
| "Crime never pays": risky offers give only brief pay, fear or prison (0.5.22, 0.6.38) | Dark paths have expected success comparable to bright ones, judged in the Afterlife | Core design (game-design.md, balance target). The Afterlife is where the cost lands. Keep. Their "way back after prison" arc is still worth taking. |
| 172 countries | 6 Territories (Vietnam in 4 regions) | Depth over breadth. Keep. |
| Paid keepsakes, a memorial village, a House of Past Lives, a gift shop | — | Monetisation; our Afterlife already gives the after-death layer. Skip. |
| A personality "grain" from four word pairs and sixteen names | Imprints + Legacy | It overlaps our Soul model. Revisit only as a Chronicle line. |
| Classroom mode, multi-language, music | — | Out of scope now. |
