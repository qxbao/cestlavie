<p align="center">
  <a href="https://clv.qxbao.dev/">
    <img src="docs/assets/screenshots/hero.jpg" alt="The C'est la vie title screen: a pixel-art village at dusk behind the words c'est la vie and a Bắt đầu button" width="900">
  </a>
</p>

<h3 align="center">Live one life. Then another. Every choice follows you through all of them.</h3>

<p align="center">
  <b>C'est la vie</b> is a life simulation grounded in real history, with a timeline from 1850 to 2150.<br>
  You are born somewhere real, in a year that really happened, live until you die,<br>
  face Judgment by the faith you kept, spend an Afterlife in its Realms, and are born again.
</p>

<p align="center">
  <a href="https://clv.qxbao.dev/"><img src="https://img.shields.io/badge/play-clv.qxbao.dev-C9A24C?style=flat&labelColor=171310&logo=googlechrome&logoColor=white" alt="Play at clv.qxbao.dev"></a>
  <a href="https://github.com/qxbao/cestlavie/actions/workflows/cd.yml"><img src="https://img.shields.io/github/actions/workflow/status/qxbao/cestlavie/cd.yml?branch=main&style=flat&labelColor=171310&color=C9A24C&logo=githubactions&logoColor=white&label=deploy" alt="Deploy"></a>
  <a href="https://github.com/qxbao/cestlavie/actions/workflows/balance.yml"><img src="https://img.shields.io/github/actions/workflow/status/qxbao/cestlavie/balance.yml?branch=main&style=flat&labelColor=171310&color=C9A24C&logo=githubactions&logoColor=white&label=balance%20gates" alt="Nightly balance gates"></a>
  <a href="server/go.mod"><img src="https://img.shields.io/badge/Go-1.26-C9A24C?style=flat&labelColor=171310&logo=go&logoColor=white" alt="Go 1.26"></a>
  <a href="web/package.json"><img src="https://img.shields.io/badge/React-19-C9A24C?style=flat&labelColor=171310&logo=react&logoColor=white" alt="React 19"></a>
  <br>
  <a href="LICENSE"><img src="https://img.shields.io/badge/code-AGPL--3.0-B33A2B?style=flat&labelColor=171310" alt="Code: AGPL-3.0-or-later"></a>
  <a href="LICENSE-CONTENT.md"><img src="https://img.shields.io/badge/content-CC%20BY--NC--SA%204.0-B33A2B?style=flat&labelColor=171310" alt="Content: CC BY-NC-SA 4.0"></a>
  <img src="https://img.shields.io/badge/language-Ti%E1%BA%BFng%20Vi%E1%BB%87t-white?style=flat&labelColor=171310" alt="Language: Vietnamese">
  <img src="https://img.shields.io/badge/rated-18%2B-white?style=flat&labelColor=171310" alt="Rated 18+">
  <img src="https://img.shields.io/badge/platform-browser%20%C2%B7%20PWA-white?style=flat&labelColor=171310" alt="Browser and PWA">
</p>

<h4 align="center">
  <a href="https://clv.qxbao.dev/">Play now</a> ·
  <a href="docs/game-design.md">Game design</a> ·
  <a href="GLOSSARY.md">Glossary</a> ·
  <a href="docs/roadmap.md">Roadmap</a> ·
  <a href="docs/adr/">Decisions</a>
</h4>

---

## Why C'est la vie

Most life simulators hand you a random life and a score. C'est la vie keeps three promises they do not:

- **History is real.** Where and when you are born is drawn from real births of that year. Child mortality, income,
  wars, land reforms, famines and emigration waves come from sourced Territory–year tables (Gapminder, HYDE, Maddison,
  Clio-Infra, HMD, UN WPP, UCDP…) and from sourced fact briefs for every Territory and period.
- **Dark paths are not punished by design.** A smuggler, a con artist, a corrupt official or a gang boss has expected
  outcomes comparable to a teacher or a merchant. Choices show their risk, never their odds, and after the roll one line
  says why it went the way it did. A bulk-simulation gate keeps the dark median within ±10% of the bright one.
