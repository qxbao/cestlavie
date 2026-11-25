---
schema: 1
id: 01M89BY5S9A3ETQDY2DSNDQD17
type: rule
status: verified
title: Docs and commit messages are written in English
scope: {}
evidence:
  - path: docs/game-design.md
    lines: 1-3
    fingerprint: lines:e3ffdb5c69d93902
  - path: GLOSSARY.md
    lines: 1-5
    fingerprint: lines:df767a1dd1fb156a
origin:
  kind: agent
  session: 6fce0970-4740-4175-979a-06a50ee5310b
  commit: 425b646d7b92e1bd650d104daf0a38a81070546e
author: orca <dquanbao@gmail.com>
reviewed_by: orca <dquanbao@gmail.com>
reviewed_at: "2026-11-25T12:47:32Z"
confidence: high
version: 1
created_at: "2026-11-25T12:47:22Z"
updated_at: "2026-11-25T12:47:32Z"
verified_at: "2026-11-25T12:47:32Z"
status_reason: người duyệt chấp nhận
---

All repository documentation (README, AGENTS.md, CLAUDE.md, GLOSSARY.md, docs/**, ADRs, code comments) and all git commit messages are written in English. Player-facing in-game content is the exception: it is Vietnamese-first via i18n keys (see docs/game-design.md, Content). GLOSSARY.md keeps English canonical terms with the Vietnamese in-game label in parentheses.
