# ADR 0007 — History follows Residence

## Context

History cards carry a brief scoped to a Territory and an inclusive year range. Using the birth Territory made sense while a Life stayed there. Migration lets a Life experience history in a different Territory.

## Decision

Check the brief against the Territory of Residence and the year when the engine draws the card. Apply this gate to queued follow-ups as well as random draws, before evaluating `when` on random candidates. A card already drawn belongs to the Residence at its draw, even if its outcome moves the Life. Subsequent draws use the new Residence as soon as a move succeeds.

## Consequences

Origin continues to record the birth Territory. The seed and choice log reconstruct Residence, so replay applies the same brief gate. Variety still compares birth cohorts, and its eligibility audit uses each card's draw-time Residence. History cards without a brief keep their other eligibility rules.

## Addendum (2026-11-30): briefs written for natives

A brief may list `natives`, the Territories of birth its cards are written for. A Life living in the brief's Territory but born outside that list draws only the brief's defining (`salience: major`) cards; its ordinary cards and Moments are left out, checked with the bucket before `when` (`Event.ForOrigin`, `Moment.ForOrigin`), for random draws, planned follow-ups and Moments alike. The India briefs list `india`, the Vietnamese briefs the four Vietnamese Territories, so a Northerner in the South after 1954 still lives Southern history while a Chinese trader in Cochinchina or an English teacher in Hanoi meets the wars and collapses but not the village and family cards written for the people born there. The other Territories keep the earlier rule (user decision, 2026-11-30, from the roadmap tech-debt list); a foreigner's own life there comes from the emigration route's first-year and arrival cards (ADR 0016).

## Addendum (2026-11-30): a move leaves the job behind

A Life that moves to another Territory loses the Occupation it held there and looks for work where it lands (a route
or card that gives a job does so after the move). Before, only an Occupation the new Territory did not have ended, so
an English miller kept his mill and was promoted the year he landed in India. A retired Life keeps its pension.
