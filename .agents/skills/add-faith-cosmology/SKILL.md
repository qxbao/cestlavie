---
name: add-faith-cosmology
description: Add a new religion (Faith, tôn giáo) or Afterlife Cosmology (vũ trụ quan, cõi sau) to C'est la vie — the Cosmology with its stats and Realms, Realm Pursuits and Rebirth Gate options, Judgment rules per Faith and branch, Imprints, optional Roles and Afterlife Money, Afterlife events and Moments, Conversions, world-data Faith shares, the web lighting and names, the lint fixtures and sandboxes, and the balance gates. Use whenever the user wants a new religion, denomination, pantheon, afterlife, heaven or hell, or to give an existing Faith its own afterlife (Hinduism, Judaism, Shinto, Slavic gods…), even if they only name the belief.
---

# Add a Faith or a Cosmology

Three variants; pick one with the user before writing:
- **A Cosmology for an existing Faith** (as Judaism got one): steps 1–6.
- **A branch of an existing Faith** (as Ásatrú is Faith `other`, branch `asatru`): reachable only by Conversion or Anomaly, no world-data change. Steps 1–6 with Judgment `faiths: [other]`, `branches: [<branch>]`, plus Conversion cards.
- **A brand-new Faith id**: everything, including step 7.

Read first: `docs/content-plan.md` (the Faith rankings, gate G1: the Afterlife card ratio is already high, so a new Cosmology competes with it), `docs/game-design.md` Cosmologies and Realms, and the worked example of a brand-new Faith id with Cosmology, cards and Roles: Shinto (`git show --stat f4cfb0b5 4ae2e3fe eae2d3a3 ad46b757`: R5a Cosmology, Judgment and web names; R5b Afterlife cards; R5c Life cards and Conversions; R5d Role ladder), files `content/afterlife/shinto.yml` and `roles_shinto.yml`. `judaism.yml` is the thin one for an existing Faith. A full Cosmology (Christianity, the Underworld) also has Money, Imprints and crossings.

## 1. The Cosmology and its Realms (required)

In a new file `content/afterlife/<name>.yml` (`server/content/afterlife.go` `checkCosmology`/`checkRealm`):
- `cosmologies:` id, `name`, `stats` (unique ids, start 0–100), `vital` (one of its own stats), `second_death_text`, `gate_text`, `second_death_imprint` (an existing negative Imprint such as `shattered`); optional `depth_stat`, `potion`, and `grades: { high, middle }` (conditions over soul.*, realm, year, role and `peak`, the highest rank reached; ADR 0022).
- `realms:` at least one; each with id (no `:`), `name`, `text`, optional `imprint`, and:
  - `pursuits`: exactly one `default: true` (no `when`), growth only on the Cosmology's stats, `meets` with addable roles. A Pursuit never moves the Soul (ADR 0022): it only grows stats, earns and meets Figures.
  - `moves`: the ways out, to Realms of the same Cosmology: `kind: sentence` (moved at once when its `when` holds; a `when` and a narrated `text` are required: the hell levels, a fall) or `kind: offer` (a card the Soul may decline, asked again every `every` years, first after `after` years in the Realm; `label` and `text`: a better Realm). Link the Realms with moves so every Realm can be reached.
  - `rebirth`: when the Realm offers rebirth (`when`, `after` 5, `every` 10, `refusals` 5 before the Gate is forced); `abide` (with `abide_text`) where a Soul may leave the Cycle.
  - `gate_options`: at least 2 low options with no `when` (plus conditional and better-graded ones: `grade: middle|high`, offered only to an Afterlife Record of that grade or above; a high Record gets 3 options, a middle 2, a low or forced one 1), each may set the next Life's `standing`, `temperament`, `gifts` and `skills`, each with a unique id, `label`, `cost_text`, `years` inside `world.yml` `from`–`last_birth` (1850–2026 today: a rebirth is a birth, never after the present; ADR 0026; `checkGateOption`), `territories`, `start`; YAML anchors may share them across Realms. Cover every Territory where the Faith lives.