- **Death is not the end.** A Life is judged by the faith it kept. The Soul spends an Afterlife in that faith's Realms
  (the Ten Courts of the Underworld, Heaven and Purgatory, Jannah, Valhalla, Gan Eden…), takes a Role and climbs it, crosses
  back to haunt or bless the living, and is reborn. The Cycle runs until the player ends it, or until the End of the Three
  Worlds in 2075 starts a new Kalpa.

<table>
  <tr>
    <td align="center" width="25%"><h3>12,213</h3>hand-curated cards<br>(12,008 reviewed)</td>
    <td align="center" width="25%"><h3>300 years</h3>of timeline, 1850–2150,<br>with 12 future scenarios</td>
    <td align="center" width="25%"><h3>17</h3>Territories in 12 countries,<br>115 emigration routes</td>
    <td align="center" width="25%"><h3>7 · 59</h3>afterlife Cosmologies<br>and their Realms</td>
  </tr>
  <tr>
    <td align="center"><h3>16</h3>Pursuits, from monk<br>to spy to trafficker</td>
    <td align="center"><h3>82</h3>Occupations with rank ladders,<br>plus state and army Offices</td>
    <td align="center"><h3>10</h3>Afterlife Role ladders<br>with quest lines</td>
    <td align="center"><h3>100%</h3>deterministic: every Life<br>replays from seed + choices</td>
  </tr>
</table>

<sub>Counts from <code>tools/contentcoverage</code> on 2026-11-29. Every card is declarative YAML, written against a
sourced brief, checked by a linter and a separate wording pass, and approved by a human before release.</sub>

## A Life, start to finish

> [!NOTE]
> Every screenshot below is a real capture of the game running on this repository, not a mock-up.

### Sign the contract

The game opens on a contract in Nam Tào's ledger of births: you are 18+, you know life holds war, crime and grief, and you
may ask for the heaviest scenes to be softened (you can change that at any time).

<p align="center"><img src="docs/assets/screenshots/contract.jpg" alt="The Khế ước đầu thai contract on a lined paper scroll, with two terms, a checkbox to soften heavy scenes and a signature line" width="820"></p>

### Be born

The year is drawn across 1850–2025 (or an era you pick), and the place by the real number of births in that year. Your
page in the ledger names the Territory, the Polity that rules it, your Birth Standing, your family's income band and the
life expectancy you were born into.

<p align="center"><img src="docs/assets/screenshots/birth.jpg" alt="A birth record: name, year with its sexagenary-cycle name and a red seal, Territory, Polity, Standing, household income band and life expectancy" width="820"></p>

### Live it, year by year

The clock runs in real time, 1× to 16×, with pause and an auto mode. Each year is a pixel-art diorama of your Territory and
era with your family at their ages in front of it, and a ledger of what happened: your Focus for the year, family events,
money milestones, sourced history notes, and small Moments of everyday life. On the sides: your stats and Skills, your
Pursuit and Occupation, your money in the local currency of the time, the people in your life, and a map of your years.

<p align="center"><img src="docs/assets/screenshots/life.jpg" alt="The play screen: identity and stats on the left, a pixel-art city scene at dusk, the yearly Focus and the life ledger in the middle, Pursuit, relations and the year map on the right" width="900"></p>

### Choose

Every two or three years a decision stops the clock. Choices show a qualitative risk (low, medium, high, reckless) and a
hint of what they touch, never a percentage. Dark and bright options sit side by side.

<p align="center"><img src="docs/assets/screenshots/decision.jpg" alt="A decision card offering a loan: six choices from no loan to a loan shark at 30% a year, each with a risk chip" width="900"></p>

### Die, and be judged

A death sequence walks back through the Life in seven frames, then opens its record: the facts of the Life, how it
compares with everyone born the same year, and a multi-axis Legacy (wealth, power, longevity, happiness, lineage,
historical mark; infamy counts like fame). There is no total score.

<table>
  <tr>
    <td width="50%"><img src="docs/assets/screenshots/death.jpg" alt="One frame of the death sequence: the family gathered in a grey village scene, with the line Người thân ghi tạc tấm lòng ấy suốt đời"></td>
    <td width="50%"><img src="docs/assets/screenshots/legacy.jpg" alt="The Life record on paper: the facts of the Life and a Legacy radar with six axes"></td>
  </tr>
