# ADR 0034 — Social insurance: the pension follows insured pay and years

## Context

Until now a retired Life drew `pension` × the Territory–year median income, the same for everyone in a Polity and
year: a minister and a day labourer, a rice farmer and a crime boss, even a Life that never worked. Nothing said
which work paid social insurance, and whole periods had no pension at all (Vietnam's state workers had one from
1961, the table began in 1995). On 2026-12-01 the user asked to check the mechanism and settled, in the session:

- **The pension follows the pay and the years of contribution** (Vietnamese law: a share of the average insured pay,
  growing with the years paid in, nothing below a minimum of years).
- **Occupations are formal (insured) or informal.** Informal workers (farmers, small traders, day labourers) get
  **only the social pension** where one exists; no voluntary scheme.

## Decision

1. **Who pays in.** An Occupation is insured unless it is `informal: true` (a bright Occupation usually worked off
   the books) or grey or dark (`Occupation.Insured`). An Office always pays in. A retirement rule says whether only
   insured work pays in (`covers: formal`, the default) or all work does (`covers: all`: Japan's National Pension,
   the UK's National Insurance, the USSR after 1964, the USA after 1954, France after 1952, South Korea after 1994).
2. **What is recorded.** Each year with work in a Polity–year that has a retirement rule covering it adds one insured
   year and the year's pay in median incomes (the rank's pay multiplier and Skill factor, part-time share, or the
   Office's pay), once a year (`pension.go`). The Life carries `insured_years` and their pay sum; replay rebuilds
   them. Years insured abroad count wherever the Life retires.
3. **The pension.** `pension` is now the share of the average insured pay a full career of `full_years` earns
   (default 35); fewer years earn their share; below `min_years` (default 10) there is no pension. `flat: true` pays
   `pension` of the median whatever the pay (the UK's state pension). A retired Life without a larger pension draws
   the `social` pension from `social_age`. The early-retirement cut applies to the contributory part only.
4. **Data.** The table in `occupations.yml` was rewritten per Polity with the laws it follows (Vietnam's Decree
   218/CP of 1961, 20 years, 15 from 2025, the social allowance at 80 then 75; the Republic of Vietnam's civil
   servants; the USSR 1956 and 1964 laws; the UK 1908, 1925 and 1948 Acts; US Social Security and SSI; China's 1951
   regulations and the 2009 rural pension; India's EPS 1995; Russia; France; Japan; South Korea; Indonesia's BPJS).
   Rates are rough replacement rates of a full career.
5. **What the player sees.** The work panel shows "Bảo hiểm xã hội: đã đóng N năm" and "nghề này không được đóng" for
   an uninsured Occupation; a retirement without enough years says so and how many years were paid in. The `when`
   environment reads `insured_years`.

## Consequences

- A formal career now retires on more than before (Vietnam: 75% of the average insured pay after 30–35 years, against
  42% of the median for everyone), an informal one on nothing until the social age. Balance paths that farm or trade
  lose their old-age income; the balance gates measure it.
- Figures keep no insured record: a retired spouse draws a typical career (25 years at the median pay, 60% of it
  where only formal work pays in), with the social floor (`figurePension`).
- A business owner pays nothing in where only formal work is covered; their old age rests on their savings and
  businesses, as in life.
- Saved Souls replay on the new rules (ADR 0018): their pensions change from their next opening.

## Considered options

- Only removing the pension from informal and never-worked Lives, keeping the flat rate: simpler, but a minister and
  a clerk would still retire alike; the user chose pay and years.
- A voluntary scheme (Vietnam's BHXH tự nguyện from 2008, China's rural scheme) as a spend row for informal
  workers: declined by the user; only the social pension.
- Per-Territory informal shares instead of a per-Occupation flag: the cards already know the Occupation, and the
  coverage rule per Polity carries the differences between countries.

## Addendum (2026-12-03): a pension follows the system that earned it

The contributory pension is paid by the Polity of the Territory the Life retired in (`Life.pensionTerr`, set at retirement; the state still derives from replay). When the Life later lives in another Territory, the pension is computed with the retirement Territory's rule and converted by the ratio of the two Territory-years' median incomes, so a Norwegian pension stays a Norwegian pension in Vietnam (playtest 2026-12-03: 41 insured years lost about 79% on the move). The social pension is always the current Territory's.
