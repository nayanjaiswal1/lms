import { notFound } from "next/navigation"
import { getMyPermissions } from "@/lib/server/permissions"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import { getLabUsage } from "@/lib/server/lab-usage"
import { getCurrentUser } from "@/lib/server/auth"
import { isPlatformStaff } from "@/lib/platform"
import { LabUsageView } from "./lab-usage-view"

interface SearchParams {
  days?: string
}

const WINDOW_OPTIONS = [7, 30, 90] as const
const DEFAULT_DAYS = 30

export const metadata = { title: "Lab usage" }

export default async function LabUsagePage({
  searchParams,
}: {
  searchParams: Promise<SearchParams>
}) {
  const myPerms = await getMyPermissions()
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG)) {
    notFound()
  }

  const sp = await searchParams
  const parsedDays = Number(sp.days)
  const days = WINDOW_OPTIONS.includes(parsedDays as (typeof WINDOW_OPTIONS)[number])
    ? parsedDays
    : DEFAULT_DAYS

  const [usage, user] = await Promise.all([getLabUsage(days), getCurrentUser()])

  return (
    <div className="page-container">
      <LabUsageView days={days} showWarmPools={isPlatformStaff(user)} usage={usage} windowOptions={WINDOW_OPTIONS} />
    </div>
  )
}
