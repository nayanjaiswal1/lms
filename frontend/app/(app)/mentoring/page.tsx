import { redirect } from "next/navigation";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";

const MENTOR_QUEUE_PERMISSIONS: readonly string[] = [
  PERMISSIONS.MENTORING.CLAIM_TICKETS,
  PERMISSIONS.MENTORING.ASSIGN_TICKETS,
];

export default async function Page() {
  const held = await getMyPermissions();
  redirect(MENTOR_QUEUE_PERMISSIONS.some((code) => held.includes(code)) ? ROUTES.MENTORING_TICKETS : ROUTES.MENTORS);
}
