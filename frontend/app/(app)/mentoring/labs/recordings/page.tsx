import type { Metadata } from "next"
import { LearnerLabsHeader } from "@/components/labs/sharing/learner-labs-header"
import { RecordingsTable } from "@/components/labs/sharing/recordings-table"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import type { LabRecording } from "@/lib/labs/sharing"
import { apiGetPage } from "@/lib/server/api"
import { requireAnyPermission } from "@/lib/server/permissions"

export const metadata: Metadata = { title: "Learner lab recordings" }

export default async function LearnerLabRecordingsPage() {
  await requireAnyPermission([PERMISSIONS.LABS.ATTACH])
  const initial = await apiGetPage<LabRecording>("/api/labs/attach/recordings")
  return (
    <div className="page-container space-y-6">
      <LearnerLabsHeader view="recordings" />
      <RecordingsTable initial={initial} owner="learners" />
    </div>
  )
}
