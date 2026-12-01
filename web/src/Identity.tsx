import { Fragment, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from "react";
import type { Identity, LifeFact, RealmView, Residence, RoleView, WorkView } from "./gen/cestlavie/v1/life_pb";
import { label, vi } from "./i18n";
import { blit } from "./scene/blit";
import { composePortrait, type LifePortraitAppearance } from "./scene/composePortrait";
import type { ScenePicture } from "./scene/picture";
import type { IndexedFrame } from "./scene/raster";
import { canChi } from "./play/canChi";
import { CanChiSeal } from "./ui/CanChiSeal";
import { play } from "./play/strings";

function Portrait({ frame, alt, stamp }: { frame: IndexedFrame; alt: string; stamp?: ReactNode }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, frame);
  }, [frame]);
  return (
    <div className="relative shrink-0">
      <div className="overflow-hidden rounded-xl bg-surface ring-1 ring-line">
        {/* 48 px frame at a whole 2x, so the pixels stay square. */}
        <canvas ref={canvas} width={96} height={96} className="pixel-image w-24" role="img" aria-label={alt} />
      </div>
      {stamp}
    </div>
  );
}

const ROLLED_KEY = "clv.identityRolled";

/** Whether the player rolled the page up last time (a per-device convenience; storage may be unavailable). */
function readRolled(): boolean {
  try { return window.localStorage.getItem(ROLLED_KEY) === "1"; } catch { return false; }
}

/** The page as a hanging scroll between two wooden rods, like Nam Tào's page at birth (paper for a Life, lacquer for a
 *  Soul). Its head rolls it up to one line (the name and the strip) and down again; the choice is remembered. The
 *  seal, when there is one, is stamped beside the name, never under the words. */
function BookPage({ label: pageLabel, title, strip, portrait, name, sub, rows, seal, kind = "life" }: {
  label: string; title: string; strip?: string; portrait: ReactNode; name: string; sub?: string; rows: [string, ReactNode][];
  seal?: ReactNode; kind?: "life" | "soul";
}) {
  const [rolled, setRolled] = useState(readRolled);
  const toggle = () => {
    setRolled((was) => {
      try { window.localStorage.setItem(ROLLED_KEY, was ? "0" : "1"); } catch { /* the page still rolls */ }
      return !was;
    });
  };
  return (
    <section aria-label={pageLabel} className="id-scroll" data-kind={kind} data-rolled={rolled || undefined}>
      <div className="id-rod" aria-hidden="true" />
      <button type="button" className="id-scroll-head" aria-expanded={!rolled} onClick={toggle}
        title={rolled ? play.identity.unroll : play.identity.rollUp}>
        <span className="id-scroll-title">{rolled ? name : title}</span>
        {strip && <span className="id-scroll-strip">{strip}</span>}
        <span className="id-scroll-chevron" aria-hidden="true" />
        <span className="sr-only">{rolled ? play.identity.unroll : play.identity.rollUp}</span>
      </button>
      <div className="id-unroll">
      <div className="id-paper">
        <div className="flex items-start gap-3">
          {portrait}
          <div className="min-w-0 flex-1 pt-1">
            <p className="font-display text-xl font-bold leading-tight [text-wrap:balance] line-clamp-2 break-words">{name}</p>
            {sub && <p className="mt-1 text-xs text-fg-2">{sub}</p>}
          </div>
        </div>
        <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1">
          {rows.map(([name, value]) => (
            <Fragment key={name}>
              <dt className="pt-0.5 text-xs text-fg-2">{name}</dt>
              <dd className="min-w-0 text-sm font-semibold leading-snug">{value}</dd>
            </Fragment>
          ))}
        </dl>
        {seal}
      </div>
      </div>
      <div className="id-rod" aria-hidden="true" />
    </section>
  );
}

/** Income fifth as five dots, 1 = poorest. */
function IncomeDots({ fifth }: { fifth: number }) {
  return (
    <span role="img" aria-label={play.identity.income(fifth)} className="tracking-[0.2em] text-accent">
      {"●".repeat(fifth)}<span className="text-fg-2/50">{"●".repeat(5 - fifth)}</span>
    </span>
  );
}

