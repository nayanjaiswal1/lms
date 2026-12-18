import { type NextRequest, NextResponse } from "next/server";
import { baseURL, authHeaders } from "@/lib/server/api";

export const dynamic = "force-dynamic";

export async function GET(req: NextRequest) {
  const days = req.nextUrl.searchParams.get("days");
  const query = days ? `?days=${encodeURIComponent(days)}` : "";
  const res = await fetch(`${baseURL()}/api/admin/labs/scores/export.csv${query}`, {
    headers: await authHeaders(),
    cache: "no-store",
  });
  if (!res.ok || !res.body) {
    return NextResponse.json({ error: "Could not export lab scores." }, { status: res.status === 200 ? 502 : res.status });
  }
  return new NextResponse(res.body, {
    status: 200,
    headers: {
      "Content-Type": "text/csv; charset=utf-8",
      "Content-Disposition": res.headers.get("Content-Disposition") ?? 'attachment; filename="lab-scores.csv"',
      "Cache-Control": "no-store",
    },
  });
}
