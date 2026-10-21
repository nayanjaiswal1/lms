// /api/whatnow/* — generic forwarder to the Go backend's What Now? domain.
// Auth/CSRF are enforced by the backend's own middleware; this route only
// forwards the session cookie and CSRF header. Because it copies the CSRF
// cookie into the header itself, it must also refuse cross-site writes and
// path segments that could escape /api/whatnow.

import { type NextRequest, NextResponse } from "next/server";
import { baseURL, authHeaders } from "@/lib/server/api";

export const dynamic = "force-dynamic";

type Ctx = { params: Promise<{ path: string[] }> };

const SEGMENT = /^[A-Za-z0-9_-]+$/;

function forbidden(message: string, status: number) {
  return NextResponse.json({ error: message }, { status });
}

/** Writes must come from this site's own pages: Sec-Fetch-Site same-origin/none, or
 *  (for clients that omit it) an Origin whose host is this request's host. */
function isSameOriginWrite(req: NextRequest): boolean {
  const site = req.headers.get("sec-fetch-site");
  if (site) return site === "same-origin" || site === "none";
  const origin = req.headers.get("origin");
  if (!origin) return false;
  const host = req.headers.get("x-forwarded-host") ?? req.headers.get("host");
  try {
    return host !== null && new URL(origin).host === host;
  } catch {
    return false;
  }
}

async function forward(req: NextRequest, ctx: Ctx, method: string) {
  const { path } = await ctx.params;
  if (!path.every((segment) => SEGMENT.test(segment))) return forbidden("Not found.", 404);
  if (method !== "GET" && !isSameOriginWrite(req)) return forbidden("Cross-site request refused.", 403);
  const url = `${baseURL()}/api/whatnow/${path.join("/")}${req.nextUrl.search}`;
  const hasBody = method === "POST" || method === "PATCH" || method === "PUT";
  const res = await fetch(url, {
    method,
    headers: await authHeaders(),
    body: hasBody ? await req.text() : undefined,
    cache: "no-store",
  });
  return new NextResponse(await res.text(), {
    status: res.status,
    headers: { "Content-Type": "application/json" },
  });
}

export const GET = (req: NextRequest, ctx: Ctx) => forward(req, ctx, "GET");
export const POST = (req: NextRequest, ctx: Ctx) => forward(req, ctx, "POST");
export const PATCH = (req: NextRequest, ctx: Ctx) => forward(req, ctx, "PATCH");
export const PUT = (req: NextRequest, ctx: Ctx) => forward(req, ctx, "PUT");