export function LifeIdentity({ identity, portrait, birth, residence, work, faith, incomeFifth, facts }: {
  identity: Identity; portrait?: LifePortraitAppearance; birth?: { year: number; place: string };
  residence?: Residence; work?: WorkView; faith?: string; incomeFifth?: number; facts?: LifeFact[];
}) {
  const { age, costume, era, work: look } = portrait ?? {};
  const { occupation, outfit, retired } = look ?? {};
  const image = useMemo(() => age === undefined ? undefined : composePortrait({
    kind: "life", sex: identity.sex, age, costume, era,
    work: occupation && outfit ? { occupation, outfit, retired: !!retired } : undefined,
  }), [age, identity.sex, costume, era, occupation, outfit, retired]);
  const seal = birth ? canChi(birth.year) : "";
  const f = play.identity.fields;
  // The passport shows the highest stage reached (the server lists only the top rung of the schooling ladder) and its
  // field of study; the `edu` and `field` facts are folded into this row instead of the facts line.
  const fieldLabel = facts?.find((fact) => fact.id === "field")?.label;
  const degrees = (work?.credentials ?? []).filter((c) => c.recognised).map((c) => c.name).join(", ");
  const stage = degrees || facts?.find((fact) => fact.id === "edu")?.label || "";
  const education = stage && fieldLabel ? `${stage} · ${fieldLabel}` : stage;
  const shownFacts = (facts ?? []).filter((fact) => fact.id !== "edu" && fact.id !== "field");
  const job = work?.occupationName
    ? (work.retired ? vi.work.retiredFrom(work.occupationName) : work.occupationName)
    : work?.retired ? vi.work.retired : "";
  const rows: [string, ReactNode][] = ([
    [f.sex, label(vi.identity.sexes, identity.sex)],
    birth ? [f.born, play.identity.bornAt(birth.place, birth.year)] : undefined,
    residence ? [f.residence, `${residence.territoryName} · ${residence.kind === "urban" ? vi.residence.urban : vi.residence.rural}`] : undefined,
    faith ? [f.faith, label(vi.faiths, faith)] : undefined,
    incomeFifth && incomeFifth >= 1 && incomeFifth <= 5 ? [f.income, <IncomeDots fifth={incomeFifth} />] : undefined,
    education ? [f.education, education] : undefined,
    job ? [f.occupation, job] : undefined,
    work?.office ? [f.office, work.office.title] : undefined,
    [f.temperament, label(vi.identity.temperaments, identity.temperament)],
    [f.gifts, identity.gifts.map((gift) => label(vi.skills, gift)).join(", ") || vi.identity.noGifts],
    // One fact a line: a list read down, never a ragged mix of lines and runs.
    shownFacts.length ? [f.facts, <span className="id-facts">{shownFacts.map((fact) => <span key={fact.label}>{fact.label}</span>)}</span>] : undefined,
  ] as ([string, ReactNode] | undefined)[]).filter((row): row is [string, ReactNode] => !!row);
  // The Can Chi seal is stamped like a real one: large, in the page's lower right corner, under the words and a
  // little faded so they stay readable (the birth page's seal, the same drawing).
  const [stem = "", branch = ""] = seal.split(" ");
  const stamp = seal && (
    <span className="id-stamp" role="img" aria-label={play.identity.seal(seal)}><CanChiSeal stem={stem} branch={branch} /></span>
  );
  return (
    <BookPage label={play.identity.page} title={play.identity.book} name={identity.name} rows={rows}
      strip={birth ? `${play.identity.bornYear(birth.year)} · ${seal}` : undefined}
      seal={stamp}
      portrait={image && age !== undefined ? <Portrait frame={image} alt={vi.identity.lifePortrait(age)} /> : null} />
  );
}

export function SoulIdentity({ name, soul, fallbackRole, realm, ghostly }: {
  name: string; soul?: ScenePicture["soul"]; fallbackRole?: RoleView; realm?: RealmView; ghostly: boolean;
}) {
  const realmId = realm?.id;
  const roleId = soul ? soul.role : fallbackRole?.id;
  const rankNo = soul ? soul.rankNo : fallbackRole?.rankNo;
  const ranks = soul ? soul.ranks : fallbackRole?.ranks;
  const reigning = soul ? undefined : fallbackRole?.reigning;
  const image = useMemo(() => composePortrait({
    kind: "soul", role: roleId, rankNo, ranks, reigning,
    realm: realmId, translucent: ghostly,
  }), [roleId, rankNo, ranks, reigning, realmId, ghostly]);
  const matchingRole = !soul || (fallbackRole?.id === soul.role && fallbackRole?.rank === soul.rank) ? fallbackRole : undefined;
  const roleName = soul?.roleName || matchingRole?.name;
  const rankName = soul?.rankName || matchingRole?.rankName;
  const alt = roleName && rankName ? vi.identity.rolePortrait(roleName, rankName)
    : roleId ? vi.identity.soulPortrait : vi.identity.wanderingPortrait;
  const cosmologies: Readonly<Record<string, string>> = vi.identity.cosmologies;
  const cosmology = realm?.cosmology && Object.hasOwn(cosmologies, realm.cosmology) ? cosmologies[realm.cosmology] : "";
  const f = play.identity.fields;
  const rows: [string, ReactNode][] = ([
    realm?.name ? [f.realm, realm.name] : undefined,
    [f.role, roleName || play.identity.wandering],
    rankName ? [f.rank, rankName] : undefined,
  ] as ([string, ReactNode] | undefined)[]).filter((row): row is [string, ReactNode] => !!row);
  return (
    <BookPage kind="soul" label={play.identity.soulPage} title={play.identity.soulBook} sub={[cosmology, realm?.name].filter(Boolean).join(" · ")} name={name} rows={rows}
      portrait={<Portrait frame={image} alt={alt} />} />
  );
}
