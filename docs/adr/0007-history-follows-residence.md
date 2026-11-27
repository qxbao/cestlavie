# ADR 0007 — History follows Residence

## Context

History cards carry a brief scoped to a Territory and an inclusive year range. Using the birth Territory made sense while a Life stayed there. Migration lets a Life experience history in a different Territory.

## Decision

Check the brief against the Territory of Residence and the year when the engine draws the card. Apply this gate to queued follow-ups as well as random draws, before evaluating `when` on random candidates. A card already drawn belongs to the Residence at its draw, even if its outcome moves the Life. Subsequent draws use the new Residence as soon as a move succeeds.

## Consequences

Origin continues to record the birth Territory. The seed and choice log reconstruct Residence, so replay applies the same brief gate. Variety still compares birth cohorts, and its eligibility audit uses each card's draw-time Residence. History cards without a brief keep their other eligibility rules.
