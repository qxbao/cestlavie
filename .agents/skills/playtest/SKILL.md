---
name: playtest
description: Playtest C'est la vie as a real player through its ConnectRPC JSON API with the bundled CLI (`scripts/play.py`), from birth through Judgment, the Afterlife and rebirth, and turn what you meet into a report of bugs, logic errors, Vietnamese text slips, UI/UX friction and mechanics ideas, each with evidence. Use it whenever the user asks to play the game, test a path or a fantasy (crime boss, tycoon, general, party secretary, monk…), reproduce a run, check that a change feels right in play, hunt bugs by playing, or fan out several agents to play different paths, even if they only say "chơi thử" or "test the game".
---

# Playtest

A playtest is play with a notebook. You live a Life the way a player chasing a goal would, and every time the game says something that does not fit what you know of the Life, you write it down with the evidence that lets someone else see it too. The engine is the same one the web client calls, so what you find through the API is what players meet.

## 1. Get a server and a session

The Go server must be running (`make dev-db`, then `make dev-server`; it listens on `:8080`). `scripts/play.py` talks to it directly; set `CLV_API` to reach another one, such as a copy of your working tree on a spare port (`docs/workflow.md`, "Local environment notes"). Read the script's docstring once (`python -X utf8 scripts/play.py`); it is the command reference.

```bash
P="python -X utf8 .agents/skills/playtest/scripts/play.py"
$P boss new vietnam 1970      # session "boss": a fresh guest account and a new Soul (a country id draws a Territory; `vietnam_south`, `korea_north`… pick one; `-` leaves country or year to the draw; `--gentle` starts with "Bớt cảnh nặng")
$P boss status                # stats, money, work, Office, facts, open Pursuits, Figures, any pending scene
```

`new` prints the server's `contentVersion`. A server started before the latest commits plays old content and old rules: compare with the version `cd tools && go run ./contentlint ../content` prints for the tree, and when they differ, start your own server on a spare port from the tree (`cd server && ADDR=127.0.0.1:18090 CONTENT_DIR=../content go run -tags dev ./cmd/server`, then `CLV_API=http://127.0.0.1:18090`) rather than restart the user's.

Each `new` makes its own guest account; `new` again under the same session name rolls a fresh Soul (useful when a birth dies in its first years). That keeps the user's own Souls (an account holds at most 8) and sign-in untouched; never delete a Soul you did not create. Session state lives in the system temp dir (`CLV_PLAY_DIR` to move it), one file per session name, so parallel sessions never collide.

## 2. Play like a player

Pick a goal before the first year (become General Secretary, build a business empire, run a gang, reach Nirvana) and let it drive every choice. Advance in small steps (`adv 1`) and, every few years, use the levers a player has:

- **Pursuit**: `pursuit <main> [secondary]` as soon as the age opens it; milestone cards change it too.
- **Focus**: `work focus <id>`; `status` lists the options for the age.
- **Work**: `work search`, then the job board card; `work apply <occupation>`; credentials and night school.
- **Spend & invest**: `spend` lists every row with its choice id; `choose <choiceId>` takes it. Rows include assets, businesses (`Tìm hiểu việc khởi nghiệp` plans an offer card), the Office bids of "Quan lộ" with what an Office still asks, the gang and Heat rows, and "Lối sống" settings.
- **A business you own**: its actions (expand, hire, borrow, sell, close) are in `raw GetLife --path life.investments.businesses` under `actions[].choiceId`.
- **Karma, what-if, maps** (through `raw`): `raw GetLife --path life.karma` (the "Nợ ân oán" debts); `raw GetTurningPoints` lists the three answers that moved the Life most, and `raw BranchSoul '{"action":N,"choiceId":".."}'` saves a branch as a new Soul (the session keeps the old one: read the new `lifeId` from the reply and use `raw ... '{"lifeId":".."}'` or the browser to play it); `raw GetCycleMap` and `raw GetDailyLot` (today's Fate Lot) are read-only. Try a debt, a Rite (kin duties come as cards and yearly ledger lines) and a hard year when the goal allows.
- **Afterlife**: the Realm's Pursuits include the way to the Rebirth Gate (`pursuit <gate pursuit id>`); Judgment, the Gate, Mạnh Bà's potion and the End of the Three Worlds come as pending scenes you answer with `choose`.

`run` fast-forwards with a simple policy (it stops at a stage change and before Judgment, an Offer, the Gate, the potion or the Kalpa; `--through-scenes` goes on) (`--prefer word1,word2` picks the first choice whose id or label holds a word). Use it only to cross stretches that do not matter to your goal, then go back to `adv 1` and real choices; a run on autopilot finds the engine's defaults, not a player's experience.

When an illness, a debt or an arrest line appears, step with `adv 1`: what follows comes as cards in the next years, and `adv 5` would answer nothing but also show nothing in between.

Read every line `adv` prints. The ledger, the card text and the numbers are your instruments. Money has two units: a row's `price` is nominal (the Territory-year's currency, what the web shows) and the ledger's `money±` is real (constant dollars); `spend` prints both, so compare `(real …)` with the ledger before calling a price wrong.