- Realm names are proper names: capitalise every syllable and add them to `tools/polishcheck/main.go` `properNames`.

## 2. Judgment (required)

A `judgment:` block (put it in the new file, not in `judgment.yml`): one rule set per (Faith, branch), the first rule that holds wins, the last rule has no `when`, every rule has `text` and a Realm of the same Cosmology. Rules read Deeds neutrally and Devotion (ADR 0002); no Realm is final. Decide the assisted-dying weight (ADR 0013 decision 10) and say why in a comment. Every Realm must be reached by a rule or a move, or the balance gate `TestAfterlifeIsReachableAndComparableToALife` fails.

When the Faith moves out of a shared rule set (as `jewish` left the folk rules in `judgment.yml`), also remove it from the lint fixtures that copy that rule set (`tools/contentlint/testdata/judgment-no-fallback`, `judgment-unknown-realm`, `judgment-faith-twice`: each must produce exactly one error) and check `server/internal/engine/testdata/sample-afterlife/afterlife/judgment.yml`.

## 3. Cards (required: enough for the Realms)

- Afterlife events in `content/events/afterlife_<name>*.yml` and Moments in `content/moments/afterlife_<name>*.yml` — these name prefixes matter: the test sandboxes drop exactly `afterlife_*` files (with the Afterlife), so a differently named file keeps Realm references to Realms that are gone.
- Events: `realms: [..]`, `status: draft`, `sensitive: true`, `scene`, effects only on the Cosmology's stats (no `money`), Deeds from `life.yml`. Moments: `realms`, `tone`, `once`/`cooldown`, effects on Cosmology stats.
- Target in the coverage report: 30 cards per Realm (`realm: each 30`), and a `cosmology` item in `.agents/skills/content-coverage/assets/targets.yml`.
- Haunting and Veneration Moments for the new Realms: append a block per Cosmology to `content/moments/afterlife_haunt_w2.yml` / `afterlife_veneration_w2.yml` (Veneration ones carry `when: 'soul.veneration > 0'`; Shinto: 8 and 10). The watching scene itself is engine code.
- Veneration lines in the Cosmology's own words: `cycle.veneration.cosmologies.<id>: {extinct, forgotten, starving, panel}` in `content/afterlife/cycle.yml` (8a44557b); without it the Soul reads the ancestor-worship defaults ("cúng giỗ"), which is wrong outside the Underworld.
- One file per Realm keeps the sandbox rule: `afterlife_<name>_<realm>.yml` in `events/` and `moments/` (Shinto: 9 events and 18 Moments per Realm).
- Respect: never depict God or a prophet, no mockery, no graphic torment; avoid concepts of other Cosmologies (Mạnh Bà, nghiệp, ngày giỗ outside the Underworld family).

## 4. Optional depth (a full Cosmology)

- **Roles** (`content/afterlife/roles_<name>.yml`, `server/content/roles.go`): entry expression, ≥ 2 ranks with `promote`, a top rank with an `abide: { label }` Offer, `reign.text`, `abide_text`, `overthrow`; crossings need `travel: [mortal]` (the only travel right); a rank may send the Soul on an errand with `offers` (kind offer, keeping the Role); quest steps. Every ladder must be climbable to the top (balance gate). Entry reads the Realm the Soul is judged into (`realm == "..."`). Web: a dress per Role in `web/src/scene/atlas/figures.ts` `roleDress` (else the unclothed wandering-spirit look) and the role id in the list of `web/src/scene/composePortrait.test.ts` (ad46b757). Shinto R5d also added `afterlife_<name>_roles.yml` events and Moments.
- **Afterlife Money** (`content/afterlife/money.yml`): denominations, positive income rates, spending options with their kind rules. Islam is excluded by a hard-coded check in `server/content/afterlife_money.go` (`checkMoney`, `m.ID == "islam"`); do not copy that pattern. Hinduism, Judaism and Shinto have none on purpose (Veneration models the offerings); say so in a comment.
- **Imprints** of its own (`content/afterlife/imprints*.yml`), Afterlife milestone cards (`content/events/afterlife_milestones.yml`), `veneration.faith_percent` in `content/afterlife/cycle.yml`.

