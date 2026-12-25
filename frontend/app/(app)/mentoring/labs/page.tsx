import type { Metadata } from "next"
import { LearnerLabsHeader } from "@/components/labs/sharing/learner-labs-header"
import { WatchableSessions } from "@/components/labs/sharing/watchable-sessions"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import type { WatchableSession } from "@/lib/labs/sharing"
import { apiGetPage } from "@/lib/server/api"
import { requireAnyPermission } from "@/lib/server/permissions"

export const metadata: Metadata = { title: "Learner labs" }

export default async function LearnerLabsPage() {
  await requireAnyPermission([PERMISSIONS.LABS.ATTACH])
  const initial = await apiGetPage<WatchableSession>("/api/labs/attach/sessions")
  return (
    <div className="page-container space-y-6">
      <LearnerLabsHeader view="running" />
      <WatchableSessions initial={initial} />
    </div>
  )
}
