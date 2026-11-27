import type { Identity } from "./gen/cestlavie/v1/life_pb";
import { label, vi } from "./i18n";

export function LifeIdentity({ identity }: { identity: Identity }) {
  return (
    <div className="space-y-1">
      <p className="font-semibold">{identity.name}</p>
      <dl className="flex flex-wrap gap-x-4 gap-y-1 text-xs">
        <div>
          <dt className="text-page-muted">{vi.identity.sex}</dt>
          <dd>{label(vi.identity.sexes, identity.sex)}</dd>
        </div>
        <div>
          <dt className="text-page-muted">{vi.identity.temperament}</dt>
          <dd>{label(vi.identity.temperaments, identity.temperament)}</dd>
        </div>
        <div>
          <dt className="text-page-muted">{vi.identity.gifts}</dt>
          <dd>{identity.gifts.map((gift) => label(vi.skills, gift)).join(", ") || vi.identity.noGifts}</dd>
        </div>
      </dl>
    </div>
  );
}
