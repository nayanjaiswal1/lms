import { formatDate } from "@/lib/tickets/format";
import { notFound, redirect } from "next/navigation"
import { Badge } from "@nayanjaiswal1/kit/ui/badge"
import { Breadcrumb } from "@/components/shared/breadcrumb"
import { getMyPermissions } from "@/lib/server/permissions"
import { apiGet } from "@/lib/server/api"
import { getCurrentOrgId } from "@/lib/server/claims"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import ROUTES from "@/lib/routes"
import { RoleBadges } from "@/app/(app)/users/role-badges"
import { UserRowControls } from "@/app/(app)/users/user-row-controls"
import { UserDetailTabs, TAB_VALUES, type TabValue } from "@/app/(app)/users/[id]/user-detail-tabs"
import { OverviewTab } from "@/app/(app)/users/[id]/overview-tab"
import { CoursesTab } from "@/app/(app)/users/[id]/courses-tab"
import { AccessTab } from "@/app/(app)/users/[id]/access-tab"
import { AuditTab } from "@/app/(app)/users/[id]/audit-tab"
import type { AuditEntry, PermissionMeta, SecurityEvent, RoleFull, UserOverview } from "@/app/(app)/users/[id]/types"
import type { OrgRole } from "@/lib/orgs/types"

interface UserDetail {
  id: string
  member_id: string
  name: string
  email: string
  avatar_url: string | null
  org_role: OrgRole
  role_names: string[]
  status: string
  account_status: string
  joined_at: string
  manageable: boolean
  title: string | null
  grantable_org_roles?: OrgRole[]
}

function orgRoleBadgeClass(role: string): string {
  switch (role) {
    case "owner": return "bg-primary text-primary-foreground"
    case "admin": return "bg-muted text-foreground"
    default:      return "bg-muted text-muted-foreground"
  }
}

interface PageProps {
  params: Promise<{ id: string; tab?: string[] }>
}

export async function generateMetadata({ params }: PageProps) {
  const { id } = await params
  const user = await apiGet<UserDetail>(`/api/admin/rbac/users/${id}`).catch(() => null)
  return { title: user?.name ?? "User" }
}

export default async function UserDetailPage({ params }: PageProps) {
  const { id, tab: segments = [] } = await params
  if (segments.length > 1 || (segments[0] && !TAB_VALUES.includes(segments[0] as TabValue))) notFound()
  if (segments[0] === "overview") redirect(ROUTES.userDetail(id))
  const activeTab: TabValue = (segments[0] as TabValue | undefined) ?? "overview"

  const myPerms = await getMyPermissions()
  const canView = myPerms.includes(PERMISSIONS.ADMIN.VIEW_MEMBERS) || myPerms.includes(PERMISSIONS.ADMIN.MANAGE_MEMBERS)
  if (!canView) notFound()

  const { VIEW_AUDIT_LOG, MANAGE_ROLES, MANAGE_PERMISSIONS } = PERMISSIONS.ADMIN
  const canViewAudit = myPerms.includes(VIEW_AUDIT_LOG)
  const canReadCatalog = canViewAudit || myPerms.includes(MANAGE_ROLES) || myPerms.includes(MANAGE_PERMISSIONS)
  if (activeTab === "audit" && !canViewAudit) notFound()

  const orgId = await getCurrentOrgId()
  if (!orgId) redirect(ROUTES.ORG_SELECT)

  const [user, overview, rolesData, permsData, overridesData, auditData, securityData, catalogData] = await Promise.all([
    apiGet<UserDetail>(`/api/admin/rbac/users/${id}`),
    apiGet<UserOverview>(`/api/admin/rbac/users/${id}/overview`),
    apiGet<{ roles: RoleFull[] }>(`/api/admin/rbac/users/${id}/roles`),
    apiGet<{ permissions: string[] }>(`/api/admin/rbac/users/${id}/permissions`),
    apiGet<{ permissions: PermissionMeta[] }>(`/api/admin/rbac/users/${id}/permission-overrides`),
    canViewAudit ? apiGet<{ entries: AuditEntry[] }>(`/api/admin/rbac/audit?subject_id=${id}&limit=25`) : Promise.resolve({ entries: [] }),
    canViewAudit ? apiGet<{ events: SecurityEvent[] }>(`/api/admin/rbac/users/${id}/security-events?limit=25`) : Promise.resolve({ events: [] }),
    canReadCatalog ? apiGet<{ permissions: PermissionMeta[] }>(`/api/admin/rbac/permissions?limit=100`) : Promise.resolve({ permissions: [] }),
  ])

  const roles = rolesData.roles ?? []

  const tabs = [
    { value: "overview" as const, label: "Overview", content: <OverviewTab overview={overview} roleCount={roles.length} /> },
    { value: "courses" as const, label: "Courses", content: <CoursesTab enrollments={overview.enrollments} /> },
    {
      value: "access" as const,
      label: "Access",
      content: (
        <AccessTab
          effectivePermissions={permsData.permissions ?? []}
          overrides={overridesData.permissions ?? []}
          permissionCatalog={catalogData.permissions ?? []}
          roles={roles}
        />
      ),
    },
    ...(canViewAudit
      ? [{ value: "audit" as const, label: "Audit Log", content: <AuditTab entries={auditData.entries ?? []} userId={user.id} securityEvents={securityData.events ?? []} /> }]
      : []),
  ]

  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Users", href: ROUTES.USERS }, { label: user.name }]} />

      <div className="page-header">
        <div className="flex items-center gap-4 min-w-0">
          <div className="h-14 w-14 shrink-0 rounded-full bg-muted flex items-center justify-center text-lg font-medium text-foreground overflow-hidden">
            {user.avatar_url ? (
              /* eslint-disable-next-line @next/next/no-img-element */
              <img alt={user.name} className="h-14 w-14 rounded-full object-cover" src={user.avatar_url} />
            ) : (
              user.name.charAt(0).toUpperCase()
            )}
          </div>
          <div className="min-w-0">
            <h1 className="page-title truncate">{user.name}</h1>
            {user.title && <p className="text-foreground mt-1 truncate">{user.title}</p>}
            <p className="text-muted-foreground mt-1 truncate">{user.email}</p>
          </div>
        </div>

        <div className="flex items-center gap-1">
          <UserRowControls
            accountStatus={user.account_status}
            email={user.email}
            grantableOrgRoles={user.grantable_org_roles ?? []}
            manageable={user.manageable}
            memberId={user.member_id}
            name={user.name}
            orgId={orgId}
            orgRole={user.org_role}
            status={user.status}
            title={user.title}
            userId={user.id}
          />
        </div>
      </div>

      <div className="mt-8 card-base p-6">
        <div className="flex flex-wrap items-center gap-3">
          <Badge className={orgRoleBadgeClass(user.org_role)} variant="outline">
            {user.org_role}
          </Badge>
          <RoleBadges roleNames={user.role_names} />

          {user.status !== "active" && (
            <Badge variant={user.status === "suspended" ? "destructive" : "secondary"}>
              org: {user.status}
            </Badge>
          )}
          {user.account_status !== "active" && (
            <Badge variant="destructive">account: {user.account_status}</Badge>
          )}

          <span className="ml-auto text-sm text-muted-foreground">
            Joined {formatDate(user.joined_at)}
          </span>
        </div>
      </div>

      <UserDetailTabs active={activeTab} tabs={tabs} userId={user.id} />
    </div>
  )
}
