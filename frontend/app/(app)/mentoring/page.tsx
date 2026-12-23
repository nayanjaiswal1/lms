import { redirect } from "next/navigation";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";

export default async function Page() {
  const held = await getMyPermissions();
  redirect(held.includes(PERMISSIONS.MENTORING.VIEW_TICKETS) ? ROUTES.MENTORING_TICKETS : ROUTES.MENTORS);
}
