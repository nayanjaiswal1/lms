import type { Metadata } from "next"
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header"
import { DeleteRecordingButton } from "@/components/labs/sharing/delete-recording-button"
import { ReplayPlayer } from "@/components/labs/sharing/replay-player"
import type { RecordingReplay } from "@/lib/labs/sharing"
import { apiGet } from "@/lib/server/api"
import { formatDateTime } from "@/lib/tickets/format"

export const metadata: Metadata = { title: "Lab replay", robots: { index: false, follow: false } }

interface PageProps {
  params: Promise<{ recordingId: string }>
}

export default async function LabReplayPage({ params }: PageProps) {
  const { recordingId } = await params
  const { recording, events } = await apiGet<RecordingReplay>(`/api/labs/recordings/${encodeURIComponent(recordingId)}`)
  const when = formatDateTime(recording.created_at)
  return (
    <div className="page-container space-y-6">
      <PageHeader
        description={recording.mine ? `Recorded ${when}` : `${recording.learner_name}, recorded ${when}`}
        title={recording.lab_title}
      >
        {recording.mine && <DeleteRecordingButton id={recording.id} labTitle={recording.lab_title} />}
      </PageHeader>
      {recording.truncated && (
        <p className="text-sm text-muted-foreground">This recording stops early because it reached the 5 MB limit.</p>
      )}
      {events.length === 0 ? (
        <p className="empty-state">Nothing was printed while recording was on.</p>
      ) : (
        <ReplayPlayer events={events} />
      )}
    </div>
  )
}
