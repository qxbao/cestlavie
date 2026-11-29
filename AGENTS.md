# C'est la vie — agent guide

A life-simulation game (Life → Afterlife → Life…). Design: `docs/game-design.md`. Terminology: `GLOSSARY.md` (use the exact terms, avoid the _Avoid_ words). Hard-to-reverse decisions: `docs/adr/`.

Adding a new unit (Faith or Cosmology, Territory, emigration route, Occupation, Pursuit, World Line scenario, Life-fact arc, engine feature): load its `add-*` skill in `.agents/skills/` first (table in `docs/workflow.md`, "Adding a new unit").

Start here in a new session: `docs/roadmap.md` (phases, progress and **Current work**: what is in flight, waiting on the user, next) and `docs/workflow.md` (how phases run through Bint, the content pipeline, the checks before a commit, commands only the user may run, known traps).

All repo documents, code comments and commit messages are written in English. Only player-facing game content (events, UI strings) is Vietnamese.

## Layout

- `server/` Go: `engine` (pure, no I/O, seeded RNG; `Soul` chains Lives and Afterlives through one action log), `content` (loads + validates YAML, Life and `content/afterlife/`), `internal/rpc` (ConnectRPC; a Soul saved on older content replays on the current one when listed or opened, ADR 0018, `migrate.go`), `internal/store` (pgx + sqlc + goose).
- `web/` React 19 + Vite + strict TS + Tailwind v4 + TanStack Query. The year clock runs on the client; the server keeps no clock.
- `server/balance` bulk-simulation library (public so `tools/balancesim` can use it); `tools/balancesim` prints per-axis Legacy distributions of the six proof paths and its `balance`-tagged tests assert the balance targets (dark median within ±10% of bright, spread ≥ 1.2×, pacing, Afterlife reach). They run with `make balance-gates` (tens of minutes; nightly in `.github/workflows/balance.yml`, not in CD). Retune `content/` (never engine code or the gate) when they fail.
- `proto/` buf. `content/` YAML + schema (`content/afterlife/roles.yml`: Afterlife Roles with rank ladders, quest lines and mortal-world crossings, plus the End of the Three Worlds and its Kalpa-crossing scene; `content/future/scenarios.yml`: the authored 2025–2075 World Line scenarios, whose cards are the events with `scenario: <id>`; `content/routes.yml`: the emigration routes and migrant flows, which the loader turns into the choices of `abroad_scout`, ADR 0016; `content/offices.yml`: the Office ladders per Polity above the Occupations, bid for from the "Quan lộ" spend group, `office.*` in `when` and the outcome hook `office: {do: enter|promote|demote|lose}`, ADR 0017). `tools/contentlint` content linter. `tools/contentcoverage` (`make content-coverage`, skill `.agents/skills/content-coverage`) reports cards per Territory, period, Pursuit, Occupation, Faith, Realm, Role… against each catalog, into git-ignored `docs/reports/`. `tools/worlddata` rebuilds `content/world/<territory>.yml` (generated, never edited by hand: change `tools/worlddata/anchors.yml` or the generator and run `make world-data`); sources and licenses in `docs/data-sources.md`.
- Every card (event, quest step, crossing) carries `status: draft|reviewed` (new content is always `draft`; only a human approves, through the dev review page) and may carry `sensitive: true` and a `brief` id (`content/briefs/<territory>/<period>.yml`); a card with a brief is drawn only in that Territory (of birth) and period (both end years included), checked before its `when`, so history cards of other buckets cost nothing. `make content-release` fails on any draft; `tools/contentreview` serves the AI review pass. Review state is left out of the content version hash. An event may carry `salience: major` (with `once: true`) for a defining event (a war, a land reform, a collapse): the year's draw takes an eligible major card before ordinary ones and skips the event-chance roll (`docs/game-design.md`, Disputed events and defining events). `salience: passage` (with `once: true`) marks a rite of passage (school entrance, entrance exam): it comes in the first year its `when` holds, without the roll; a card that plans itself is a retake and returns despite `once` while its `when` and `still` hold (ADR 0020). A spend with `household: true` is asked of the parents: at home the household pays it and its affordability reads the household's wealth (`docs/game-design.md`, ADR 0011 paragraph).
- Scenes: the engine attaches a scene descriptor (`Picture`) to every Year and Decision; `content/scene_vocab.yml` declares the tag vocabulary (cards may carry `scene: [..]`, checked by contentlint), the Territory→setting table and the Pursuit→prop table. `web/src/scene/SceneView.tsx` composes the layered SVG from `web/src/scene/atlas/` (silhouette parts, replaceable by hand-drawn art); the renderer only looks names up in the atlas.
- Life facts (ADR 0012): `content/facts.yml` declares them (flags and value facts, the `apart_from` household effect, partner settings, `at_birth` draws such as `family_trade`). Outcome and Moment hooks `facts: {set, set_values, clear}`, `plan: {event, in_years}` (also on spend rows), `pursuit: {main, secondary}` and `partner: {add|promote|end}`; any `when` reads `facts.<id>` / `facts.<id> == "<value>"`. Engine: `server/internal/engine/facts.go`. Household context (ADR 0013): the `when` env also reads the derived `home.with` (roles under the same roof), `home.parents`, `home.partner` ("none"|"dating"|"spouse"|"apart"), `home.children_here`, `abroad`, `in_school`, `in_service`, `in_prison` and `in_care`, and `kin.ill.<role>` while a Figure is in its last illness (`figures.kin.illness` in `content/life.yml`); a Life with the `in_prison` or `in_service` fact is confined (ADR 0015): it draws only cards and Moments whose `when` names that condition, and has no job board; `tools/contentlint/wording.yml` lists Vietnamese phrases whose line needs a matching guard in its `when` (a mismatch is an error; add a guard, or an `allow` entry with review).
- Safety (ADR 0013 decision 10): cards and Moments may carry `heavy: [..]`; `content/safety.yml` says what each tag does (help-line box, left out of shares, banned method words) and `content/helplines.yml` holds the help lines (every entry `verified: false` until a human checks it; never invent a number). The "Bớt cảnh nặng" setting is a Soul input in the action log (`birth-gentle:on`, `gentle:on|off`). Suicide and sexual violence are never a choice (the loader refuses it); assisted dying is (`death: assisted_dying`, law in `life.yml assisted_dying`).
- Generated code (`server/gen`, `web/src/gen`, `server/internal/store/sqlcgen`) is committed: edit the source, then run `make gen`; never edit it by hand.

