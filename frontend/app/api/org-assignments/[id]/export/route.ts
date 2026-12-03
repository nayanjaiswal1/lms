// GET /api/org-assignments/:id/export — one assignment's completion report as a CSV download. The browser
// cannot reach the Go API with the session itself, so this forwards the cookie and streams the CSV through.
// Permission, rate limit and tenant scope are all enforced by the backend.

import { NextResponse } from "next/server";
import { baseURL, authHeaders } from "@/lib/server/api";

export const dynamic = "force-dynamic";

export async function GET(_req: Request, { params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const res = await fetch(`${baseURL()}/api/org/assignments/${encodeURIComponent(id)}/export.csv`, {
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
      "Content-Disposition": res.headers.get("Content-Disposition") ?? 'attachment; filename="assignment.csv"',
      "Cache-Control": "no-store",
    },
  });
}
