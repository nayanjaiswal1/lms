export interface VisitLists {
  recent: string[];
  frequent: string[];
}

export const NO_VISITS: VisitLists = { recent: [], frequent: [] };

export function matchNavHref(pathname: string, hrefs: readonly string[]): string | null {
  let best: string | null = null;
  for (const href of hrefs) {
    const hit = pathname === href || pathname.startsWith(`${href}/`);
    if (hit && (!best || href.length > best.length)) best = href;
  }
  return best;
}