</table>

Judgment follows the rules of the faith the Life kept: Buddhist and folk Souls stand before the Ten Courts, Christians
face Heaven, Purgatory and Hell, Muslims Barzakh, Jannah and Jahannam, Ásatrú Valhalla and Hel, Jews Gan Eden and
Gehinnom. A Soul that deliberately chose atheism for a Life simply dissolves when that Life ends.

<p align="center"><img src="docs/assets/screenshots/judgment.jpg" alt="The Judgment card in the cold blue Underworld: the Soul waits before the Ten Courts of Yama" width="900"></p>

### Live the Afterlife

The Afterlife is played like a Life, with its own stats (merit, karma, soul strength, memory of past lives, Veneration
from the living), its own money (spirit money burnt by descendants), Realm Pursuits, and Afterlife Roles with rank
ladders and quest lines. This Soul became a clerk of the Underworld courts and climbed from gate guard to soul
collector, crossing back to the mortal world on the seventh-month ghost festival and to fetch the dying.

<p align="center"><img src="docs/assets/screenshots/afterlife.jpg" alt="The Afterlife screen in the Ten Courts: the Soul's Role and rank, Afterlife stats, a quest journal with finished quest lines, and the ledger of years in the Underworld" width="900"></p>

When it is ready, the Soul walks through a Rebirth Gate (or is thrown through one) into a new Life, carrying Imprints
of what it did before. The Gate offers births from 1850 to 2026, and a lineage birth keeps its own year. At the End
of the Three Worlds in 2150, each Soul still in the Cycle can let go or cross into a new Kalpa that starts in 1850.

<p align="center"><img src="docs/assets/screenshots/end-of-worlds.jpg" alt="The Diệt vong tam giới card: the three worlds collapse into light, and the Soul chooses to leave the Cycle or cross into a new Kalpa" width="900"></p>

### Anywhere

Responsive down to 375 px, with a tab bar for the side panels, and installable as a PWA.

<p align="center"><img src="docs/assets/screenshots/mobile.jpg" alt="Three phone screens: the title screen, a year in a Chinese city with the Focus picker, and a decision about schooling after lower secondary" width="760"></p>

## Under the hood

```
 content/ (YAML + JSON Schema)      proto/ (buf)
        │                               │
        ▼                               ▼
 server/content ──► server/engine ──► server/internal/rpc ──► web/ (React 19, Vite, Tailwind v4)
   load + validate    pure, seeded,      ConnectRPC, Postgres     year clock on the client,
                      no I/O             (pgx, sqlc, goose)       Canvas pixel-art scenes
```

- **A pure, deterministic engine.** `server/internal/engine` has no I/O, no wall clock, no global RNG. A Life is a
  function of (seed, birth year, content version, choice log), so every Life and every Soul can be replayed exactly, and
  a Soul saved on older content replays onto the new content when it is opened ([ADR 0018](docs/adr/0018-souls-move-to-new-content.md)).
- **Content is data.** Events, Moments, Occupations, Offices, Realms, Roles, emigration routes and World Line scenarios are
  YAML with expr-lang conditions ([ADR 0003](docs/adr/0003-content-as-declarative-data.md)). No LLM writes content at runtime.
- **Life facts** let a storyline span decades: an addiction, a lawsuit, prison, military service, a long illness, a
  feud ([ADR 0012](docs/adr/0012-life-facts.md)).
- **Pixel-art scenes** are composed from a sprite atlas kept apart from the renderer, so hand-drawn art can replace it
  ([ADR 0009](docs/adr/0009-pixel-art-scenes.md)).
- **Balance is measured, not guessed.** `tools/balancesim` plays thousands of Lives per proof path and asserts the
  balance targets (dark vs bright medians, spread, pacing, Afterlife reach) in a nightly gate.
- **Safety by design.** Heavy scenes carry tags that can be softened, help lines appear where they matter, and some things
  are never a choice ([`content/safety.yml`](content/safety.yml)).

