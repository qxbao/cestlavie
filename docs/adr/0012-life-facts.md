# ADR 0012 — Life facts carry big events into later years

## Context

Events can chain only one year ahead (`then`), or react to coarse state: stats, Skills, Occupation, and which Figures are alive. A big event therefore leaves no lasting trace. When parents divorce, the child keeps living with both of them, and nothing that happens later knows about the divorce. 1in8b's life record shows such arcs running across years: "Parents split up. You live with your mother." → "Contact with your father thins." The user settled on 2026-11-28 that C'est la vie needs the same thing.

## Decision

A Life carries **Life facts** (*Dấu mốc đời*).

**Facts and their source**
- A fact is a named, persistent truth, either a flag or a short value, for example `parents_divorced`, `lives_with: mother`, `orphaned`, `migrated`, `widowed`, `disabled`, `criminal_record`, `bankrupt`, `addicted`.
- Facts are declared in content with an id, a Vietnamese label and an optional value set. Outcomes set them and clear them (`facts: { set: [...], clear: [...] }`). They are data, not code (ADR 0003).
- Later cards read them in `when` (`facts.parents_divorced`, `facts.lives_with == "mother"`). The Moments stream reads them too.

**What facts change**
- The household:
  - A Figure who no longer lives with the player is marked apart, and their attachment fades each year at a content-set rate.
  - The scene caption and the household line follow ("sống cùng mẹ").
- The Afterlife inherits facts where its content asks for them, for example Judgment rules reading `criminal_record`.

**Determinism and storage**
- Facts are part of the Life's state, so they are deterministic and replayed from the choice log like everything else.
- Their review state is excluded from the content hash, as for cards.

**Content and timing**
- The first content wave is about 15 **life arcs**, each with a root event and consequence events spread over the following years: divorce, orphanhood, migration, prison, bankruptcy, widowhood, disability, addiction and recovery, children leaving, and others.
- The wave follows the content pipeline: draft → AI pass → human review.
- This lands after the money fix for children (phase 9c, Q4 of the 2026-11-28 grill round). Changing a Pursuit through decision cards at life milestones (Q2) uses the same outcome hook (`pursuit: <id>`).

**First arc: love and family, settled 2026-11-28.** The yearly random "meet a spouse" from Pursuits is replaced by the player's own decisions, as in 1in8b.
1. **Meeting**, from about 16 to 40, at a rate set by the Pursuit and Relations: try getting to know them / keep a distance / not now. Getting to know them adds a **partner** Figure and the line "Bạn bắt đầu hẹn hò với X".
2. **"Cưới không?"** after one to three years: propose / wait / part. The wedding costs money by custom and era, and the partner becomes the spouse.
3. **Arranged marriage**, where the Territory and era make it the norm: obey / ask for time / refuse, each with a price in Relations or Heat.
4. **"Có con?"**: have a child / not yet / live without children, which is never asked again. Children come only by choice, apart from a small chance of an unplanned child in eras without contraception.
5. **Strain and divorce:** quarrels lower attachment; divorce is a plan row in Spend & invest and follows the divorce law of the time and place.

The player's sex is never implied, the partner's sex follows historical rates, there is no sexual content, and nobody under 16 enters the arc. The first wave is about 40 draft cards. It needs a balance re-run and changes the golden replay.

*Landed (content/events/love_family.yml, content/moments/love_family.yml).* Pursuits no longer bring a spouse (their `meets` keep the other roles); meeting cards carry their rate through `pursuits` and `relations`. The engine support is small:
- `planned: true` on a card keeps it out of the random draw: it comes only through `then` or `plan`, and only while its `when` still holds (a proposal whose partner died is dropped).
- `partner: { bond: ±n }` changes the attachment of the living partner or spouse; `bond` in a `when` reads it (quarrels lower it, a cold marriage and a spouse who asks for divorce read it).
- An outcome `figures: [{role: child}]` is a newborn child of the living spouse. The yearly random child is now a small unplanned chance (`child_chance` before `contraception_from`, `child_chance_modern` after, none once the fact `childfree_fact` is set).
- Outcome texts fill `{partner}` and `{child}` with the name just brought in. Card and outcome texts fill
  `{parents}` / `{Parents}` with "cha mẹ", "cha" or "mẹ" by who is alive, for cards whose `when` admits a single
  living parent (2026-12-02 playtest).
- Divorce is the plan row "Nộp đơn ly hôn" in `investment.yml` (available only where and when the law allows it), followed by a hearing card whose odds follow the stigma and law of the era, and a custody card that sets `children_live_with` (the value `ex` puts the children apart).

**Second arc: emigration, settled 2026-11-28.**

*How a Life emigrates.*
- **City and village:** moving to the city or back to the village within a Territory is a spend from 16, at an era-dependent cost. It changes the Residence, income and jobs.
- **Abroad:** "Tìm hiểu cơ hội ra nước ngoài" is a plan row whose card arrives the next year. The routes on it follow history, and only the nine Territories can be destinations:
  - labour export (Vietnam to the USSR and Eastern Europe in the 1980s, to Taiwan and Japan later; India to the Gulf from the 1970s);
  - the Commonwealth route to the UK, 1948–1962;
  - the USA after the 1965 Immigration Act;
  - China after 1978;
  - study, marriage and family reunification;
  - irregular routes, with arrest, debt bondage or deportation as risks.
- **What follows:** the fact `migrated` opens later arcs such as homesickness, remittances, a new language, discrimination, visits home and return.

