import type { Metadata } from "next"
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header"
import { RecordingsTable } from "@/components/labs/sharing/recordings-table"
import type { LabRecording } from "@/lib/labs/sharing"
import { apiGetPage } from "@/lib/server/api"

export const metadata: Metadata = { title: "Lab recordings" }

export default async function LabRecordingsPage() {
  const initial = await apiGetPage<LabRecording>("/api/labs/recordings")
  return (
    <div className="page-container space-y-6">
      <PageHeader
        description="Terminal recordings you turned on. You can replay them, and so can mentors and instructors who are allowed to ask to watch your labs."
        title="Lab recordings"
      />
      <RecordingsTable initial={initial} owner="me" />
    </div>
  )
}
