# Money is the truth, Wealth is derived; real value inside, period currency outside

A Life's Money (net worth and debts) is the only source of truth for how rich it is. The engine counts it in constant international dollars, the unit of the GDP tables, so it stays deterministic and comparable across 1850–2075 and across Territories. Wealth (0–100) is never set directly. It is the percentile of that Money within its own Territory–year society, which is how all existing content already reads it. Players see Money in the currency that circulated in that Territory and year, at nominal prices with historical inflation. When a currency is redenominated or replaced (Vietnam 1978/1985, the Soviet reforms of 1947/1961, China 1948/1955…), the balance is converted and an event line shows the rate. A secondary line always shows the value in today's dollars. Content writes Money changes as `money: N`, in years of the Territory–year's median income, so a card is correct in every era. Money never crosses a death: mortal Money goes to heirs, and each Cosmology has its own Afterlife Money that does not convert.

## Considered options

- **Replace Wealth with Money everywhere.** Rejected: it means rewriting about 900 references in content, and authors would lose the simple "rich for this society" condition.
- **Keep Money and Wealth as two independent stats.** Rejected: there would be two sources of truth that drift apart, and balancing would have to tune both.
- **Show only a currency name, without inflation.** Rejected: real redenominations happened *because* of inflation, so a fixed-price world would make them meaningless.

## Consequences

- Every `wealth:` effect in content is migrated once to `money:`, and contentlint rejects new `wealth:` effects. `wealth` stays readable in `when` conditions.
- `tools/worlddata` must ship currency, redenomination and price-level tables per Territory–year, with sources and `estimated` flags.
- Spending, borrowing, job changes and opening a Business are player actions in the choice log (ADR 0001), so a Life still replays exactly.
- Judgment never reads Money (ADR 0002). Bribery is recorded as a Deed, and each Faith interprets it.
