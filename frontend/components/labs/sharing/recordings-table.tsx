"use client"

import Link from "next/link"
import { Film } from "lucide-react"
import type { Page } from "@nayanjaiswal1/kit/lib/pagination"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state"
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table"
import { DeleteRecordingButton } from "@/components/labs/sharing/delete-recording-button"
import { formatClock } from "@/lib/labs/replay"
import type { LabRecording } from "@/lib/labs/sharing"
import { loadLearnerRecordingsAction, loadMyRecordingsAction } from "@/lib/labs/sharing-actions"
import ROUTES from "@/lib/routes"
import { formatDate, formatDateTime } from "@/lib/tickets/format"
import { useInfinitePage } from "@/lib/use-infinite-page"

interface RecordingsTableProps {
  initial: Page<LabRecording>
  owner: "me" | "learners"
}

export function RecordingsTable({ initial, owner }: RecordingsTableProps) {
  const mine = owner === "me"
  const { items, hasMore, loading, fetchNext } = useInfinitePage(
    initial,
    mine ? loadMyRecordingsAction : loadLearnerRecordingsAction,
  )

  if (items.length === 0) {
    return (
      <EmptyState icon={<Film />} title="No recordings">
        {mine
          ? "Turn on recording inside a lab to keep a replay of its terminal."
          : "A recording shows here when a learner you mentor or teach records a lab."}
      </EmptyState>
    )
  }

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b border-border text-start text-xs text-muted-foreground">
              <th className="pb-2 font-medium">Lab</th>
              {!mine && <th className="pb-2 font-medium">Learner</th>}
              <th className="pb-2 font-medium">Recorded</th>
              <th className="pb-2 font-medium">Length</th>
              <th className="pb-2 font-medium">Deleted on</th>
              <th className="pb-2 font-medium">Action</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {items.map((r) => (
              <tr key={r.id}>
                <td className="py-3 pe-4">{r.lab_title}</td>
                {!mine && <td className="py-3 pe-4">{r.learner_name}</td>}
                <td className="py-3 pe-4">{formatDateTime(r.created_at)}</td>
                <td className="py-3 pe-4">{r.status === "ready" ? formatClock(r.duration_ms) : "Ready after the lab ends"}</td>
                <td className="py-3 pe-4">{formatDate(r.deletes_at)}</td>
                <td className="py-3 pe-4">
                  <div className="flex gap-2">
                    {r.status === "ready" && (
                      <Button asChild className="min-h-11" size="sm" variant="outline">
                        <Link href={ROUTES.labRecording(r.id)}>Replay</Link>
                      </Button>
                    )}
                    {r.mine && <DeleteRecordingButton id={r.id} labTitle={r.lab_title} />}
                  </div>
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
