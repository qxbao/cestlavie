import { useLayoutEffect, useMemo, useRef } from "react";
import type { Identity, RealmView, RoleView } from "./gen/cestlavie/v1/life_pb";
import { label, vi } from "./i18n";
import { blit } from "./scene/blit";
import { composePortrait, type LifePortraitAppearance } from "./scene/composePortrait";
import type { ScenePicture } from "./scene/picture";
import type { IndexedFrame } from "./scene/raster";
import { canChi } from "./play/canChi";
import { play } from "./play/strings";

function Portrait({ frame, alt }: { frame: IndexedFrame; alt: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, frame);
  }, [frame]);
  return (
    <div className="pixel-frame shrink-0 p-0">
      <canvas ref={canvas} width={48} height={48} className="pixel-image w-24" role="img" aria-label={alt} />
    </div>
  );
}

export function LifeIdentity({ identity, portrait, birth }: {
  identity: Identity; portrait?: LifePortraitAppearance; birth?: { year: number; place: string };
}) {
  const { age, costume, era, work } = portrait ?? {};
  const { occupation, outfit, retired } = work ?? {};
  const image = useMemo(() => age === undefined ? undefined : composePortrait({
    kind: "life", sex: identity.sex, age, costume, era,
    work: occupation && outfit ? { occupation, outfit, retired: !!retired } : undefined,
  }), [age, identity.sex, costume, era, occupation, outfit, retired]);
  const seal = birth ? canChi(birth.year) : "";
  return (
    <section aria-label={play.identity.page} className="play-panel flex items-start gap-3">
      {image && age !== undefined && <Portrait frame={image} alt={vi.identity.lifePortrait(age)} />}
      <div className="min-w-0 flex-1 space-y-1">
        <p className="font-display text-2xl font-bold leading-tight">{identity.name}</p>
        {birth && <p className="text-xs text-fg-2">{play.identity.born(birth.year, birth.place)}</p>}
        <dl className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
          <div>
            <dt className="text-xs text-fg-2">{vi.identity.sex}</dt>
            <dd>{label(vi.identity.sexes, identity.sex)}</dd>
          </div>
          <div>
            <dt className="text-xs text-fg-2">{vi.identity.temperament}</dt>
            <dd>{label(vi.identity.temperaments, identity.temperament)}</dd>
          </div>
          <div>
            <dt className="text-xs text-fg-2">{vi.identity.gifts}</dt>
            <dd>{identity.gifts.map((gift) => label(vi.skills, gift)).join(", ") || vi.identity.noGifts}</dd>
          </div>
        </dl>
      </div>
      {seal && <span className="seal" role="img" aria-label={play.identity.seal(seal)}>{seal}</span>}
    </section>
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
  return (
    <section aria-label={play.identity.soulPage} className="play-panel flex items-center gap-3">
      <Portrait frame={image} alt={alt} />
      <div className="min-w-0 space-y-1">
        <p className="font-display text-2xl font-bold leading-tight">{name}</p>
        {realm?.name && <p className="text-xs text-fg-2">{[cosmology, realm.name].filter(Boolean).join(" · ")}</p>}
      </div>
    </section>
  );
}
