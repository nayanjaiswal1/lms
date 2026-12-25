import { notFound } from "next/navigation"
import { Badge } from "@nayanjaiswal1/kit/ui/badge"
import { apiGet } from "@/lib/server/api"
import { getMyPermissions } from "@/lib/server/permissions"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

interface Permission {
  id: string
  code: string
  name: string
  description: string
  module: string
  is_active: boolean
}

async function fetchPermissions(): Promise<Permission[]> {
  try {
    const body = await apiGet<{ permissions: Permission[] }>("/api/admin/rbac/permissions?limit=100")
    return body.permissions ?? []
  } catch {
    return []
  }
}

function groupByModule(permissions: Permission[]): Record<string, Permission[]> {
  return permissions.reduce<Record<string, Permission[]>>((acc, p) => {
    if (!acc[p.module]) acc[p.module] = []
    acc[p.module].push(p)
    return acc
  }, {})
}

export const metadata = { title: "Permission catalogue" };

export default async function PermissionsPage() {
  const myPerms = await getMyPermissions()
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ROLES) &&
      !myPerms.includes(PERMISSIONS.ADMIN.MANAGE_PERMISSIONS)) {
    notFound()
  }

  const permissions = await fetchPermissions()
  const grouped = groupByModule(permissions)
  const modules = Object.keys(grouped).sort()

  return (
    <div className="page-container">
      <PageHeader title="Permission Catalogue" description="Platform-wide permission codes. Read-only — assigned to roles, not users directly.">
        <Badge variant="outline">{permissions.length} permissions</Badge>
      </PageHeader>

      <div className="mt-8 space-y-8">
        {modules.map((module) => (
          <section key={module}>
            <h2 className="section-title capitalize mb-4">{module}</h2>
            <ResponsiveTable>
              <table className="w-full text-sm">
                <thead>
                  <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
                    <th className="pb-2 pe-6 font-medium">Name</th>
                    <th className="pb-2 font-medium">Description</th>
                  </tr>
                </thead>
                <tbody>
                  {grouped[module].map((p) => (
                    <tr className="whitespace-nowrap border-b border-border last:border-0" key={p.id}>
                      <td className="py-3 pe-6 font-medium whitespace-normal break-words">{p.name}</td>
                      <td className="py-3 text-muted-foreground whitespace-normal min-w-40 max-w-md break-words">{p.description}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </ResponsiveTable>
          </section>
        ))}
      </div>
    </div>
  )
}
