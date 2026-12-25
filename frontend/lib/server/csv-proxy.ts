import "server-only";

import { NextResponse } from "next/server";
import { authHeaders, baseURL } from "@/lib/server/api";

export async function proxyCsv(path: string, filename: string, error: string): Promise<NextResponse> {
  const res = await fetch(`${baseURL()}${path}`, { headers: await authHeaders(), cache: "no-store" });
  if (!res.ok || !res.body) {
    return NextResponse.json({ error }, { status: res.status === 200 ? 502 : res.status });
  }
  return new NextResponse(res.body, {
    status: 200,
    headers: {
      "Content-Type": "text/csv; charset=utf-8",
      "Content-Disposition": res.headers.get("Content-Disposition") ?? `attachment; filename="${filename}"`,
      "Cache-Control": "no-store",
    },
  });
}
