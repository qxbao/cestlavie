# ADR 0017 — Offices: a ladder of state power above the Occupations

## Context

Every Occupation has three ranks, and the highest a Life can reach in the state is "Người đứng đầu công sở"
(`civil_office`), "Thiếu tá" (`military_officer`) or "Người đứng đầu đường dây" (`corrupt_office`). No Life can become
a minister, a general, a head of state or the head of a ruling party, although the civil, military and corrupt
paths are three of the six proof paths and their genre (1in8b) lets a Life spend its way up through campaigns and
lobbying, one level after another. Promotion is a passive yearly roll (`occupation.go`, `advanceWork`) that reads
Skill, seniority, Relations and patrons, never Power or Renown, and no spend touches a rank. Titles and the way up
differ sharply by Territory and period (a Nguyễn Thượng thư, an American President, a General Secretary in Hanoi or
Beijing), while Occupation rank names are one fixed string each and the loader caps a ladder at six ranks. Settled
with the user in the grill session of 2026-11-29.

## Decision

**A separate unit, the Office.** Occupations keep their three ranks. An Office (Chức vụ) is a position of state power
held on its own ladder above them. A Life holds at most one Office at a time, alongside (in place of the pay of) its
Occupation.

**A table per Polity.** A content table lists, for every Polity of every Territory from 1850 to 2075 (optionally split
into year spans inside a Polity), two tracks, `politics` and `army`, each a ladder of Offices with their Vietnamese
titles, pay multiplier, minimum years, retirement age, term (for elected Offices) and the track allowed into shared
Offices such as the minister of defence (from the army track in Vietnam, China and the USSR; from the politics track
in the USA and Britain, where a general resigns first). A row also declares its **way up**: `election` (USA, Britain,
India, the Republic of Vietnam), `appointment` (party states: the DRV and SRV, the PRC, the USSR) or `court` (Đại Nam,
Qing, the Russian Empire: exam degrees and recommendation). The row's way words the bids of the politics track; a bid
on the army track always reads as the way `command` (a rank is sought from superiors, never from voters; 2026-12-02
playtest). Colonial Polities set a lower ceiling for native Lives
(a Tổng đốc, a Thượng thư of the protectorate court). A row may close Offices to women where history did (the Nguyễn
and Qing courts; American elections before 1920), with a plain Vietnamese `locked` line. No row offers a throne or
any hereditary rank. contentlint refuses a Polity without a row.

**Ways in.** The first Office opens to a Life at the top rank of `civil_office` (plus `lawyer`, `reporter` and
`administrator` where the way up is `election`), of `military_officer` (army track), or of `corrupt_office` and
`bribe_broker` (politics track, carrying its Heat); to the owner of a large Business where the way up is `election`; to a
Life pulled in by a patron Figure; and to a revolutionary Life when its revolution wins in history (Russia 1917,
Vietnam 1945, India 1947, China 1949), at a rank set by its seniority and Power. The top of the army track may
cross to the politics one (a general standing for President).

**Climbing is spending, as in 1in8b.** Above the first Office there is no passive roll. The loader writes, from the
table, one spend row per next Office in a new Spend & invest group "Quan lộ" (shown only to a Life past a way in):
*Vận động tranh cử*, *Vận động hành lang*, *Chạy chức*, by the row's way up. Its price rises with the rank; each spend
is one attempt, which may cost the Money and fail. The odds read Power, Renown, Relations, patron Figures and years in
the current Office, and fall with Heat; they are shown in words (*khó*, *có cửa*), never as a percentage. An election
row adds a won-or-lost vote at the end of its term. Nothing guarantees the top.

**Holding and losing Office.** Each Office has its pay multiplier and its own cards, as Occupation ranks do. A term
ends with re-election where the row says so (an American President: 4 years, two terms from 1951). An Office is lost
by a lost vote, a purge or party discipline, dismissal at court, a scandal when Heat is high (which may lead to
prison, ADR 0015), a rare assassination, or retirement age; the Life falls to a lower Office or back to the top rank of
its Occupation and may climb again.

