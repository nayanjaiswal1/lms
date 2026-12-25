"use client"

import { useTransition } from "react"
import { useRouter } from "next/navigation"
import { Eye } from "lucide-react"
import { toast } from "sonner"
import type { Page } from "@nayanjaiswal1/kit/lib/pagination"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state"
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table"
import type { WatchableSession } from "@/lib/labs/sharing"
import { loadWatchableSessionsAction, requestAttachmentAction } from "@/lib/labs/sharing-actions"
import ROUTES from "@/lib/routes"
import { formatDateTime } from "@/lib/tickets/format"
import { useInfinitePage } from "@/lib/use-infinite-page"

interface WatchableSessionsProps {
  initial: Page<WatchableSession>
}

function actionLabel(status: WatchableSession["attach_status"]): string {
  if (status === "active") return "Watch"
  return status === "requested" ? "Waiting" : "Ask to watch"
}

export function WatchableSessions({ initial }: WatchableSessionsProps) {
  const router = useRouter()
  const [pending, startTransition] = useTransition()
  const { items, hasMore, loading, fetchNext } = useInfinitePage(initial, loadWatchableSessionsAction)

  function open(session: WatchableSession) {
    if (session.attachment_id) {
      router.push(ROUTES.mentorLabWatch(session.attachment_id))
      return
    }
    startTransition(async () => {
      const result = await requestAttachmentAction(session.session_id)
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't send the request.")
        return
      }
      router.push(ROUTES.mentorLabWatch(result.data.id))
    })
  }

  if (items.length === 0) {
    return (
      <EmptyState icon={<Eye />} title="No labs are running">
        Labs show here while a learner you mentor or teach has one open.
      </EmptyState>
    )
  }

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-border text-start text-xs text-muted-foreground">
              <th className="pb-2 font-medium">Learner</th>
              <th className="pb-2 font-medium">Lab</th>
              <th className="pb-2 font-medium">Started</th>
              <th className="pb-2 font-medium">Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {items.map((s) => (
              <tr key={s.session_id}>
                <td className="py-3 pe-4">{s.learner_name}</td>
                <td className="py-3 pe-4">{s.lab_title}</td>
                <td className="py-3 pe-4">{formatDateTime(s.started_at)}</td>
                <td className="py-3 pe-4">
                  <Button className="min-h-11" disabled={pending} size="sm" variant="outline" onClick={() => open(s)}>
                    {actionLabel(s.attach_status)}
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      {hasMore && (
        <Button className="min-h-11" disabled={loading} variant="outline" onClick={fetchNext}>
          Load more
        </Button>
      )}
    </>
  )
}
