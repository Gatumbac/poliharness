/**
 * Content collections come back in no guaranteed order. Data files are written
 * in the order a maintainer wants them shown, so sort by the position of each
 * id in the source file. Entries missing from `ids` go last.
 */
export function sortByIds<T extends { id: string }>(entries: readonly T[], ids: readonly string[]): T[] {
  const rank = new Map(ids.map((id, index) => [id, index]));
  const position = (entry: T) => rank.get(entry.id) ?? Number.POSITIVE_INFINITY;
  return [...entries].sort((a, b) => position(a) - position(b));
}