**Coups are playable.** A Life holding a high military Office (a general or above), or a minister with high Power,
may attempt a Coup (Đảo chính) where its row sets `coup: true` (e.g. the Republic of Vietnam 1955–1975, Russia
1917–1924 and 1991, the Republic of China 1912–1948). It is a decision chain over several years (prepare, win allies,
strike), each step costing Money and Heat and liable to be exposed. Success puts the Life in the top Office by the way
"coup", with a counter-coup risk for some years; failure means execution, prison or exile (a route from
`content/routes.yml`).

**The world does not bend, yet.** The Life's Office is personal. A successful coup or election does not change the
Polity, the World Line or the history cards of others; a history card that names the holder of the Office the Life now
holds (the assassination of Prime Minister Indira Gandhi in 1984) carries a guard on `office.*` and is skipped for that
Life. The `when` env reads `office.track`, `office.rank`, `office.top` and `office.way`. Letting a powerful Life shift
the World Line stays the roadmap item that needs its own ADR; Offices are its first hook.

**Deeds.** Office actions record Deeds for Faith to judge (ADR 0002): `coup`, `purge_rival`, `vote_buying` and
`honest_service`.

## Consequences

- Office cards are written per way up and per rank, shared across Territories, with titles filled in from the
  table; a first wave of about 90–110 draft cards (2–3 per Office, one per way of losing Office, 6–8 for the coup
  chain, a few for each revolution year). Cards for a single Territory (a Nguyễn Thượng thư's audience) come later.
- Balance targets (reported by `balancesim`, not yet a gate): of the Lives that top a civil or military Occupation,
  about 3–8 % reach a minister or general and under 0.5 % the top Office. Holding Office feeds the Power and Renown
  axes of Legacy; the existing balance gates must still pass. Measured on 2026-11-29 (`balancesim -offices 4000`,
  random answers, a bid whenever one is affordable): of the Lives that top `civil_office`, 4.0 % reach the fourth
  rung or higher and 0.6 % the top; of those that top `army_service`, 5.6 % become a general and 0.2 % reach the top
  of the army track; the corrupt path climbs less far than the civil one. What held the civil path back was the
  price of each bid, not the odds: the price rises 0.3 median-income years per rung. A colonel's step to general
  carries its own penalty (`odds.army`), and seniority counts for five years at most.
- Adding a Territory, or a World Line scenario that changes a Polity, now needs an Office row; the `add-territory`,
  `add-scenario`, `add-occupation`, `add-pursuit`, `add-engine-feature` and `content-coverage` skills say so.
- The golden replay changes once, since the spend panel gains the group.

## Considered options

- **Lengthen the Occupation ladders** (raise the six-rank cap, add ranks to `civil_office` and `military_officer`).
  Rejected: titles and ways up vary by Polity, so every rank would need a `when` per Territory and period, and the
  ordinary job board and promotion roll would have to learn about elections and coups.
- **Keep the passive yearly roll for Offices.** Rejected by the user: 1in8b makes the player pay for every level,
  and the cost is the point.
- **Let a coup or an election change the Polity.** Deferred: it is World Line influence, out of scope here.

## Addendum (2026-11-30): an Office's standing grows with its rung

A browser check found a new American mayor at Power 1, and every Office fed Power and Renown by the same +1 a year,
a President no faster than a mayor. `rules.growth` is now applied times the rung (the first Office 1, the seventh 7),
and `rules.enter` (Power 4, Renown 2) once on taking a higher Office, times its rung. Keeping the Occupation beside the
Office stays as decided above (its pay is replaced). `make balance-gates` is due.

## Addendum (2026-11-30): age limits on bids, the Politburo, skipping rungs

A playtest of five ambitions found a 76-year-old buying a district chair that retires at 65 and a would-be General
Secretary stuck behind the presidency. An Office the Life is already too old to hold is never offered, and the
requirement rows go quiet past the age. A crossing may now join two Offices of the same track when it skips at least
one rung upward (the loader refuses a sideways or downward one): the Vietnamese and Chinese ladders gain
`politburo` ("Ủy viên Bộ Chính trị") between the ministers and the heads of government, reached from a province's
party secretary or the Defence Minister, and the Politburo (and a Prime Minister) may bid for the party head
directly, as Đỗ Mười, Lê Khả Phiêu and Nguyễn Phú Trọng did by different posts.
