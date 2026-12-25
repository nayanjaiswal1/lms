import type { NextRequest } from "next/server";
import { proxyCsv } from "@/lib/server/csv-proxy";
import { reportQuery, skillMonths, trendDays } from "@/lib/orgs/reports";

export const dynamic = "force-dynamic";

export async function GET(req: NextRequest) {
  const p = req.nextUrl.searchParams;
  const query = reportQuery({
    group_id: p.get("group_id") ?? undefined,
    course_id: p.get("course_id") ?? undefined,
    from: p.get("from") ?? undefined,
    to: p.get("to") ?? undefined,
  });
  const skills = reportQuery({
    months: String(skillMonths(p.get("months"))),
    group_id: p.get("group_id") ?? undefined,
    user_id: p.get("user_id") ?? undefined,
  });
  const kind = p.get("kind");
  let target = `/api/org/reports/learners/export.csv${query}`;
  if (kind === "revenue") target = `/api/org/reports/revenue/export.csv?days=${trendDays(p.get("days") ?? undefined)}`;
  if (kind === "skills") target = `/api/org/reports/skills/export.csv${skills}`;
  return proxyCsv(target, "learner-report.csv", "Could not export the report.");
}
