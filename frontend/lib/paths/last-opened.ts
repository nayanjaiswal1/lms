import { useSyncExternalStore } from "react";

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

/** The id last opened in this sheet / course (null on the server and when nothing is remembered). */
export function useLastOpenedId(pathId: string): string | null {
  return useSyncExternalStore(
    subscribeLastOpened,
    () => getLastOpened(pathId),
    () => null,
  );
}

/** Ref callback for a row: if it is the last-opened one, scroll it into view once per page load. */
export function scrollIfLastOpened(el: HTMLElement | null, pathId: string, isLastOpened: boolean): void {
  if (el && isLastOpened && claimScroll(pathId)) el.scrollIntoView({ block: "center" });
}

/** Classes that make the last-opened row stand out. */
export const LAST_OPENED_ROW = "ring-1 ring-inset ring-primary/40 bg-primary/5";

/** Scopes for lists that are not a path: the id remembered is the card the visitor opened. */
export const LAST_OPENED_SCOPE = { PATHS: "paths", COURSES: "courses", ASSESSMENTS: "assessments", LABS: "labs", INTERVIEW_EXP: "interview-exp", FAQ: "interview-faq", INTERVIEW_PREP: "interview-prep", LIBRARY: "library", PREP_ROUNDS: "interview-prep-rounds", MENTORS: "mentors", GROUPS: "groups", CONVERSATIONS: "conversations", WIKI: "wiki", TICKETS: "tickets", BUNDLES: "bundles", LAB_BLOCKS: "lab-blocks" } as const;

/** For a card in a list: spread `props` on its root element; `isLast` says to highlight it. Clicking a link inside remembers the card. */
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
