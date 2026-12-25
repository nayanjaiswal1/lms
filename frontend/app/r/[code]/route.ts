import { NextResponse } from "next/server";
import { baseURL, clientIpHeaders } from "@/lib/server/api";
import { REFERRAL_COOKIE } from "@/lib/billing/referral-cookie";
import ROUTES from "@/lib/routes";

export const dynamic = "force-dynamic";

const SECONDS_PER_DAY = 86_400;

export async function GET(request: Request, { params }: { params: Promise<{ code: string }> }) {
  const { code } = await params;
  const response = new NextResponse(null, { status: 307, headers: { Location: ROUTES.COURSES, "Cache-Control": "no-store" } });
  const alreadyReferred = request.headers.get("cookie")?.includes(`${REFERRAL_COOKIE}=`);
  const click = await fetch(`${baseURL()}/api/public/referrals/${encodeURIComponent(code)}/click`, {
    method: "POST",
    headers: { ...(await clientIpHeaders()), "Content-Type": "application/json", "User-Agent": request.headers.get("user-agent") ?? "" },
    cache: "no-store",
  }).catch(() => null);
  if (!click?.ok || alreadyReferred) return response;
  const { cookie_days } = (await click.json()) as { cookie_days: number };
  response.cookies.set(REFERRAL_COOKIE, code.toUpperCase(), {
    httpOnly: true,
    secure: process.env.NODE_ENV === "production",
    sameSite: "lax",
    path: "/",
    maxAge: cookie_days * SECONDS_PER_DAY,
  });
  return response;
}
