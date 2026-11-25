---
schema: 1
id: 01M89JBG47Z1J5ZH0AY7S5S5SW
type: rule
status: verified
title: Proofread player-facing Vietnamese text
scope:
  paths:
    - content/**
    - web/src/i18n.ts
evidence:
  - path: AGENTS.md
    lines: 41-51
    fingerprint: lines:0b6dc96f143de61d
origin:
  kind: agent
  session: 6fce0970-4740-4175-979a-06a50ee5310b
  commit: c9203a4bd9d8738bb242d101363280e8deda6012
author: orca <dquanbao@gmail.com>
reviewed_by: orca <dquanbao@gmail.com>
reviewed_at: "2026-11-25T20:09:43Z"
confidence: high
version: 1
created_at: "2026-11-25T14:39:30Z"
updated_at: "2026-11-25T15:16:41Z"
verified_at: "2026-11-25T20:09:43Z"
status_reason: người duyệt chấp nhận
---

Player-facing Vietnamese strings ship as-is: proofread every added or changed line (spelling, tone marks, e.g. hối lộ not hồi lộ), use the modern tone-mark style (hòa, khỏe), never put English stat names (Heat) in Vietnamese text, keep the player's gender unknown (bạn), avoid sexual double meanings around children (bắt nạt, never hiếp), and use the settled display names from web/src/i18n.ts. A phase-3b agent shipped 'hồi lộ' and 'Đứa lớn hiếp đứa bé'; see AGENTS.md section 'Player-facing Vietnamese text'.
