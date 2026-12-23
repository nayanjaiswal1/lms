interface PublicViewRoute {
  pattern: string;
  except?: readonly string[];
}

const PUBLIC_VIEW_ROUTES: readonly PublicViewRoute[] = [
  { pattern: "/courses" },
  { pattern: "/courses/:slug", except: ["new", "archived", "wishlist"] },
  { pattern: "/paths" },
  { pattern: "/paths/:slug", except: ["new", "join"] },
];

function matches({ pattern, except = [] }: PublicViewRoute, pathname: string): boolean {
  const want = pattern.split("/");
  const got = pathname.split("/");
  if (want.length !== got.length) return false;
  return want.every((seg, i) => (seg.startsWith(":") ? got[i] !== "" && !except.includes(got[i]) : seg === got[i]));
}

export function isPublicViewRoute(pathname: string): boolean {
  return PUBLIC_VIEW_ROUTES.some((r) => matches(r, pathname));
}
