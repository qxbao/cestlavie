# How this project is run

How work moves from an idea to a commit. Read this with `docs/roadmap.md` (what is done, what is in flight, what is next) and `docs/game-design.md` (what the game is). Decisions are settled there; this file is about process.

## Planning

- New scope is settled with the user in a grill round (`/grill-with-docs`): questions in numbered rounds (Q1…Q84 so far), each with a recommended answer. Settled decisions go straight into `docs/game-design.md`, new terms into `GLOSSARY.md`, hard-to-reverse ones into `docs/adr/`.
- The user wants only the questions that are genuinely theirs; obvious engineering choices are made and mentioned, not asked.
- The roadmap (`docs/roadmap.md`) lists every phase with an effort weight; progress = done weight / total. Update it, including **Current work**, in the same commit that lands a phase.

## Phases run through Bint

- Each phase is a Bint ticket (`bint task new … --workflow b-do`) under the parent plan ticket `01M89BPP6R8H4NW8AGPKJ1Q14K`, with `--criteria` (checkable), `--allow` scope, constraints pointing at the design/ADRs, and `--depends-on` for order. The default verify command is `make check && make check-slow` (`.bint/config.yml`).
- Run long Bint commands (`bint run b-do`, `bint run resume`) as background processes of the agent session, not through the `!` prompt prefix: the prefix has a time limit and killed a run mid-review once.
- Prefer `--worktree` for a ticket that does not touch content cards, so the user can polish or review content on the main tree meanwhile. A `--shared` ticket owns the tree: do not edit files while it runs (its read-only review blocks on any change).
- **Commands only the user may run** (Bint refuses them inside Claude Code, `!` included, because it sees `CLAUDECODE`): `bint task approve`, `bint run resume --accept | --fix-round | --drop-goal | --slice`, `bint knowledge approve`. Ask the user to run them in a separate terminal.
- A frozen goal gate that failed for an environmental reason (e.g. Docker could not map a port) is not re-run by `resume` or `bint task verify`; the way out is `--drop-goal` (the probe files stay and still run in `make check`). A probe that reads a file which no longer exists has to be fixed by hand after the task stops.
- When b-feat reports that a frozen probe itself is broken (it cannot go green in any implementation, e.g. a nil map or a missing file), check the claim, fix the probe line by hand and ask the user for `--drop-goal` straight away: Bint rejects any edit to a frozen probe, so `--answer` only buys one wasted b-feat run.
- Check `bint task set` results with `bint task show`: additions have been silently lost once.

## After a ticket finishes (before committing)

1. Read the review findings yourself; fix the medium/high ones the fix round left (it often does little) — small fixes are done directly, not as new tickets.
2. Run both gates yourself: `make check` (fast, budget 60 s, fails above 120 s; currently ~33–36 s on an idle machine) and `make check-slow`. The budget is measured on the 32-core developer machine; CD (`.github/workflows/cd.yml`) runs on a 4-vCPU runner and overrides it (`BUDGET_WARN`/`BUDGET_FAIL`, with `GOGC=100` and `GOMEMLIMIT` to fit its 16 GB), so a suite that grows shows up here first. The run samples the CPU before its steps start (`scripts/cpu-busy.sh`): on a machine already `BUDGET_BUSY` (50) % busy with other work, such as a balance run, going over the hard limit is reported as a warning, not a failure; rerun on an idle machine to measure. Bint only knows what its verify command ran.
3. Open the game in a real browser for anything visible: a phase once passed every test while the page crashed in Chrome.
4. Proofread new player text (rules in `AGENTS.md`, "Player-facing Vietnamese text"), at least by a machine scan for the hard rules, and read it against the author's voice (`docs/vietnamese-voice.md`).
5. Update the golden replay only for an intended change and say why in the commit: `make golden` re-searches its seeds and rewrites `golden.json` with the `golden.sha256` fingerprint; review the diff. Engine tests run on the fixture catalogue of `server/internal/engine/testdata/fixture` or search seeds with `seedsearch.First`, never a pinned seed on shipped content (ADR 0014).
6. Commit one phase per commit, English message ending with the Co-Authored-By line; keep human review batches and tool fixes in their own commits. Never commit `.bint/config.yml` edits you did not make.

