// Routes an anonymous visitor may open at the same address a signed-in user gets the app page at. This list is
// the single place to open a route: the proxy lets cookie-less visitors through, and the layout gives them the
// slim public shell (components/layout/adaptive-shell.tsx). Authorization stays with each page (see
// components/shared/viewer-switch.tsx): a page that is not public for the visitor sends them to /login.
//
// `:name` matches one path segment. `except` lists values of the (first) param that belong to a different,
// signed-in-only route, e.g. /paths/new is not a path called "new".
interface PublicViewRoute {
  pattern: string;
  except?: readonly string[];
}

export const PUBLIC_VIEW_ROUTES: readonly PublicViewRoute[] = [
  { pattern: "/courses" },
  { pattern: "/courses/browse" },
  { pattern: "/paths" },
  { pattern: "/paths/:slug", except: ["discover", "new", "join"] },
];

function matches({ pattern, except = [] }: PublicViewRoute, pathname: string): boolean {
  const want = pattern.split("/");
  const got = pathname.split("/");
  if (want.length !== got.length) return false;
  return want.every((seg, i) => (seg.startsWith(":") ? got[i] !== "" && !except.includes(got[i]) : seg === got[i]));
}

/** True when an anonymous visitor may request `pathname` (the page still decides what, if anything, they see). */
export function isPublicViewRoute(pathname: string): boolean {
  return PUBLIC_VIEW_ROUTES.some((r) => matches(r, pathname));
}
