# ADR 0021 — Business scale, valuation and Ventures

## Context

A Business has five fixed sizes (`leading_size: 5`). Each expansion costs the opening stake again, and the Business is
worth the sum of the stakes put into it. Profit does not grow with size, only with staff (two per size), so the
best-case software firm at the top size earns about 12 years of median income a year and sells for about 1.5. Nothing
makes a Business shrink: it warns once, then closes. `docs/game-design.md` promised "a size that grows or shrinks",
and the user wants Lives that build a firm worth a billion dollars. Settled with the user in the grill session of
2026-11-30.

## Decision

**Scale is continuous.** The integer size becomes a Scale, a positive number that grows and shrinks by factors. Profit
and headcount follow Scale; the stage names (Cửa tiệm nhỏ … Hãng dẫn đầu, then Tập đoàn, Tập đoàn đa quốc gia) are
display bands over it. Staff are derived from Scale, so the separate "Thuê thêm người" action goes; the hire question
at opening stays and sets the starting Scale.

**Expanding costs by the Scale it adds.** "Mở rộng" multiplies Scale by a content factor, may fall short, can be done
at most once a year, and costs `expand_cost` × the Scale it adds × the type's opening price. It closes at `expand_max`
(a leading firm): past it only a Venture's leaps and Funding rounds make a business grow. Savings alone cannot carry a
shop to a group. *(Amended after the playtest of 2026-11-30: a cost as a share of the valuation, about six years of
profit, locked Mở rộng for every Venture; a cost by Scale with no ceiling compounded savings without end.)*

**Shrinking.** The player can "Thu hẹp" (lower Scale, recover part of the value, lower the closure risk of a hard
year), and a bad year now shrinks Scale on its own before it closes the Business. A Venture can shrink sharply.

**Valuation is the highest of three marks:** the liquidation floor (the money put in, and at least Scale × the type's
opening price × `scale_value`), the smoothed profit (each year moves the average by `profit_smoothing`) times a
multiple by Business type, and the post-money value of the last Funding round, decaying each year without a new round.
*(Amended after the playtest: a two-year average let one bad year sink a 58-person firm from 21.9 million to its book.)* Every Business is
valued this way; a small shop has a low multiple, a Venture a high one. A sale brings the owner's share of the
valuation at the sale rate.

**Ventures.** A Business type declares `growth: steady | venture`. Only a Venture rolls each year for a heavy-tailed
Scale multiplication (not in a year it shrank or did badly, and less in a recession) and can raise Funding rounds. Dark Businesses may grow in Scale (with Heat and raid risk rising
with it) but are never Ventures: no Funding, no listing.

**Companies pay their own losses.** From `limited_from` (the Công ty band) a business's losses come out of its fund,
then its book, never the owner's pocket; a smaller shop's losses are the owner's. *(Amended after the playtest: an
owner paid half a million a year out of pocket for a firm investors co-owned.)*

**Owner share and Funding rounds.** Every Business carries the Life's Owner share (100% at opening). When a Venture has
a good year or has just multiplied, the engine may offer a Funding round at a set price; the card waits for the first
year without another card, for at most two years: accepting puts the money
into the Business (Scale, survival) and cuts the Owner share by about 15–25%; declining keeps it. The money never goes
to the Life; it is realised only by a sale, a listing, or a loan pledged against the new value. Mở rộng spends the fund
first; savings the owner adds go in at the valuation and raise the Owner share by that much. The Life's net worth
counts valuation × Owner share. Transfers (heir, inheritance) carry Scale, Owner share and valuation; investors keep
their part.

**Capital markets are content.** A `capital_markets` table gives, per Territory, the years a capital market exists and
its depth. Without one there are no Funding rounds and Venture multiples stay low; private-trade bans stop everything.
In a recession Venture multiples fall hard and Funding rounds thin out.

**Rarity target.** About 1 in 200 Lives that open a Venture-type Business reaches a valuation above one billion
constant dollars; `balancesim` reports the rate and a balance gate holds it between 1/400 and 1/100. The Legacy wealth
axis stays Wealth at death (ADR 0005) and is already capped by the percentile; a founder whose Business reaches the
Tập đoàn band gains a small historical-mark credit, set in content.

**Closures and actions say why.** A Business that closes in the year it expanded recovers part of that expansion
(a content share, about half) instead of losing it, and the closing line names the cause, even after a good year.
Mở rộng, Thu hẹp and "Tìm hiểu việc khởi nghiệp" never vanish: when they cannot be used they stay, locked, with a
one-line reason (the two-Business cap, not enough savings, already expanded this year).

**A hired manager.** Besides an adult child, an owner can hand a Business to a hired manager: the Life keeps its Owner
share and a part of the profit, and the Business runs at a lower quality, so an old founder still has an income.
Philanthropy is out of scope.

**Listing (IPO)** is the intended last step: an engine card for a Venture above a threshold where a capital market
exists, turning the Owner share into listed shares sold over time. It is optional and comes last.

**Delivery** in three commits, done directly (not through Bint): (1) Scale, valuation, shrinking, the closure and locked-action reasons,
with proto and web; (2) Ventures, Funding rounds, Owner share, the hired manager, `capital_markets`; (3) the Legacy credit, the balance gate and, if kept,
listing.

**Amendment of 2026-11-30 (owner time, failure and bankruptcy).** A simulation of 1 500 founders who opened the most
profitable types up to the four-business cap and expanded every year found 88% reaching Wealth 90 within about 16
years. Three causes and their changes: an owner gave each business its full share of time, so four shops beside a job
counted as 2.4 people working; the owner's time (`part_time` beside a job, now 0.5) is now shared out among the
businesses it runs itself (a hired manager's do not count). A worker's net profit and the cost of Mở rộng paid back
within a year; `staff_wage` rises to 0.4 and `expand_cost` to 5. Failure cost the owner nothing beyond the stake; now
a shop below `limited_from` that closes on a failed roll leaves debts (`failure.debt` × Scale × the type's opening
price: suppliers, rent, wages), a large business shrinks on a first failed roll and is in trouble, and a second failed
roll in a row is a bankruptcy (a company goes to its creditors with nothing back; a smaller one closes with its shop
debts), and a recession lays off staff of a business that is not a leading firm (`layoff.odds`). The same simulation
now finds 47% reaching Wealth 90, after about 28 years, and a median Wealth of 16 at 60 for these reckless founders.
The player sees the chance of a failed roll in the year to come (`BusinessHolding.closure_risk`) and the last ten
years of profit (`profits`) in the "Quản lý cơ nghiệp" manager.

## Considered options

- **Keep five sizes and add tiers above them.** Rejected: a jump from "Hãng dẫn đầu" to a billion has no in-between,
  and profit would still not follow size.
- **Funding money paid to the player.** Rejected: rounds would become a money press and bypass saving.
- **A "Gọi vốn" button usable any year.** Rejected: investors come to a Business that is rising; a card offered on a
  good year makes a real trade-off.
- **Valuation from profit only.** Rejected: a Venture that loses money while it grows would look worthless right
  after a large round.

## Consequences

- Saved Souls replay on the new rules through ADR 0018; most running Souls with a Business will report a changed world.
- The golden replay changes once per phase.
- Tests (ADR 0004): a Venture type in the fixture catalogue with the growth and round odds set to 1, checked through
  `Start`/`Advance`/`Choose` (Scale grows; an accepted round cuts the Owner share and sets the value to the post-money;
  Thu hẹp lowers Scale and pays out), plus the balance gate.
- `BusinessHolding` gains Scale, Owner share and valuation fields in the proto; the web Cơ nghiệp card shows them.
