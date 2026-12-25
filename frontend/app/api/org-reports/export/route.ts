import { type NextRequest, NextResponse } from "next/server";
import { baseURL, authHeaders } from "@/lib/server/api";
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
  const res = await fetch(`${baseURL()}${target}`, {
    headers: await authHeaders(),
    cache: "no-store",
  });
  if (!res.ok || !res.body) {
    return NextResponse.json({ error: "Could not export the report." }, { status: res.status === 200 ? 502 : res.status });
  }
  return new NextResponse(res.body, {
    status: 200,
    headers: {
      "Content-Type": "text/csv; charset=utf-8",
      "Content-Disposition": res.headers.get("Content-Disposition") ?? 'attachment; filename="learner-report.csv"',
      "Cache-Control": "no-store",
    },
  });
}
