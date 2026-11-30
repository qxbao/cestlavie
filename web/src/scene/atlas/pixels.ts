export type Rgba = readonly [red: number, green: number, blue: number, alpha: number];

/** An own-property lookup, so a tag such as "constructor" or "__proto__" finds nothing. */
export function lookup<T>(entries: Readonly<Record<string, T>>, name?: string): T | undefined {
  return name && Object.hasOwn(entries, name) ? entries[name] : undefined;
}