## 5. Web (required for the names and light)

- `web/src/i18n.ts` `identity.cosmologies` (the Cosmology name on the identity page).
- `web/src/scene/atlas/realms.ts` `families`: every Realm id → shadow, torment or blessed (it sets the light; an id not listed falls back to shadow).
- `web/src/scene/atlas/otherRealms.ts` `styles` / `OtherStyle`: a backdrop per Realm outside the Underworld (04ade6e7). A Realm without an entry is drawn with the Underworld's court art of its family; give each new Realm a style (Shinto's are `far_shore`, `torii_mountain`, `yomi_slope`, `wisps`; render it and look) or record the debt in `docs/roadmap.md`.
- `web/src/play/realmLight.ts`: the heaven and hell regexes (Realm ids; Shinto added `tokoyo|ancestral_mountain` and `yomi`).
- `web/src/play/Feed.tsx` `BAD_WHEN_HIGHER`: every stat whose rise is bad (sin, burden, stain, kegare…), or a rise shows as a gain.

## 6. Reachability: Conversions and births

- A Faith that people are born into is reached through world-data shares (step 7). A branch or a rare Faith needs Conversion cards (`content/events/faith*.yml`, `conversions_w4.yml`: an outcome with `faith: <id>` and optionally `branch:`), dated to the real movement, with odds lowered by deep existing Devotion. Target: 3 Conversions per Faith.
- Life cards of the Faith (`content/events/faith_life*.yml`) with `faith == "<id>"` guards.

## 7. A brand-new Faith id (only this variant)

- `server/content/world.go` `FaithIDs` (order drives the birth draw: append, so other Territories' births stay the same; Shinto moved only `content_version` in the golden).
- `tools/worlddata/anchors.yml` `faith:` shares per Territory key (the four Vietnamese Territories have their own keys), then `make world-data` (generated files, never hand-edit). Ids not in `FaithIDs` are silently ignored, so edit it first.
- `content/world/world.yml` `default_faith` / `branches` if they change (what a Life with no religion is judged as, e.g. Japan: `shinto`); editor schemas `content/schema/world.schema.json` (`default_faith` enum) and `world-territory.schema.json` (the Faith share keys).
- `content/afterlife/cycle.yml` `veneration.faith_percent` (an id not in `FaithIDs` is a load error).
- `web/src/i18n.ts` `faiths`; funeral rite `web/src/death/strings.ts` `rites` and `web/src/death/Funeral.tsx` `CANDLES` (the TypeScript build fails on a missing key; `SMOKY` lists the Faiths shown with incense smoke instead of candles).
- `tools/contentcoverage/labels.go` Faith labels (both languages) and the `faith` and `cosmology` items in `.agents/skills/content-coverage/assets/targets.yml` (Shinto: `cosmology` 110).
- `tools/polishcheck/main.go` `properNames`: the Faith, Cosmology and Realm names (see step 1).
- The engine sandbox judgment (`server/internal/engine/testdata/sample-afterlife/afterlife/judgment.yml`) must cover the new id, or every sandbox test fails to load.

## 8. Docs, checks, hand-over

1. Docs: the Cosmologies table and Realms list in `docs/game-design.md`, `GLOSSARY.md` (the Cosmology list; the Faith too in `docs/game-design.md` for a new id), `docs/roadmap.md`, unit status in `docs/content-plan.md`.
2. `cd tools && go run ./contentlint ../content`; proofread every Vietnamese line (AGENTS.md); `make golden` (read the diff), `make check`.
3. `make balance-gates` after the wave: Realm reachability, Role ladders, the Afterlife/Life card ratio (gate G1), and — only for a Cosmology with Roles that joins it — the dark-vs-bright fairness gate (its Cosmology list is in `tools/balancesim/balance_slow_test.go` and `phase9_coverage_goal_test.go`).
4. One commit per unit (structure, cards, web), English, "Tests: +N / −M", "Vietnamese text proofread".