## Adding a new unit

Each kind of unit has a skill with its full checklist (every file, lint fixture, test list and doc it touches), in
`.agents/skills/<name>/SKILL.md` (a short pointer of the same name sits in `.claude/skills/`). Load it before starting:

| Unit | Skill |
|---|---|
| a Faith, a branch or an Afterlife Cosmology | `add-faith-cosmology` |
| a country or Territory | `add-territory` |
| an emigration route (also part of every new Territory) | `add-emigration-route` |
| an Office row for a Polity (part of every new Territory or Polity; ladders in `content/offices.yml`, ADR 0017) | `add-territory`, step T1b |
| an Occupation | `add-occupation` |
| a Pursuit | `add-pursuit` |
| a World Line scenario (2025–2075) | `add-scenario` |
| a life arc built on Life facts | `add-fact-arc` |
| an engine feature or system | `add-engine-feature` |

More cards for an existing unit need no skill of their own: measure with `content-coverage`, write by the content
pipeline below in the author's voice (`docs/vietnamese-voice.md`), polish with `vi-voice-polish`, refine older text with `vi-voice-refine`.

## Content pipeline

Adding content (ADR 0014): `make check` runs engine tests on the fixture catalogue, so new cards do not break it. The golden replay runs on shipped content: after a content change run `make golden` (it searches the seeds again) and commit the diff. The balance gates (`make balance-gates`) measure the shipped catalogue on purpose: pacing, dark vs bright, every Realm reachable, Afterlife vs Life density. Run them after a content wave; a red gate means retune the content (weights, `when`, odds), not the gate.

Order for every content wave: **Bint writes (draft, in the author's voice: `docs/vietnamese-voice.md`) → Gemini polishes the voice → AI pass checks wording and accuracy (checked) → human reviews (reviewed) → commit**.

- Polish: the user runs Gemini/Antigravity with `.agents/skills/vi-voice-polish`. `make polish-todo` lists what is due (the ledger `content/reviews/polish.yml` skips what was polished, unless its wording changed); `make polish-check` (tools/polishcheck) rejects any change that is not player wording. Status changes are accepted only when a review verdict backs them.
- AI pass: `cd tools && go run ./contentreview print ../content <bucket>` to read a bucket with its brief, `… record … <card> ok|flag "note"` to record; ok moves draft → checked.
- Human review: the dev review page (`make dev-db`, `make dev-server`, `pnpm --dir web dev`, open `#/review`); the "Mẫu 20%" button per group shows exactly the cards a human must read.
- Release gate (`make content-release`): sensitive cards reviewed, every other card at least checked, a 20% human sample per group, and a flagged group reviewed in full.

## Playtesting

Play the game through its API like a player (and hand the Soul to the browser when the view matters) with the `playtest` skill (`.agents/skills/playtest/`, CLI `scripts/play.py`); its report goes to the git-ignored `docs/reports/`.

## Local environment notes

- Postgres for the project runs on port 55432 (`make dev-db`); a native Postgres on 5432 exists on the dev machine and must not be touched.
- To show the game without disturbing a running ticket, run it from a detached git worktree of `HEAD` on spare ports (server `ADDR=127.0.0.1:18090`, web `DEV_API=http://127.0.0.1:18090 pnpm dev --port 5190`). Stopping the background shell leaves the node/server process alive: stop the process listening on the port afterwards.
- `make build` (web build, then `make assets`, then `go build`) produces `bin/server`, one binary with the web app and `content/` embedded from `server/assets/` (git-ignored; only `.gitkeep` placeholders are committed, so `go build`/`go vet` work without it). Run it with no `CONTENT_DIR`/`WEB_DIR`; set them only to read from disk (dev). A binary built without assets and no `CONTENT_DIR` refuses to start. The content version hash is identical either way.
