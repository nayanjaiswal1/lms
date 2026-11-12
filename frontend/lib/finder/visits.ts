/** The user's pages by last visit and by visit count, as the backend stores them (paths of app pages). */
export interface VisitLists {
  recent: string[];
  frequent: string[];
}

export const NO_VISITS: VisitLists = { recent: [], frequent: [] };

/** The page a URL belongs to: the longest menu href that is the path or a parent of it (/paths/python -> /paths). */
export function matchNavHref(pathname: string, hrefs: readonly string[]): string | null {
  let best: string | null = null;
  for (const href of hrefs) {
    const hit = pathname === href || pathname.startsWith(`${href}/`);
    if (hit && (!best || href.length > best.length)) best = href;
  }
  return best;
}
