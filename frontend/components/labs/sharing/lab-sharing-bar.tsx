"use client"

import { useTransition } from "react"
import { toast } from "sonner"
import { AttachmentRow } from "@/components/labs/sharing/attachment-row"
import { RecordingControls } from "@/components/labs/sharing/recording-controls"
import { useLiveResource } from "@/hooks/use-live-resource"
import type { LabSharing } from "@/lib/labs/sharing"
import type { ActionResult } from "@/lib/server/api"

interface LabSharingBarProps {
  sessionId: string
}

export function LabSharingBar({ sessionId }: LabSharingBarProps) {
  const { data, failed, refresh } = useLiveResource<LabSharing>(`/labs/sessions/${sessionId}/sharing`, sessionId)
  const [pending, startTransition] = useTransition()

  function run(action: () => Promise<ActionResult<unknown>>) {
    startTransition(async () => {
      const result = await action()
      if (!result.ok) toast.error(result.error ?? "That didn't work. Please try again.")
      await refresh()
    })
  }

  return (
    <section
      aria-label="Who can see this lab"
      className="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-1 border-b border-border bg-card px-4 py-1 text-sm"
    >
      <div aria-live="polite" className="min-w-0 flex-1">
        {failed && <p className="text-destructive">Couldn&apos;t check who is watching. Trying again.</p>}
        {!data && !failed && <p className="text-muted-foreground">Checking who is watching.</p>}
        {data?.attachments.length === 0 && !failed && (
          <p className="text-muted-foreground">No one is watching this lab.</p>
        )}
        {data && data.attachments.length > 0 && (
          <ul className="flex flex-col gap-1">
            {data.attachments.map((a) => (
              <AttachmentRow attachment={a} key={a.id} pending={pending} run={run} />
            ))}
          </ul>
        )}
      </div>
      {data && <RecordingControls pending={pending} recording={data.recording} run={run} sessionId={sessionId} />}
    </section>
  )
}
