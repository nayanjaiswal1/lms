import { notFound } from "next/navigation"
import { apiGet } from "@/lib/server/api"
import { getMyPermissions } from "@/lib/server/permissions"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import { CreateRoleDialog } from "./create-role-dialog"
import { RoleFilters } from "./role-filters"
import { RoleTable, type Role } from "./role-table"
import { ListSearch } from "@/components/shared/list-search"
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

async function fetchRoles(search: string): Promise<{ roles: Role[]; total: number }> {
  const qs = search ? `&search=${encodeURIComponent(search)}` : ""
  try {
    const body = await apiGet<{ roles: Role[]; total: number }>(`/api/admin/rbac/roles?limit=100${qs}`)
    return { roles: body.roles ?? [], total: body.total ?? 0 }
  } catch {
    return { roles: [], total: 0 }
  }
}

export const metadata = { title: "Roles" };

export default async function RolesPage({ searchParams }: { searchParams: Promise<{ search?: string }> }) {
  const myPerms = await getMyPermissions()
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ROLES)) {
    notFound()
  }

  const search = (await searchParams).search?.trim() ?? ""
  const { roles } = await fetchRoles(search)

  return (
    <div className="page-container">
      <PageHeader title="Roles" description="Manage permission bundles. System roles are read-only; create custom roles for your org.">
        <CreateRoleDialog />
      </PageHeader>

      {roles.length === 0 && !search ? (
        <div className="empty-state mt-8">
          <p className="text-muted-foreground">No roles yet.</p>
        </div>
      ) : (
        <>
          <div className="mt-6 flex flex-wrap items-center gap-3">
            <ListSearch label="Search roles" param="search" />
            <RoleFilters />
          </div>
          <div className="mt-6">
            <RoleTable roles={roles} />
          </div>
        </>
      )}
    </div>
  )
}
