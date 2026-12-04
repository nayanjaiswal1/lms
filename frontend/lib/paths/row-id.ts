export const ROW_PREFIX = "path-row-";

export function pathRowId(itemId: string): string {
  return `${ROW_PREFIX}${itemId}`;
}

export function itemIdFromRowId(rowId: string): string {
  return rowId.slice(ROW_PREFIX.length);
}

const REVEAL_EVENT = "mf:reveal-row";
const FLASH_MS = 3000;

export function scrollToRow(rowId: string): boolean {
  const el = document.getElementById(rowId);
  if (!el) return false;
  el.scrollIntoView({ block: "center" });
  const on = { backgroundColor: "hsl(var(--primary) / 0.14)", boxShadow: "inset 0 0 0 2px hsl(var(--primary))" };
  const off = { backgroundColor: "transparent", boxShadow: "inset 0 0 0 2px transparent" };
  el.animate([on, { ...on, offset: 0.75 }, off], { duration: FLASH_MS });
  return true;
}

export function onRevealRow(handler: (rowId: string) => boolean): () => void {
  const listener = (e: Event) => {
    if (e instanceof CustomEvent && typeof e.detail === "string" && handler(e.detail)) e.preventDefault();
  };
  window.addEventListener(REVEAL_EVENT, listener);
  return () => window.removeEventListener(REVEAL_EVENT, listener);
}

export function revealRow(rowId: string): boolean {
  const taken = !window.dispatchEvent(new CustomEvent(REVEAL_EVENT, { detail: rowId, cancelable: true }));
  return taken || scrollToRow(rowId);
}
