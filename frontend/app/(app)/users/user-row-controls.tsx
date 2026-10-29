"use client";

import { useHasPermission } from "@/lib/auth/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import type { OrgRole } from "@/lib/orgs/types";
import { ManageFeaturesDialog } from "@/app/(app)/users/manage-features-dialog";
import { ManageRolesDialog } from "@/app/(app)/users/manage-roles-dialog";
import { UserActionsMenu } from "@/app/(app)/users/user-actions-menu";

interface Props {
  orgId: string;
  userId: string;
  memberId: string;
  name: string;
  email: string;
  status: string;
  accountStatus: string;
  orgRole: OrgRole | null;
  /** Server-computed: the caller outranks this member (never themselves). */
  manageable: boolean;
  /** Org roles the caller may assign, from the same API response. */
  grantableOrgRoles: OrgRole[];
}

// Per-person controls shared by the users table and the user detail page.
// Shown only for rows the backend would accept the write for: the caller needs
// manage_members and must outrank the member, so a plain admin never sees
// actions on an owner or a peer admin.
export function UserRowControls({
  orgId, userId, memberId, name, email, status, accountStatus, orgRole, manageable, grantableOrgRoles,
}: Props) {
  const canManageMembers = useHasPermission(PERMISSIONS.ADMIN.MANAGE_MEMBERS);
  const canManageOrg = useHasPermission(PERMISSIONS.ADMIN.MANAGE_ORG);
  if (!manageable || !canManageMembers) return null;

  return (
    <>
      {canManageOrg && <ManageFeaturesDialog orgId={orgId} userId={userId} userName={name} />}
      <UserActionsMenu
        accountStatus={accountStatus}
        canManageFeatures={canManageOrg}
        email={email}
        memberId={memberId}
        name={name}
        orgId={orgId}
        status={status}
        userId={userId}
      />
      <ManageRolesDialog
        grantableOrgRoles={grantableOrgRoles}
        memberId={memberId}
        orgId={orgId}
        orgRole={orgRole}
        userId={userId}
        userName={name}
      />
    </>
  );
}