*What decides each step.* Every gate (exit permit, visa, residence, work permit, naturalisation) reads the Life's factors, never a flat roll. The odds and costs are content data (ADR 0003):
- **Destination policy** in that era: quotas, open or closed periods, bilateral labour agreements, wars.
- **Country of origin** and its relations with the destination.
- **The Life itself:** age; education and Credentials (skilled routes); Knowledge and a language Skill; money (fees, proof of funds, smuggler prices); Occupation and employer sponsorship.
- **Ties:** family already abroad, or a spouse who is a citizen.
- **Record:** a criminal record, Heat, or overstaying in the past (all Life facts).
- **Time:** years of residence, which counts for naturalisation.

Refusals, delays and appeals are cards too, and their reason is shown, as with risk labels and odds explanations.

**Third arc: schooling (settled 2026-11-28, "the academic road matters").**
- **Stages:** primary → lower secondary → upper secondary → university or college → master's → doctorate, with a vocational branch.
- **Availability:** each stage opens where and when history allows.
- **Decisions:** cards at the milestones choose the school and the field (khối/ngành). Entrance results read Knowledge, the scholarship Skill, family income and the era's selectivity.
- **Effects:** degrees and fields open Occupations and raise income. Facts such as `dropped_out` and `studied_abroad` carry the arc forward.
- **Dark paths:** each field also shapes them, through skill odds and options that only open with the field:
  - chemistry: synthetic drugs;
  - IT: cybercrime and scams;
  - law: bending the law and fixing cases;
  - finance and accounting: embezzlement, laundering and investment fraud;
  - medicine and pharmacy: illicit drugs and forged prescriptions;
  - military academies: mercenary work and arms;
  - engineering: smuggling logistics.

  The field raises the odds and widens the choices of matching dark cards as much as of bright ones, in line with "dark paths have expected success comparable to bright paths".

*Implementation of the third arc (2026-11-28).*
- The Life's highest stage completed is the fact `edu` (primary, lower, upper, vocational, bachelor, master, doctorate) and its field of study the fact `field` (nine fields); `dropped_out` and `studied_abroad` are flags.
- Entrance cards (primary, lower secondary, the upper-secondary decision, the university exam) are forced inside an age window; graduation cards are reached through `plan` and grant the Credential. A failed university exam brings the same card back a year later.
- Degrees are `academic` Credentials with a `level` (content/credentials.yml): a held rung hides the lower ones on the passport but still counts for Occupations. Eleven degree professions (engineer, physician, lawyer, lecturer, researcher…) require them.
- The Territory–year data holds no schooling or enrolment series, so selectivity is authored per Territory and era in the cards and read against Knowledge, the scholarship Skill and Wealth (a stand-in for family income); a series can replace those `odds` later.
- Dark paths: matching fields add `odds` to the existing dark-path cards and open ten new draft cards (`schooling_dark.yml`) gated by `facts.field`.

**Fourth arc: "Cơ nghiệp", businesses (settled 2026-11-28, 1in8b's mechanic; teardown §4c, register row 35).**
- **Entry.** Businesses leave the Spend dialog's purchase list. A free plan row "Tìm hiểu việc khởi nghiệp" schedules a card next year offering business types.
- **Which types are offered** depends on:
  - past Occupations and years in them;
  - field of study and Credentials;
  - Territory and era, including the years private business was banned;
  - capital.
- **Setting up.** A follow-up card asks about staff and compares the business with the current job's income.
- **Running it.**
  - Yearly good or hard lines.
  - The closure risk follows the business type (real rates where data exists), adjusted by education, experience in the trade, the commerce Skill and the era's economy. A first-year failure is told months later.
- **Growing it.** Growth runs from a shop to a company with staff to a leading firm; a leading firm no longer closes in a recession.
- **The "Cơ nghiệp" card** on the play screen shows the name, size, staff and last year's profit. Its actions are expand, hire, borrow against it, sell, hand to a chosen adult child, and close.
- **Limits.** A Life holds stakes in at most two businesses.
- **Dark businesses** use the same mechanic: gambling dens, laundering fronts, smuggling rings. They carry Heat and raid risk, and the field of study weighs on their odds (finance helps laundering, chemistry helps drug labs).
- **Content.** The first wave is about 40 draft cards. It needs a balance re-run and changes the golden replay.
- **As built (2026-11-28).**
  - The plan row's card is `business_offer`; the engine fills it from `content/investment.yml` (a type's `trade`, `need_years`, `credentials`, `price`, `when` and the `business_bans` years). The answers go through the choice log: the type on the card, then two investment cards (how to pay, whether to hire).
  - A year's profit is a range per unit of capacity (`profit`), set by the owner's time, staff, the commerce Skill, Knowledge, years in the trade and the economy. Closure risk is `closure` times the shared `business_rules`.
  - The Cơ nghiệp card's actions are `invest:<year>:biz:<verb>.<id>`. The old direct action `invest:<year>:business:<id>` stays for simulation tools.
  - Spend & invest also carries the "Lối sống" settings and the "Tự động" spends (`lifestyle:` and `auto_every` in the same file), with exact stat deltas on every spend row.

## Considered options

- **Longer `then` chains only.** No new state is needed, but they cannot express "for the rest of your childhood" and fire at fixed delays.
- **Reuse Deeds.** Deeds are neutral acts read by Judgment. Mixing life circumstances into them would blur what Judgment interprets (ADR 0002).
