import type { Metadata } from "next"
import { LabWatch } from "@/components/labs/sharing/lab-watch"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import type { LabAttachment } from "@/lib/labs/sharing"
import { apiGet } from "@/lib/server/api"
import { requireAnyPermission } from "@/lib/server/permissions"

export const metadata: Metadata = { title: "Watch a lab", robots: { index: false, follow: false } }

interface PageProps {
  params: Promise<{ attachmentId: string }>
}

export default async function WatchLabPage({ params }: PageProps) {
  await requireAnyPermission([PERMISSIONS.LABS.ATTACH])
  const { attachmentId } = await params
  const attachment = await apiGet<LabAttachment>(`/api/labs/attachments/${encodeURIComponent(attachmentId)}`)
  return (
    <div className="page-container space-y-6">
      <LabWatch initial={attachment} />
    </div>
  )
}
