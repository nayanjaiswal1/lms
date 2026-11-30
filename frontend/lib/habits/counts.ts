/** Returns counts with key moved by delta; a key at zero or below is dropped. */
export function addCount(counts: ReadonlyMap<string, number>, key: string, delta: number): Map<string, number> {
  const next = new Map(counts);
  const value = (next.get(key) ?? 0) + delta;
  if (value > 0) next.set(key, value);
  else next.delete(key);
  return next;
}
