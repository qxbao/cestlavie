# ADR 0023 — The people around a Life work, a marriage shares one purse, a suitor is seen before the choice

## Context

A playtest note from the user (2026-11-30): the Figures have no work of their own, a spouse's pay and a divorce leave
the Life's Money untouched, the dating, matchmaking and wedding cards ask the player to say yes to someone they cannot
see (the partner is drawn only by the outcome), the "Quan hệ" panel grows too long (348 cards add a friend, and the
roster holds 20 living Figures), and siblings are all called "Anh chị em" with no birth order.

The user settled four points the same day:

1. **Birth order, Northern style everywhere**: the children of the household are counted from the eldest, the Life
   included; an elder sibling is *anh cả / chị cả*, then *hai, ba, tư, năm…*; a younger one is *em trai / em gái*
   with the same ordinal, and the last-born of three or more children is *út*.
2. **A full shared purse, the shared part split**: a spouse's pay joins the Life's yearly income and the two live on
   one budget; at a divorce the ex takes half of what the net worth grew by since the wedding (nothing when it fell),
   paid from cash, the rest falling due as a debt; a spouse's death ends the pay.
3. **Fewer friends**: at most `figures.kin.friends.max` friends are kept; a new friend past the cap turns the faintest
   one into an old friend (*bạn cũ*), and a friend left at the floor of attachment without contact for
   `figures.kin.friends.fade_after` years becomes one too. Cards keep adding friends as before.
4. **Every adult Figure works, and work changes**: parents, siblings, friends, partners, spouses, grown children and
   the other roles carry an Occupation (or stay at home, study, look for work, retire) drawn by Territory, year and
   sector shares; it changes over the years (a new job, a lost job, a step up the ladder, retirement). Only a spouse's
   pay counts in the Life's Money.

## Decision

- **Figure work** (engine `kinwork.go`, content `life.yml figures.work`). A Figure of working age holds a work state:
  an Occupation id and rank, or `homemaker`, `unemployed`, `student`, `retired`; a child holds `student` from
  `school_age` and nothing before. The draw picks a sector by the Territory–year employment shares, then one of the
  bright Occupations of that sector whose `when` holds for the Figure (its age, sex, the year and the Territory; a
  credentialed Occupation weighs `credential_weight`); a share of adults stay at home by sex and era
  (`homemaker`). The rank follows years worked (`rank_years`). Every year a working Figure may change job
  (`change_chance`), lose it (`lose_chance`, then `find_chance` a year to find another) and retires at the Polity's
  retirement age (`retire_age` where no rule applies). All draws come from the Figure's own stream
  (`mix(seed, figure ID, kinWorkStream)` per year), never the Life's main RNG.
- **Shared purse.** While the Life lives away from the parents' household, a living spouse's pay (median income ×
  the rank's `income` × the spouse's own pay factor, or the Polity's pension once retired) is added to the Life's
  yearly income and settled with it; `Money.partner_income` shows it apart, and the income rank stays the Life's own.
  The net worth at the wedding is recorded; `partner: {end: true}` on a spouse pays the ex `divorce_share` of the
  growth since then.
- **Old friends.** A friend who drops out takes the role `old_friend`: kept on the roster (IDs are indexes, a death
  can still be told), out of the living count of `rosterFull`, `alive.friend`, the closest-friend lookups and the
  panel (which shows one line, "và n người bạn cũ").
- **Prospects.** A choice whose outcomes add a partner or spouse shows the person it would bring before it is taken:
  the engine draws the prospect from a stream keyed by (seed, year, card, choice), so the shown person and the one
  the outcome adds are the same, and a replay sees the same. A wedding choice (`promote`) shows the current partner,
  and a `friend: true` choice the friend who would become the partner. `ChoiceOption.prospect` carries the name, age,
  sex and work.
- **Birth order** is a view: `Figure.kin_label` ("Anh cả", "Em gái út") from the birth years of the Life and its
  siblings; the twin of the Life is an elder or younger sibling by roster order.

## Consequences

- A married Life saves more, so the Legacy wealth axis of married Lives rises; `make balance-gates` is due.
- The golden replay moves: partner and friend names now come from their own streams.
- Known limits: a Figure's pay is not a Money of its own (`Figure.money` is still the inheritance); a remarriage
  starts a new wedding worth.
- Kept on purpose (user decision, 2026-11-30): a cohabiting partner does not share the purse; only a marriage does.
- Addendum (2026-11-30, user decision): a job drawn for a Figure is, with `figures.work.dark_share` (0.03), one of
  the dark or grey Occupations open to it (a smuggler, a bookmaker), drawn among them alone; the draw takes three
  numbers whatever is open. The golden replay moved (pay factors and works).

## Considered options

- Northern or Southern birth order by Territory (the Southern eldest is *anh hai*): the user chose Northern everywhere.
- Halving the whole net worth at a divorce, or sharing only the pay: the user chose the shared growth.
- Lowering how often cards add friends: the user chose the cap with old friends.
- Fixed Occupations for life, or work only for partners and spouses: the user chose every adult with changing work.
