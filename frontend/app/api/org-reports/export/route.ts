// GET /api/org-reports/export — the learner report as a CSV download. The
// browser cannot reach the Go API with the session itself, so this forwards the
// cookie and streams the backend's CSV through. Permission, rate limit and
// tenant scope are all enforced by the backend; only known filters are passed.

import { type NextRequest, NextResponse } from "next/server";
import { baseURL, authHeaders } from "@/lib/server/api";
import { reportQuery } from "@/lib/orgs/reports";

export const dynamic = "force-dynamic";

export async function GET(req: NextRequest) {
  const p = req.nextUrl.searchParams;
  const query = reportQuery({
    group_id: p.get("group_id") ?? undefined,
    course_id: p.get("course_id") ?? undefined,
    from: p.get("from") ?? undefined,
    to: p.get("to") ?? undefined,
  });
  const res = await fetch(`${baseURL()}/api/org/reports/learners/export.csv${query}`, {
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
