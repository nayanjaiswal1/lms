export const ROW_PREFIX = "path-row-";

/** DOM id of a path item's row: the anchor the finder links to (`/paths/<slug>#<id>`) and the split view scrolls to. */
export function pathRowId(itemId: string): string {
  return `${ROW_PREFIX}${itemId}`;
}

/** The item id inside a row id from `pathRowId`. */
export function itemIdFromRowId(rowId: string): string {
  return rowId.slice(ROW_PREFIX.length);
}

const REVEAL_EVENT = "mf:reveal-row";
const FLASH_MS = 3000;

/** Scrolls a row to the middle of the screen and highlights it for a few seconds, so the eye finds it. False when the row is not on the page. */
export function scrollToRow(rowId: string): boolean {
  const el = document.getElementById(rowId);
  if (!el) return false;
  el.scrollIntoView({ block: "center" });
  // Ring and tint hold for most of the time, then fade, so the row is easy to find after the scroll settles.
  const on = { backgroundColor: "hsl(var(--primary) / 0.14)", boxShadow: "inset 0 0 0 2px hsl(var(--primary))" };
  const off = { backgroundColor: "transparent", boxShadow: "inset 0 0 0 2px transparent" };
  el.animate([on, { ...on, offset: 0.75 }, off], { duration: FLASH_MS });
  return true;
}

/** Subscribe to reveal requests; return true from `handler` to say you took care of the scroll. */
export function onRevealRow(handler: (rowId: string) => boolean): () => void {
  const listener = (e: Event) => {
    if (e instanceof CustomEvent && typeof e.detail === "string" && handler(e.detail)) e.preventDefault();
  };
  window.addEventListener(REVEAL_EVENT, listener);
  return () => window.removeEventListener(REVEAL_EVENT, listener);
}

/** Brings a row into view: a view that hides it (a collapsed group) opens it first via `onRevealRow`; otherwise a plain scroll. False when this view has no such row. */
export function revealRow(rowId: string): boolean {
  const taken = !window.dispatchEvent(new CustomEvent(REVEAL_EVENT, { detail: rowId, cancelable: true }));
  return taken || scrollToRow(rowId);
}
