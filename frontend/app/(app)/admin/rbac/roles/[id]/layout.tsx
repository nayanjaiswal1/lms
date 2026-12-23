import { notFound } from "next/navigation";
import { apiGet } from "@/lib/server/api";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { humanizeKey } from "@/lib/humanize";

export async function generateMetadata({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const data = await apiGet<{ role: { name: string } }>(`/api/admin/rbac/roles/${id}`).catch(() => null);
  return { title: data ? humanizeKey(data.role.name) : "Role" };
}

export default async function RoleDetailLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_PERMISSIONS)) {
    notFound();
  }

  return children;
}
