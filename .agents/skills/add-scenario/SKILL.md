---
name: add-scenario
description: Add a new World Line scenario (kịch bản tương lai 2025–2075) to C'est la vie — the scenarios.yml entry with its probability, window, Territories and modifiers, its 12 cards, its defining (major) card, unrest odds, and the probes that limit the count and police anachronisms. Use whenever the user wants a new future event, crisis, war, climate shock, technology shift or "kịch bản" in the World Line, even if they only describe the future they want.
---

# Add a World Line scenario

Each Soul draws a fixed World Line from the authored scenarios (`content/future/scenarios.yml`, `docs/game-design.md` World). A scenario bends the Territory–year data of its window and has its own cards, drawn only while it is active where the Life lives. Read `docs/content-plan.md` (unit W1 and gates) and two existing scenarios with their cards (`content/events/future_*.yml`) first.

## 1. The entry in `content/future/scenarios.yml` (required)

Loader: `server/content/future.go` `loadFuture`.

- `id` unique, no `:`; `name` and `text` in Vietnamese. Fiction about the future: never name a real living person, company or party (the World Line probe rejects names such as trump, putin, google, openai, tesla, anthropic, vingroup).
- `probability`: 0 < p ≤ 1.
- `years: [from, to]`: `from` > 2025 (`PastEnd`), `from` ≤ `to` ≤ the last timeline year (`world.yml` `to`, 2150 since ADR 0026). The authored scenarios, briefs and period cards still stop at 2075 (ADR 0026 consequences), so keep `to` ≤ 2075 unless you also write cards for the later years.
- `territories`: Territory ids or `all` (a Territory added later is not in an existing list: Korea's came with 88117d14, so check the lists against `content/world/world.yml`).
- `modifiers` (at least one that bends Territory–year data): `mortality` 0.2–5 (multiplies), `battle_deaths` / `war_deaths` 0–1 (death-cause weights), `gdp` 0.2–3, `gini` −0.2–0.2, `unrest` 0–1 (summed over active scenarios, capped at 1; cards read it as `unrest`).
- **Append at the end of the file.** The draw (`server/internal/engine/worldline.go` `DrawWorldLine`) takes one random number per scenario in file order; inserting one in the middle changes every later scenario's draw for every Soul.
- **Count window**: `tools/worldlineprobe/probe_test.go` accepts 10–16 scenarios (12 today). Past 16, raise that bound in the same change (say why in the commit).

- **World Line Shift** (ADR 0031): a Life card may avert or provoke the scenario in the Life's Territory (`world: {avert|provoke: <id>}`); the scenario's cards and modifiers follow the Shift. Removing a scenario drops the Shifts of saved Souls on replay, so prefer keeping an id.
- **Offices** (ADR 0017): a scenario does not change the Polity, so the Office rows of `content/offices.yml` still apply. If it is meant to (a collapse, a new regime), that needs a new Polity in `content/world/world.yml` and its Office row; until then write the change as cards. A scenario card may read `office.*` (a minister facing the crisis) and use `office: {do: lose|demote}`.

## 2. Its cards (required: some; target 12)

- Each card carries `scenario: <id>`; it is drawn only while that scenario is active in the Life's Territory of Residence. Put them in a `content/events/future_*.yml` file (a new one, or the file of the same theme: `future_climate`, `_conflict`, `_health`, `_machine`, `_wave2`, `_w4`, `_territories_w3`). A card for one Territory also carries `brief: <territory>/2025-2075` (`future_korea.yml`).
- Every card: `status: draft`, a non-empty `scene: [..]` from `content/scene_vocab.yml` (the World Line and cycle probes fail on a new card without one), `once: true`, an age guard, `weight` 2–3.
- **Anachronism probe** (`tools/pathsprobe`): it ignores `scenario:` and treats the card as drawable from 1850. Any card whose text names something modern (internet, mạng xã hội, email, điện thoại thông minh, trực tuyến, tiền mã hóa, thẻ tín dụng, chứng khoán, cổ phiếu…) needs `year >= 2025` in its `when`. Put it on every scenario card.
- On every `bad: true` outcome add the unrest line used across the World Line: `odds: [{ when: "unrest >= 0.3", mult: 1.4, why: "thời buổi đang rối ren, chuyện xấu dễ xảy đến hơn" }]` (or a reason that fits the outcome).
- War or violence: `sensitive: true` and `heavy:` per `content/safety.yml`. No English words in the Vietnamese text (the probes reject stat and system names such as heat, unrest, soul, legacy).

## 3. The defining card (required for every scenario)

Add one card to `content/events/future_major.yml`: `salience: major`, `once: true` (the loader requires it with `major`), `scenario: <id>`, `status: draft`, `scene`, `when: "year >= 2025 && age >= 10"`, choices whose hard outcomes read `unrest` in `odds`. A major card is drawn before ordinary cards and skips the event-chance roll, so every Life that lives through the scenario meets it once. A scenario of `all` Territories fills the 2025–2075 major cell of every Territory in the coverage report.

The World Line probe (`server/internal/engine/world_line_probe_test.go`) also wants each scenario to have at least one card seen only by Lives that lived through it.

## 4. Docs (recommended)

Mark the unit in `docs/content-plan.md` (W1 lists the planned scenarios); `docs/game-design.md` changes only if the World Line rules change.

## 5. Check and hand over

1. `cd tools && go run ./contentlint ../content` — OK.
2. Proofread every Vietnamese line (AGENTS.md rules).
3. `make golden` (the World Line of the golden Soul may change: read the diff), then `make check`.
4. `cd tools && go run ./balancesim -future` prints how often each scenario is drawn against its probability.
5. `make content-coverage`: the scenario row should reach 12, and its major cells should be filled.
6. One commit, English message with the test count and "Vietnamese text proofread"; balance gates (`make balance-gates`) after the wave.