## Test-writing rules (ADR 0004) — read before adding a test

A bloated test suite is a defect, not diligence. Fewer tests than you expect is **intentional**.

1. **Test only at seams**: the public API of the `engine` package (`Start`/`StartSoul`/`Advance`/`Choose`/`Replay`/`ReplaySoul`/`Judge` with a fixed seed), the RPC flow, the content linter, one UI smoke test. **Never** test internal functions, getters, mappings or structs.
2. **No per-item content tests** (events, cards, Realms…). Content is checked only by schema + `contentlint` and by bulk simulation. Adding content must not slow `make check` down.
3. **Scenarios use golden replay**: seed + choice log → `server/internal/engine/testdata/golden.json` (a full Life → Afterlife → Life chain). Change the golden file only for an intended behavior change (`make golden`, which also re-pins the `golden.sha256` fingerprint) and say so in the evidence. Other engine tests never pin a seed on shipped content: they run on the fixture catalogue (`loadFixture`, `testdata/fixture/`) or search seeds with `seedsearch.First` (ADR 0014).
4. **Two gates**:
   - `make check` — fast, Bint runs every step. Budget ≤ 60 seconds, **fails above 120 seconds**. Covers Go/web lint, Go/web tests, `contentlint`; its steps run in parallel (`make -j`), so a test that runs `make` itself must not inherit the parent's `MAKEFLAGS` (the Makefile clears them for the tools tests).
   - `make check-slow` — Postgres integration (testcontainers, needs Docker), build tag `slow`, **one container per package** (started in `TestMain`). Runs in CI or when touching storage/RPC.
   - `make balance-gates` — the bulk balance simulations (build tag `balance`), outside CD: run after a content wave; nightly in CI.
5. Test behavior through the public interface; take expected values from an independent source, not by recomputing the way the code does.
6. **Every task records the number of tests added/removed in its evidence** (e.g. "+2 / −0").
7. When `make check` gets slower: cut tests, do not raise the budget.

## Conventions

- The engine is deterministic: no `time.Now`, no global `math/rand`, no map iteration that influences the RNG. A Life's state is a function of (seed, birth year, content version, choice log).
- Content is declarative data (ADR 0003): do not write events in code and do not generate content with an LLM at runtime. Conditions are written in expr-lang.
- C'est la vie builds openly on 1in8b.life (ADR 0010): reuse and better its patterns, layout and features, but never copy its text, names, art, logo, palette or civil-registry voice. The UI design system is `docs/ui-design.md`. Every deviation from 1in8b's pattern goes into `docs/reference/1in8b-deviations.md`, saying whether it is an improvement, why, and whether to keep it; a deviation that is neither an improvement nor forced reverts to the 1in8b pattern.
- goose migrations live in `server/internal/store/schema/`; to change the schema add a new file, never edit an old one.
- Go 1.26 (required by connect-go), pnpm, TypeScript 6 (typescript-eslint does not support 7 yet).

## Player-facing Vietnamese text

Every string a player can read (content YAML `title`/`text`/`label`/`why`, names, `web/src/i18n.ts`) ships to players as-is. Treat a typo as a bug.

1. **Proofread every line you add or change** before finishing: spelling and tone marks (e.g. *hối lộ*, not *hồi lộ*; *che giấu*, not *che dấu*). When unsure of a word, use a plainer one.
2. **One tone-mark style**: the modern one — *hòa, khỏe, khóe, thủy*, not *hoà, khoẻ, khoé, thuỷ*.
3. **No English inside Vietnamese text**: never write stat or system names in English (*Heat*, *Legacy*…); use the in-game names from `web/src/i18n.ts` (*Hiềm nghi*, *Di sản*…) or plain words.
4. **The player's gender is unknown**: address them as *bạn*; never imply it (*hai cha con*, *anh ấy*) unless the content's `when` fixes it.
5. **No sexual double meanings around children**: e.g. *ăn hiếp/bắt nạt*, never *hiếp*.
6. **Display names are fixed** in `web/src/i18n.ts` and must match the names settled in `docs/game-design.md` (e.g. Wealth = *Tài sản*, Craft = *Tay nghề*, Deception = *Lừa lọc*, Stealth = *Ẩn mình*). Do not invent synonyms.
7. **Proper names capitalise every syllable** (*Uổng Tử Thành, Vọng Hương Đài, Thập Điện, Thiên Đình, Ngọc Hoàng, Mạnh Bà*, hell names such as *Đao Sơn*); a deity class used as a common noun stays lowercase (*một sơn thần, miếu thổ địa*). `make polish-check` rejects a miscased name from its list (`tools/polishcheck`, `properNames`); add new names there.
8. Content tickets list in their evidence that the text was proofread, and reviewers read the Vietnamese text, not only the logic.
9. Voice polishing (rewording only) follows `.agents/skills/vi-voice-polish/SKILL.md` and must pass `make polish-check` (tools/polishcheck), which fails on any change that is not player wording.
