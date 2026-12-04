export interface PermissionGated {
  requiredPermission?: string | string[];
  hideForPermission?: string | string[];
}

const holdsAny = (perms: ReadonlySet<string>, codes: string | string[]): boolean =>
  (Array.isArray(codes) ? codes : [codes]).some((p) => perms.has(p));

export const isPermitted = (item: PermissionGated, perms: ReadonlySet<string>): boolean =>
  (!item.requiredPermission || holdsAny(perms, item.requiredPermission)) &&
  (!item.hideForPermission || !holdsAny(perms, item.hideForPermission));
