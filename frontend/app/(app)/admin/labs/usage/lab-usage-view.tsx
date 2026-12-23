import Link from "next/link"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Badge } from "@nayanjaiswal1/kit/ui/badge"
import { UserLink } from "@/components/shared/user-link"
import ROUTES from "@/lib/routes"
import type { LabUsageResponse } from "@/lib/server/lab-usage"
import { minutesMatchingTotal } from "@/lib/labs/usage-format"
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

function formatSeconds(totalSeconds: number): string {
  return formatMinutes(Math.round(totalSeconds / 60))
}

function formatMinutes(totalMinutes: number): string {
  const hours = Math.floor(totalMinutes / 60)
  const minutes = totalMinutes % 60
  if (hours === 0) return `${minutes}m`
  if (minutes === 0) return `${hours}h`
  return `${hours}h ${minutes}m`
}

function WindowSwitcher({ days, options }: { days: number; options: readonly number[] }) {
  return (
    <div className="flex items-center gap-1 rounded-md border border-border p-1">
      {options.map((opt) => (
        <Link
          className={`px-3 py-1.5 text-sm rounded-sm transition-colors duration-fast ${
            opt === days
              ? "bg-primary text-primary-foreground font-medium"
              : "text-muted-foreground hover:text-foreground"
          }`}
          href={`${ROUTES.ADMIN_LABS_USAGE}?days=${opt}`}
          key={opt}
        >
          {opt}d
        </Link>
      ))}
    </div>
  )
}

export function LabUsageView({
  days,
  windowOptions,
  usage,
  showWarmPools,
}: {
  days: number
  windowOptions: readonly number[]
  usage: LabUsageResponse
  showWarmPools: boolean
}) {
  const labMinutes = minutesMatchingTotal(
    usage.org.by_lab.map((row) => row.container_seconds),
    usage.org.total_container_seconds,
  )
  return (
    <div>
      <PageHeader
        title="Lab Compute Usage"
        description={<p className="text-muted-foreground mt-1 max-w-2xl">
            Container time billed to your org over the last {usage.window_days} days — paused
            sessions don&apos;t count, since idle-pause stops CPU billing.
          </p>}
        meta={showWarmPools && (
          <Link
            className="text-sm text-primary underline underline-offset-2 mt-2 inline-block"
            href={ROUTES.ADMIN_LABS_WARM_POOLS}
          >
            View warm pool sizing →
          </Link>
        )}>
        <WindowSwitcher days={days} options={windowOptions} />
        <Button asChild variant="outline">
          <a download href={`/api/lab-scores/export?days=${days}`}>Export scores CSV</a>
        </Button>
      </PageHeader>

      <div className="grid-stats mt-8">
        <div className="card-base p-6">
          <p className="text-sm text-muted-foreground">Total compute</p>
          <p className="text-3xl font-bold tracking-tight mt-1 tabular-nums">
            {formatSeconds(usage.org.total_container_seconds)}
          </p>
        </div>
        <div className="card-base p-6">
          <p className="text-sm text-muted-foreground">Sessions</p>
          <p className="text-3xl font-bold tracking-tight mt-1 tabular-nums">
            {usage.org.total_sessions}
          </p>
        </div>
      </div>

      <section className="mt-10">
        <h2 className="section-title">By lab</h2>
        <ResponsiveTable className="mt-4 card-base">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-muted-foreground whitespace-nowrap">
                <th className="p-4 font-medium">Lab</th>
                <th className="p-4 font-medium">Image</th>
                <th className="p-4 font-medium text-right">Sessions</th>
                <th className="p-4 font-medium text-right">Compute</th>
              </tr>
            </thead>
            <tbody>
              {usage.org.by_lab.map((row, i) => (
                <tr className="border-b border-border last:border-0 whitespace-nowrap" key={`${row.lab_id}:${row.image}`}>
                  <td className="p-4 min-w-0 max-w-64 truncate font-medium text-foreground">
                    {row.lab_id ? row.lab_title : <span className="text-muted-foreground">Deleted sessions</span>}
                  </td>
                  <td className="p-4 min-w-0 max-w-48 truncate text-muted-foreground">
                    <code className="text-xs">{row.image}</code>
                  </td>
                  <td className="p-4 text-right tabular-nums">{row.sessions}</td>
                  <td className="p-4 text-right tabular-nums font-semibold text-primary">
                    {formatMinutes(labMinutes[i])}
                  </td>
                </tr>
              ))}
              {usage.org.by_lab.length === 0 && (
                <tr className="whitespace-nowrap">
                  <td className="p-8 text-center text-muted-foreground" colSpan={4}>
                    No lab sessions in this window.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </ResponsiveTable>
      </section>

      <section className="mt-10">
        <h2 className="section-title">By course</h2>
        <ResponsiveTable className="mt-4 card-base">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-muted-foreground whitespace-nowrap">
                <th className="p-4 font-medium">Course</th>
                <th className="p-4 font-medium text-right">Students</th>
                <th className="p-4 font-medium text-right">Sessions</th>
                <th className="p-4 font-medium text-right">Compute</th>
              </tr>
            </thead>
            <tbody>
              {usage.by_course.map((row) => (
                <tr className="border-b border-border last:border-0 whitespace-nowrap" key={row.course_id}>
                  <td className="p-4 min-w-0 max-w-64 truncate font-medium text-foreground">{row.course_title}</td>
                  <td className="p-4 text-right tabular-nums">{row.student_count}</td>
                  <td className="p-4 text-right tabular-nums">{row.sessions}</td>
                  <td className="p-4 text-right tabular-nums font-semibold text-primary">
                    {formatSeconds(row.container_seconds)}
                  </td>
                </tr>
              ))}
              {usage.by_course.length === 0 && (
                <tr className="whitespace-nowrap">
                  <td className="p-8 text-center text-muted-foreground" colSpan={4}>
                    No course-linked lab sessions in this window — standalone labs aren&apos;t
                    attributed to a course.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </ResponsiveTable>
      </section>

      <section className="mt-10">
        <div className="flex-between gap-4 flex-wrap">
          <h2 className="section-title">By student</h2>
          <Badge className="badge-muted" variant="outline">Top {usage.by_student.length}</Badge>
        </div>
        <ResponsiveTable className="mt-4 card-base">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-muted-foreground whitespace-nowrap">
                <th className="p-4 font-medium">Student</th>
                <th className="p-4 font-medium text-right">Sessions</th>
                <th className="p-4 font-medium text-right">Compute</th>
              </tr>
            </thead>
            <tbody>
              {usage.by_student.map((row) => (
                <tr className="border-b border-border last:border-0 whitespace-nowrap" key={row.user_id}>
                  <td className="p-4 min-w-0 max-w-64">
                    <UserLink className="font-medium text-foreground truncate hover:underline block" userId={row.user_id}>
                      {row.name}
                    </UserLink>
                    <div className="text-xs text-muted-foreground truncate">{row.email}</div>
                  </td>
                  <td className="p-4 text-right tabular-nums">{row.sessions}</td>
                  <td className="p-4 text-right tabular-nums font-semibold text-primary">
                    {formatSeconds(row.container_seconds)}
                  </td>
                </tr>
              ))}
              {usage.by_student.length === 0 && (
                <tr className="whitespace-nowrap">
                  <td className="p-8 text-center text-muted-foreground" colSpan={3}>
                    No student lab activity in this window.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </ResponsiveTable>
      </section>
    </div>
  )
}
