"use client"

import { useTransition } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { Eye, Hourglass } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state"
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header"
import { WatchTerminal } from "@/components/labs/sharing/watch-terminal"
import { useLiveResource } from "@/hooks/use-live-resource"
import type { LabAttachment } from "@/lib/labs/sharing"
import { leaveAttachmentAction } from "@/lib/labs/sharing-actions"
import ROUTES from "@/lib/routes"

interface LabWatchProps {
  initial: LabAttachment
}

const CLOSED_TITLE = {
  declined: "The learner declined",
  expired: "The request ran out",
  ended: "Watching has ended",
} as const

export function LabWatch({ initial }: LabWatchProps) {
  const router = useRouter()
  const [leaving, startLeave] = useTransition()
  const { data, refresh } = useLiveResource<LabAttachment>(`/labs/attachments/${initial.id}`, initial.session_id, initial)
  const attachment = data ?? initial
  const { status, learner_name } = attachment

  function leave() {
    startLeave(async () => {
      const result = await leaveAttachmentAction(attachment.id)
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't stop watching.")
        await refresh()
        return
      }
      router.push(ROUTES.MENTOR_LABS)
    })
  }

  const open = status === "requested" || status === "active"

  return (
    <>
      <PageHeader description={attachment.lab_title} title={`${learner_name}'s lab`}>
        {open && (
          <Button className="min-h-11" disabled={leaving} variant="outline" onClick={leave}>
            {status === "active" ? "Stop watching" : "Cancel request"}
          </Button>
        )}
      </PageHeader>
      {status === "active" && (
        <WatchTerminal attachmentId={attachment.id} learnerName={learner_name} onEnded={() => void refresh()} />
      )}
      {status === "requested" && (
        <EmptyState icon={<Hourglass />} title={`Waiting for ${learner_name}`}>
          They see your request in their lab. It runs out after 5 minutes.
        </EmptyState>
      )}
      {(status === "declined" || status === "expired" || status === "ended") && (
        <EmptyState
          action={
            <Button asChild className="min-h-11">
              <Link href={ROUTES.MENTOR_LABS}>Back to learner labs</Link>
            </Button>
          }
          icon={<Eye />}
          title={CLOSED_TITLE[status]}
        />
      )}
    </>
  )
}
