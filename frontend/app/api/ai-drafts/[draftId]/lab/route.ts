import { NextResponse } from "next/server";
import { authHeaders, baseURL } from "@/lib/server/api";

export const dynamic = "force-dynamic";

export async function GET(_: Request, { params }: { params: Promise<{ draftId: string }> }) {
  const { draftId } = await params;
  const res = await fetch(`${baseURL()}/api/ai-drafts/${encodeURIComponent(draftId)}/lab.zip`, {
    headers: await authHeaders(),
    cache: "no-store",
  });
  if (!res.ok || !res.body) {
    return NextResponse.json({ error: "Could not download the lab." }, { status: res.ok ? 502 : res.status });
  }
  return new NextResponse(res.body, {
    headers: {
      "Content-Type": "application/zip",
      "Content-Disposition": 'attachment; filename="lab-draft.zip"',
      "Cache-Control": "no-store",
    },
  });
}
