# Children own no household money

Refines ADR 0005. A Life's Money is its own: before it has any, its net worth is zero, and the family's money is a separate household balance that only shows as the family situation (income fifth and "Gia cảnh"). The household's wealth starts from the birth income fifth, settles its own yearly budget while the Life is a child (`household.leave_age`, 18), and never enters the Life's net worth. The Life gets Money of its own only from its own work (child labour, part-time, an Occupation), a gift on leaving home sized by the income fifth (`household.leave_home_gift`, in years of the Territory–year's median income), a share of the household's wealth when a parent dies (`household.inherit_share`, split with the living siblings) and event cards that give money. While at home, Wealth is the percentile of the household's wealth plus the Life's own money, so Wealth, Legacy and `when` conditions keep following the family's standing; after leaving, it is the Life's own Money alone, as ADR 0005 says. A child cannot go into debt: a cost beyond its own cash falls on the household.

## Considered options

- **Keep household savings in the child's net worth.** Rejected: a 6-year-old showed millions, and the player could spend the family's money as their own.
- **Hide the net worth in the UI only.** Rejected: the engine would still treat the household's money as the child's for spending, debt and milestones.
- **Make Wealth of a child zero until it has money.** Rejected: dark and bright Lives would start from the same line and `when` conditions on Wealth in childhood would break.

## Consequences

- The leaving-home gift and the inheritance are tuned in `content/life.yml` (never in engine code) and checked by `tools/balancesim`.
- The Money snapshot carries `lives_with_parents` and `household_net_worth`; the client shows "—" for the net worth while `lives_with_parents`.
- Marriage before `leave_age` does not trigger the gift; the gift comes at `leave_age` only.