The server keeps only the action log: `status` (`GetLife`) shows the Soul at the last logged action, and a card or scene that `adv` reached (the End of the Three Worlds included) appears again on the next `adv`, which re-simulates the same years. The web client does the same on reopening, so a pending card missing from `status` is not a finding.

## 3. Hunt

A finding is anything a player would notice as wrong. Keep these classes in mind while reading:

- **Bug / blocker**: an RPC error, a stuck state, a goal the levers cannot reach, numbers that cannot be (a mother of 12, savings that vanish, a price above any savings for decades).
- **Logic**: a card that ignores the Life (era, Territory, age, sex, job, wealth, family, service or prison, faith), an outcome that contradicts its choice, history missing or misplaced, a Judgment that does not match the Life.
- **Text**: Vietnamese typos and tone marks, English in Vietnamese text, an assumed gender, a system-like line shown to players (rules in `AGENTS.md`, "Player-facing Vietnamese text").
- **UI/UX** (in the browser, step 4): what a player cannot find, cannot read, or cannot undo.
- **Mechanics**: whether the fantasy is reachable and fun; pacing, agency, repetition, balance; the verb a player reaches for and does not have.

Tell **unreachable** from **unlucky** before you call a goal broken: grep the cards that serve it (`pursuits: [monk]`, an Occupation's rank `cards`, a spend's `plan`) and read their `when` and weight against what the Life has. A goal whose cards all need something no lever gives (a Faith, a fact, a Credential) is a finding about the missing lever; a goal whose cards are open but light is about pacing (`event_chance` in `content/life.yml`).

Record each finding with its **evidence**: session, year and age, the card or line id (`[event/<id>]`), the exact Vietnamese text, and the numbers. Then confirm the cause before you report it: grep `content/` for the card and read its `when`, or `server/internal/engine/` for a system line, and cite `file:line`. Check `docs/game-design.md` and `docs/adr/` before calling something a bug: a surprising rule may be a settled decision (the Afterlife runs on mortal years up to the End of the Three Worlds in 2150, and no Life is born after `last_birth`, ADR 0026, for instance), and then the finding is about how the player is told, not the rule. Likewise a Rebirth Gate offers 1, 2 or 3 options by the Afterlife Record's grade (ADR 0022): a short list is a finding only when its options ignore the Soul (another country, a Faith it never held).

## 4. Look at it in the browser

Open the same Soul in the web client when a finding is visual or you need the player's view. Open the client on an origin the user is not signed in on, so the guest token is the one in use:

1. Open `http://[::1]:5173/` (or the spare-port client you started); `localhost` keeps the user's own session.
2. Set the token in that origin, then reload and sign the contract if asked:
   `localStorage.setItem("cestlavie.token", "<$P <session> token>")`
3. Continue the Soul from the list.

Several agents on one origin overwrite each other's token (2026-11-30: four of seven agents saw another Soul). Give each agent that opens the browser its own origin, a port of its own: `pnpm --dir web exec vite --port 5181` (5182, 5183…; each port keeps its own `localStorage`, the dev proxy still reaches the API on `:8080`), and open `http://[::1]:<port>/`. Without one, set the token right before every look and check the name on screen.

Close the tabs and stop any server you started when you are done.

## 5. Report

Write the report to `docs/reports/playtest-<yyyy-mm-dd>.md` (git-ignored) in the user's language: the Lives played (who, where, what goal, how far they got, how they ended, the Judgment and the Afterlife), then the findings grouped by class, most severe first, each with its evidence and the `file:line` you confirmed. Separate what you verified from what you only saw once. Give the user the short version in chat with the path.

## Fanning out

Several paths at once go to subagents, one goal, one session name and one web port each (step 4) (subagents run on the `sonnet` model in this project). Give each one its own state directory (`CLV_PLAY_DIR=<its scratchpad>/play`) and tell it to keep any helper script there too, never at a shared path: on 2026-12-02 two agents both wrote `D:\DevTemp\p.sh`, and one played its commands on the other's Soul. Brief each one with: this skill's path (`.agents/skills/playtest/SKILL.md`), the goal and the start (`new <country> <year>`), "play by hand with the levers of step 2, `run` only across stretches that do not matter", read-only on the repository, and the report format of step 5 returned as their final message (at most about 900 words). Merge their reports into yours, and recheck any finding you pass on that you did not see yourself: a subagent's claim can be wrong, and a playtest report is only as good as its evidence.