Every hard-to-reverse decision is written down in [`docs/adr/`](docs/adr/).

## Run it locally

Requirements: Go 1.26+, Node 22+ with pnpm, Docker (for Postgres), `golangci-lint`, `sqlc`.

```sh
make dev-db                          # Postgres via docker compose on port 55432 (override with PG_PORT)
CONTENT_DIR=content go run ./server/cmd/server   # ConnectRPC API on :8080, content read from disk
cd web && pnpm install && pnpm dev   # the game at http://localhost:5173 (proxies RPC to :8080)
```

Set `DATABASE_URL` if Postgres is not on the default `127.0.0.1:55432`. Production is one self-contained binary (`make build` embeds
the built web app and `content/` into `bin/server`; `CONTENT_DIR` and `WEB_DIR` override the embedded copies for development) shipped as one Docker image behind a Cloudflare tunnel: [`docs/deployment.md`](docs/deployment.md).

### Verify

```sh
make check            # fast gate (≤ 60 s): Go and web lint, Go and web tests, content linter
make check-slow       # Postgres integration through testcontainers (needs Docker)
make balance-gates    # bulk balance simulations (tens of minutes; nightly in CI)
make content-release  # release gate: fails while any card is still a draft
make gen              # regenerate code from proto and SQL
make world-data       # download the raw sources and rebuild content/world/
```

Tests live only at seams, and a bloated suite is treated as a defect: read the rules in [`AGENTS.md`](AGENTS.md) and
[ADR 0004](docs/adr/0004-seam-only-tests-two-gates.md) before adding one.

### Content pipeline

Each card carries `status: draft|reviewed`, an optional `sensitive` flag and an optional `brief` id: the sourced facts
of one Territory × period bucket (`content/briefs/<territory>/<period>.yml`). Drafts follow the brief, pass the linter
and a separate wording and accuracy pass, and a human approves them on the dev-only review page.

```sh
cd tools && go run ./contentreview print ../content vietnam_north/1945-1975   # a bucket's brief and cards, for a reviewer
make dev-server                      # server with the dev-only review API
pnpm --dir web dev                   # then open http://localhost:5173/#/review
make content-coverage                # what is covered and what to write next (report in docs/reports/)
```

Adding a Territory, Faith, Occupation, Pursuit, emigration route, World Line scenario or engine feature has its own
step-by-step skill in `.agents/skills/` (index in [`docs/workflow.md`](docs/workflow.md)).

## Repository layout

| Path | What lives there |
| --- | --- |
| [`server/`](server/) | Go: `engine` (pure rules), `content` (loader and validation), `internal/rpc` (ConnectRPC), `internal/store` (Postgres), `balance` |
| [`web/`](web/) | React 19 + Vite + strict TypeScript + Tailwind v4 + TanStack Query; scenes in `web/src/scene/` |
| [`content/`](content/) | Every card, Realm, Role, Occupation, route and scenario as YAML + JSON Schema; `content/world/` is generated |
| [`proto/`](proto/) | The API contract (buf) |
| [`tools/`](tools/) | `contentlint`, `contentreview`, `contentcoverage`, `balancesim`, `worlddata`, `polishcheck` |
| [`docs/`](docs/) | Design, UI design system, roadmap, workflow, data sources, ADRs |

## Acknowledgements

C'est la vie builds openly on the "live a random life drawn from real statistics" genre and on
[1in8b.life](https://1in8b.life) in particular ([ADR 0010](docs/adr/0010-build-openly-on-1in8b.md)): its patterns are
reused and, where we can, improved, and every deviation is recorded in
[`docs/reference/1in8b-deviations.md`](docs/reference/1in8b-deviations.md). Its text, names, art, logo and palette are
never copied. World data comes from the open sources listed in [`docs/data-sources.md`](docs/data-sources.md).

## License

Code: [GNU AGPL v3.0 or later](LICENSE). Game content (`content/`), art (`web/src/scene/atlas/`, `web/public/`) and
player-facing text: [CC BY-NC-SA 4.0](LICENSE-CONTENT.md). Third-party data and fonts: [`NOTICE`](NOTICE).
