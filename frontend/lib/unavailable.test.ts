import { describe, expect, it } from "vite-plus/test";
import { unavailableNotice, type UnavailableViewer } from "@/lib/unavailable";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";

const base: UnavailableViewer = { reason: "feature", feature: "wiki", orgFeatures: [], permissions: [], platformStaff: false, orgId: "org-1" };

describe("unavailableNotice", () => {
  it("sends platform staff to the org's feature switches, naming the feature", () => {
    const n = unavailableNotice({ ...base, platformStaff: true });
    expect(n.description).toContain("Wiki");
    expect(n.action?.href).toBe(ROUTES.platformOrgFeatures("org-1"));
  });

  it("tells an org admin the platform enables features, not to ask an admin", () => {
    const n = unavailableNotice({ ...base, permissions: [PERMISSIONS.ADMIN.MANAGE_ORG] });
    expect(n.description).not.toContain("organization's admin");
    expect(n.action?.href).toBe(ROUTES.SUPPORT);
  });

  it("says the account lacks it when the org has the feature on", () => {
    const n = unavailableNotice({ ...base, orgFeatures: ["wiki"], platformStaff: true });
    expect(n.description).toContain("your account doesn't include it");
    expect(n.action).toBeUndefined();
  });

  it("sends an org admin to member feature switches when the org has the feature on", () => {
    const n = unavailableNotice({ ...base, orgFeatures: ["wiki"], permissions: [PERMISSIONS.ADMIN.MANAGE_ORG, PERMISSIONS.ADMIN.VIEW_MEMBERS] });
    expect(n.description).not.toContain("organization's admin");
    expect(n.action?.href).toBe(ROUTES.USERS);
  });

  it("points a role manager at roles for a missing permission", () => {
    expect(unavailableNotice({ ...base, reason: "permission", permissions: [PERMISSIONS.ADMIN.MANAGE_ROLES] }).action?.href).toBe(ROUTES.ADMIN_RBAC_ROLES);
    expect(unavailableNotice({ ...base, reason: "permission" }).action).toBeUndefined();
  });

  it("ignores an unknown feature key", () => {
    expect(unavailableNotice({ ...base, feature: "constructor" }).description).toMatch(/^This feature/);
  });
});
