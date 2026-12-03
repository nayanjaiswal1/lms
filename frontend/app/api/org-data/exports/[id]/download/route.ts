// GET /api/org-data/exports/<id>/download — the org's export zip. The browser
// cannot reach the Go API with the session itself, so this forwards the cookie
// and streams the zip through. Owner permission, tenant scope, expiry and the
// audit entry are all enforced by the backend.

import { type NextRequest, NextResponse } from "next/server";
import { baseURL, authHeaders } from "@/lib/server/api";

export const dynamic = "force-dynamic";

export async function GET(_req: NextRequest, ctx: { params: Promise<{ id: string }> }) {
  const { id } = await ctx.params;
  const res = await fetch(`${baseURL()}/api/org/data/exports/${encodeURIComponent(id)}/download`, {
    headers: await authHeaders(),
    cache: "no-store",
  });
  if (!res.ok || !res.body) {
    return NextResponse.json({ error: "This export is not available. It may have expired." }, { status: res.status === 200 ? 502 : res.status });
  }
  return new NextResponse(res.body, {
    status: 200,
    headers: {
      "Content-Type": "application/zip",
      "Content-Disposition": res.headers.get("Content-Disposition") ?? 'attachment; filename="org-export.zip"',
      "Cache-Control": "no-store",
    },
  });
}
