/** What the engine sends for a year or card (the Picture message). Every name is looked up in the atlas;
 *  nothing here knows a Territory, a Realm or a Role. */
export interface ScenePicture {
  kind: string; // life | afterlife | crossing
  setting?: string;
  era?: string;
  costume?: string;
  time?: string;
  season?: string;
  weather?: string;
  figures?: { role: string; age: number; sex?: string; outfit?: string }[];
  /** The Life itself, added by the client (the engine's Figures are the people around it). */
  self?: { age: number; sex?: string };
  props?: string[];
  focal?: string;
  overlays?: string[];
  realm?: string;
  depth?: number;
  soul?: { role?: string; rank?: string; rankNo?: number; ranks?: number; roleName?: string; rankName?: string };
  ghostly?: boolean;
  /** The Life's work outfit ("student" at school) and the household trade (a business id or the family_trade value). */
  outfit?: string;
  trade?: string;
}
