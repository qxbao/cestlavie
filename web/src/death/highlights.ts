import type { Entry, KeptMoment, Year } from "../gen/cestlavie/v1/life_pb";
import type { ScenePicture } from "../scene/SceneView";
import type { FeedItem } from "../useLifeRun";
import { strings } from "./strings";

export type MomentKind = "birth" | "milestone" | "hardship" | "choice" | "death" | "kept";

/** One highlight of the Life: a diorama, the age and one line. */
export interface Moment {
  id: string;
  year: number;
  age: number;
  picture: ScenePicture;
  kicker: string;
  line: string;
  kind: MomentKind;
}

/** At most this many moments are shown, the birth and the death included. */
export const MAX_MOMENTS = 8;
const MAX_PICKS = MAX_MOMENTS - 2;

const magnitude = (entry: Entry) => entry.effects.reduce((sum, effect) => sum + Math.abs(effect.delta), 0);
const loss = (entry: Entry) => entry.effects.reduce((sum, effect) => sum + Math.min(effect.delta, 0), 0);

/** The entry of a year that matters most: the one that moved the stats furthest. */
function strongest(year: Year, shareable: (entry: Entry) => boolean): Entry | undefined {
  let best: Entry | undefined;
  for (const entry of year.entries) {
    if (!entry.text.trim() || !shareable(entry)) continue;
    if (!best || magnitude(entry) > magnitude(best)) best = entry;
  }
  return best;
}

interface Candidate {
  year: Year;
  entry: Entry;
  score: number;
  line: string;
  kicker: string;
  kind: MomentKind;
}

/** Turning points of a Life outweigh a big swing of the stats: a wedding, a child, a business opened or lost, a
 *  degree, an Office, a move abroad, the death of someone close. Matched on the card or ledger line's event id. */
const TURNING = /^(love_(propose|wedding|child)|figure_child|business_(closed|trouble)|biz:|invest:\d+:business|school_.*graduation|school_college|milestone_(18|retired|job_lost)|office|major_|hist_.*major|abroad_|emigr|migration|job_promotion|arrest|prison)/;
const turning = (year: Year, decision?: string) =>
  (decision && TURNING.test(decision)) || year.entries.some((e) => TURNING.test(e.eventId) || CLOSE_DEATH.test(e.text)) ? 25 : 0;
/** The death of a parent, a child or the partner (the ledger lines of content/life.yml figures.texts.death_as). */
const CLOSE_DEATH = /^(Mẹ bạn|Cha bạn|Con bạn), .* qua đời|người đồng hành với bạn, qua đời/;

function candidateOf(item: FeedItem & { kind: "year" }, shareable: (entry: Entry) => boolean, outcome?: Entry[]): Candidate | undefined {
  const { year } = item;
  const entry = strongest(year, shareable);
  if (!entry) return undefined;
  const decision = year.decision;
  // A decision card is followed by the outcome of the choice; that is the line worth remembering.
  const taken = decision ? outcome?.find((e) => e.text.trim() && shareable(e)) : undefined;
  const shown = taken ?? entry;
  const hardship = year.entries.reduce((sum, e) => sum + loss(e), 0);
  const score = year.entries.reduce((sum, e) => sum + magnitude(e), 0) + (decision ? 8 : 0) + (taken ? magnitude(taken) : 0) +
    turning(year, decision?.eventId);
  const kind: MomentKind = decision ? "choice" : hardship <= -12 ? "hardship" : "milestone";
  return { year, entry, score, line: shown.text.trim(), kicker: decision?.title || shown.title || strings.kinds[kind], kind };
}

/**
 * Picks the moments to look back on from the feed of the Life that has just ended. The lines the player starred
 * (Kỷ niệm) lead; then its birth and highlights spread over its years (the biggest swings, hardships and decisions
 * taken) fill what is left of MAX_MOMENTS; the death closes the list.
 */
export function pickMoments(feed: FeedItem[], lifeNo: number, death: {
  year: number; age: number; line: string; picture: ScenePicture;
}, kept: readonly KeptMoment[] = [], hidden: readonly string[] = []): Moment[] {
  // A line with a heavy tag that content/safety.yml keeps out of shares is never a highlight (ADR 0013 decision 10).
  const shareable = (entry: Entry) => !entry.heavy?.some((tag) => hidden.includes(tag));
  const starred: Moment[] = kept.filter((k) => k.lifeNo === lifeNo && !k.afterlife).map((k, i) => ({
    id: `kept:${i}`, year: k.year, age: k.age, kind: "kept", kicker: strings.kinds.kept, line: k.text,
    picture: feed.find((item): item is FeedItem & { kind: "year" } =>
      item.kind === "year" && item.lifeNo === lifeNo && item.year.year === k.year)?.year.picture ?? { kind: "life" },
  }));
  const room = Math.max(0, MAX_MOMENTS - 1 - starred.length);
  const candidates: Candidate[] = [];
  let birth: Candidate | undefined;
  feed.forEach((item, index) => {
    if (item.kind !== "year" || item.lifeNo !== lifeNo || item.year.realmId || item.year.died) return;
    const next = feed[index + 1];
    const found = candidateOf(item, shareable, next?.kind === "outcome" ? next.entries : undefined);
    if (!found) return;
    if (!birth && found.year.age === 0) birth = found;
    else if (found.year.age > 0) candidates.push(found);
  });

  const picks: Candidate[] = [];
  const count = Math.max(0, Math.min(Math.min(MAX_PICKS, room) - (birth && room > 0 ? 1 : 0), candidates.length));
  for (let slice = 0; slice < count; slice++) {
    const from = Math.floor((slice * candidates.length) / count);
    const to = Math.floor(((slice + 1) * candidates.length) / count);
    let best: Candidate | undefined;
    for (const c of candidates.slice(from, to)) if (!best || c.score > best.score) best = c;
    if (best) picks.push(best);
  }

  const moments: Moment[] = [...(birth && room > 0 ? [birth] : []), ...picks].map((c) => ({
    id: `${c.year.year}`,
    year: c.year.year,
    age: c.year.age,
    picture: c.year.picture ?? { kind: "life" },
    kicker: c === birth ? strings.kinds.birth : c.kicker,
    line: c.line,
    kind: c === birth ? "birth" : c.kind,
  }));
  moments.unshift(...starred);
  moments.push({
    id: "death", year: death.year, age: death.age, picture: death.picture,
    kicker: strings.kinds.death, line: death.line, kind: "death",
  });
  return moments;
}
