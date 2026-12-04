import { useEffect, useSyncExternalStore } from "react";

const listeners = new Set<() => void>();
const scrolledTo = new Set<string>();

const key = (pathId: string) => `mf:last-opened:v1:${pathId}`;

export function getLastOpened(pathId: string): string | null {
  try {
    return sessionStorage.getItem(key(pathId));
  } catch {
    return null;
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

function clearLastOpened(pathId: string, itemId: string): void {
  if (getLastOpened(pathId) !== itemId) return;
  try {
    sessionStorage.removeItem(key(pathId));
  } catch {
    return;
  }
  listeners.forEach((l) => l());
}

function subscribeLastOpened(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function claimScroll(pathId: string): boolean {
  if (scrolledTo.has(pathId)) return false;
  scrolledTo.add(pathId);
  return true;
}

export function useLastOpenedId(pathId: string): string | null {
  return useSyncExternalStore(
    subscribeLastOpened,
    () => getLastOpened(pathId),
    () => null,
  );
}

export function useClearLastOpenedOnClick(pathId: string): void {
  const id = useLastOpenedId(pathId);
  useEffect(() => {
    if (!id) return;
    const clear = () => clearLastOpened(pathId, id);
    document.addEventListener("pointerdown", clear, { once: true, capture: true });
    return () => document.removeEventListener("pointerdown", clear, { capture: true });
  }, [pathId, id]);
}

export function scrollIfLastOpened(el: HTMLElement | null, pathId: string, isLastOpened: boolean): void {
  if (el && isLastOpened && claimScroll(pathId)) el.scrollIntoView({ block: "center" });
}

export const LAST_OPENED_ROW = "ring-1 ring-inset ring-primary/40 bg-primary/5";

export function useRememberOpened(scope: string, id: string) {
  const isLast = useLastOpenedId(scope) === id;
  return {
    isLast,
    props: {
      ref: (el: HTMLElement | null) => scrollIfLastOpened(el, scope, isLast),
      onClickCapture: (e: React.MouseEvent) => {
        if ((e.target as HTMLElement).closest("a")) setLastOpened(scope, id);
      },
    },
  };
}
