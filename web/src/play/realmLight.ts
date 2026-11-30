import type { RealmView } from "../gen/cestlavie/v1/life_pb";

/** The light a Realm tints the Afterlife skin with (docs/ui-design.md §3); Realms of other families stay gold. */
export function realmLight(realm?: Pick<RealmView, "id" | "cosmology">): "underworld" | "hell" | "heaven" | undefined {
  if (!realm?.id) return undefined;
  if (/^(heaven|pure_land|paradise|jannah|valhalla|gan_eden|svarga|brahmaloka|tokoyo|ancestral_mountain)$|court/.test(realm.id)) return "heaven";
  if (/^(hell_\d+|circle_\d+|jahannam|hel|purgatory|toll_houses|gehinnom|naraka|yomi)$/.test(realm.id)) return "hell";
  return realm.cosmology === "underworld" || realm.cosmology === "hindu" ? "underworld" : undefined;
}
