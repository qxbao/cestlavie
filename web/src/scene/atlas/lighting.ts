import { ink, palette, rgba, type Rgba } from "./pixels";
import { realmFamily, type RealmFamily } from "./realms";

/** The Realm light of the sprite portraits (Soul cards, the Afterlife identity): a Soul's three tones take the
 *  ground, horizon and highlight of its Realm family. The diorama itself is lit by the sơn mài finish (lacquer.ts). */
const realmLight: Record<RealmFamily, { ground: number; horizon: number; highlight: number }> = {
  shadow: { horizon: 0x7898b0, ground: 0x35445d, highlight: 0xc2e1e5 },
  torment: { horizon: 0xb65f52, ground: 0x472f3e, highlight: 0xf8ab7a },
  blessed: { horizon: 0xf4d49c, ground: 0x765947, highlight: 0xffedc0 },
};

export function soulPalette(realm?: string, translucent = false): Rgba[] {
  const light = realmLight[realmFamily(realm) ?? "shadow"];
  const colours = palette.slice();
  colours[ink.soulShadow] = rgba(light.ground);
  colours[ink.soulMiddle] = rgba(light.horizon);
  colours[ink.soulLight] = rgba(light.highlight);
  return translucent ? colours.map(([r, g, b, a]) => [r, g, b, a ? 144 : 0]) : colours;
}
