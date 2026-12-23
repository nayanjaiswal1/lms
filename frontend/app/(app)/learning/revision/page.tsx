import { redirect } from "next/navigation";

import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { learningHome } from "@/lib/server/questions";

export default async function RevisionPage() {
  await requireAnyPermission([PERMISSIONS.CONTENT.SRS]);
  redirect(`${await learningHome()}?open=revision`);
}
