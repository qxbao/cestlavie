# ADR 0028 — The Karma Ledger: debts and favours that come due in a later Life

## Context

A Soul crosses Lives, but what one Life did to people never reached the next, except through Imprints, which are
broad marks ("Vết hằn khổ đau") rather than a debt to someone. The roadmap review of 2026-11-29 ranked a "Karma
Ledger" first among the proposed features: a Soul makes a vow, takes a debt or earns a favour in one Life, and it
comes due in a later Life, tied to a person of that Life. On 2026-11-30 the user settled (grill round in the
session): debts and favours tied to a person; the player sees what is owed but never when it comes due; Meng Po's
soup makes the Soul forget the ledger, but the debts still come due.

## Decision

1. **Kinds in content.** `content/karma.yml` declares the kinds (betrayed_friend, abandoned_family, broken_vow,
   wronged_partner, owed_a_life, saved_a_life, took_a_life, unpaid_debt): the line the player reads, and how many
   later Lives an unsettled one waits before it lapses (`lives`).
2. **Written by outcomes.** A Life-card outcome takes `karma: {add: <kind>}` (one per kind and Life) and
   `karma: {settle: <kind>}` (clears the oldest open one of that kind, one from an earlier Life first). Afterlife
   cards cannot carry it.
3. **Comes due through `when`, not a timer.** Every card reads `karma.<kind>`: true while a debt of that kind made
   in an earlier Life is open. The card written for it is an ordinary drawn card (high weight, `once`) whose `when`
   also names the person it is tied to (a child in the home, a partner, a friend), so it comes when the new Life has
   that person and the debt is open, and never in the Life that made it. No draw of its own: nothing new enters the
   RNG, and replay rebuilds the ledger from the choice log.
4. **Carried by the Soul.** At rebirth the Soul hands the next Life the open debts that have not waited their
   kind's `lives` yet (`Mods.Karma`, with the Life's number `Mods.LifeNo`). A Kalpa crossing and a birth into the
   lineage carry it the same way.
5. **What the player sees.** `LifeView.karma` lists the open debts in the "Nợ ân oán" panel beside the Imprints,
   marking those from an earlier Life; it never says when one comes due. A Soul with no past-life memory (Meng Po's
   soup, `memory` 0) sees the debts of earlier Lives only as a count ("…món nợ từ kiếp trước mà bạn không còn
   nhớ"); they still come due.

## Consequences

- The debts that exist are only those content writes: a first wave tags existing outcomes (betrayals, abandonment,
  rescues, killings, defaults) and adds two or three due cards per kind (`content/events/karma_due.yml`), all draft.
- The tie to a person is content: the due card's `when` asks for the person and its text names them; the engine
  does not mark a Figure as "the reborn one". A future step could, if the cards ask for it.
- Known limit: the Afterlife cannot write or settle a debt (vows before Meng Po, debts to a Realm's beings); the
  first wave is Life to Life only.

## Considered options

- **Plan the due card at a drawn age in the next Life.** Rejected: a planned card is dropped when its `when` fails
  in its year, so a debt would often vanish unseen, and it would add a draw to every rebirth.
- **A Soul-scoped Life fact.** Rejected: facts are per Life and cleared at rebirth by design (ADR 0012); the ledger
  needs its own lifetime and a lapse rule.
- **Hide the ledger entirely.** Not chosen by the user: the cause and effect across Lives should be readable.
