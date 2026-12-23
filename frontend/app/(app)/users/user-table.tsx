"use client";

import { parseAsStringLiteral, useQueryState } from "nuqs";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { UserLink } from "@/components/shared/user-link";
import { useRowSelection } from "@nayanjaiswal1/kit/hooks/use-row-selection";
import type { OrgRole } from "@/lib/orgs/types";
import { UserRowControls } from "@/app/(app)/users/user-row-controls";
import { RoleBadges } from "@/app/(app)/users/role-badges";
import { RoleLegend } from "@/app/(app)/users/role-legend";
import { UserBulkActions } from "@/app/(app)/users/user-bulk-actions";
import { STATUS_FILTERS } from "@/app/(app)/users/user-filters";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

export interface UserSummary {
  id: string;
  member_id: string;
  name: string;
  email: string;
  avatar_url: string | null;
  role_names: string[];
  status: string;
  account_status: string;
  joined_at: string;
  manageable: boolean;
  title: string | null;
}

export interface RoleOption {
  id: string;
  name: string;
}

export interface MergedUser {
  id: string;
  memberId: string;
  name: string;
  email: string;
  avatarUrl: string | null;
  orgRole: OrgRole | null;
  title: string | null;
  roleNames: string[];
  status: string;
  accountStatus: string | null;
  joinedAt: string;
  manageable: boolean;
}

interface Props {
  users: MergedUser[];
  orgId: string;
  grantableOrgRoles: OrgRole[];
}

function orgRoleBadgeClass(role: string): string {
  switch (role) {
    case "owner": return "bg-primary text-primary-foreground";
    case "admin": return "bg-muted text-foreground";
    default:      return "bg-muted text-muted-foreground";
  }
}

export function UserTable({ users, orgId, grantableOrgRoles }: Props) {
  const [status] = useQueryState("status", parseAsStringLiteral(STATUS_FILTERS).withDefault("all"));
  const [roleName] = useQueryState("role", { defaultValue: "all" });

  const filtered = users.filter((u) => {
    if (status !== "all" && u.status !== status) return false;
    if (roleName !== "all" && !u.roleNames.includes(roleName)) return false;
    return true;
  });

  const selection = useRowSelection(filtered.filter((u) => u.manageable).map((u) => u.id));
  const selectedMemberIds = filtered
    .filter((u) => selection.isSelected(u.id))
    .map((u) => u.memberId);

  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">
        {filtered.length} of {users.length} {users.length === 1 ? "user" : "users"}
      </p>

      <UserBulkActions
        count={selection.selected.size}
        memberIds={selectedMemberIds}
        orgId={orgId}
        onDone={selection.clear}
      />

      {filtered.length === 0 ? (
        <div className="empty-state">
          <p className="text-muted-foreground">No users match these filters.</p>
        </div>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-muted-foreground whitespace-nowrap">
                <th className="pb-2 pr-6 font-medium">
                  <span className="inline-flex items-center gap-3">
                    <Checkbox
                      aria-label="Select all users"
                      checked={selection.allSelected ? true : selection.someSelected ? "indeterminate" : false}
                      onCheckedChange={selection.toggleAll}
                    />
                    Name
                  </span>
                </th>
                <th className="pb-2 pr-6 font-medium">
                  <span className="inline-flex items-center gap-0.5">
                    Roles
                    <RoleLegend />
                  </span>
                </th>
                <th className="pb-2 font-medium" />
              </tr>
            </thead>
            <tbody>
              {filtered.map((user) => (
                <tr className="border-b border-border last:border-0 whitespace-nowrap" key={user.id}>
                  <td className="py-3 pr-6">
                    <div className="flex items-center gap-3 min-w-0">
                      {user.manageable ? (
                        <Checkbox
                          aria-label={`Select ${user.name}`}
                          checked={selection.isSelected(user.id)}
                          onCheckedChange={() => selection.toggle(user.id)}
                        />
                      ) : (
                        <span aria-hidden className="w-4 shrink-0" />
                      )}
                      <div className="relative flex-shrink-0">
                        <div className="h-8 w-8 rounded-full bg-muted flex items-center justify-center text-xs font-medium text-foreground overflow-hidden">
                          {user.avatarUrl ? (
                            /* eslint-disable-next-line @next/next/no-img-element */
                            <img
                              alt={user.name}
                              className="h-8 w-8 rounded-full object-cover"
                              src={user.avatarUrl}
                            />
                          ) : (
                            user.name.charAt(0).toUpperCase()
                          )}
                        </div>
                        {user.status !== "active" && (
                          <span
                            aria-hidden
                            className={`absolute -bottom-0.5 -right-0.5 h-2.5 w-2.5 rounded-full ring-2 ring-background ${
                              user.status === "suspended" ? "bg-destructive" : "bg-muted-foreground"
                            }`}
                          />
                        )}
                      </div>
                      <div className="min-w-0">
                        <div className="truncate">
                          <UserLink className="font-medium text-foreground hover:underline" userId={user.id}>
                            {user.name}
                          </UserLink>
                          {user.status !== "active" && (
                            <sup
                              className={`ml-1 font-semibold ${
                                user.status === "suspended" ? "text-destructive" : "text-muted-foreground"
                              }`}
                            >
                              {user.status}
                            </sup>
                          )}
                          {user.accountStatus && user.accountStatus !== "active" && (
                            <sup className="ml-1 font-semibold text-destructive">{user.accountStatus}</sup>
                          )}
                        </div>
                        {user.title && <div className="text-xs text-foreground truncate">{user.title}</div>}
                        <div className="text-xs text-muted-foreground truncate">{user.email}</div>
                      </div>
                    </div>
                  </td>
                  <td className="py-3 pr-6">
                    <div className="flex items-center gap-2 flex-wrap">
                      {user.orgRole && (
                        <Badge className={orgRoleBadgeClass(user.orgRole)} variant="outline">
                          {user.orgRole}
                        </Badge>
                      )}
                      <RoleBadges roleNames={user.roleNames} />
                    </div>
                  </td>
                  <td className="py-3 text-right">
                    <div className="flex items-center justify-end gap-1">
                      <UserRowControls
                        accountStatus={user.accountStatus ?? "active"}
                        email={user.email}
                        grantableOrgRoles={grantableOrgRoles}
                        manageable={user.manageable}
                        memberId={user.memberId}
                        name={user.name}
                        orgId={orgId}
                        orgRole={user.orgRole}
                        status={user.status}
                        title={user.title}
                        userId={user.id}
                      />
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </div>
  );
}
