// The problem a visitor last opened on another site, per sheet, so coming back shows where they left off.
// sessionStorage is per browser tab: two tabs on different sheets (or the same one) each remember their own.

const listeners = new Set<() => void>();
const scrolledTo = new Set<string>();

const key = (pathId: string) => `mf:last-opened:v1:${pathId}`;

export function getLastOpened(pathId: string): string | null {
  try {
    return sessionStorage.getItem(key(pathId));
  } catch {
    return null; // storage blocked: nothing remembered
  }
}

export function setLastOpened(pathId: string, itemId: string): void {
  try {
    sessionStorage.setItem(key(pathId), itemId);
  } catch {
    return;
  }
  listeners.forEach((l) => l());
}

export function subscribeLastOpened(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** True once per page load for a sheet: the first render of its last-opened row should scroll it into view. */
export function claimScroll(pathId: string): boolean {
  if (scrolledTo.has(pathId)) return false;
  scrolledTo.add(pathId);
  return true;
}
