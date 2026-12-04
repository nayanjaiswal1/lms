import { cookies } from "next/headers";
import { type NextRequest, NextResponse } from "next/server";
import { forwardSetCookies } from "@/lib/server/set-cookie";
import { resolveLegalGateRedirect } from "@/lib/server/legal";
import { baseURL } from "@/lib/server/api";
import { authFetchWithCookies } from "@/lib/server/auth-fetch";
import { startMfaStep } from "@/lib/server/mfa-challenge";
import ROUTES from "@/lib/routes";

const OAUTH_NONCE_COOKIE = "oauth_nonce";

export async function GET(req: NextRequest) {
  const token = req.nextUrl.searchParams.get("token");

  const appUrl = process.env.NEXT_PUBLIC_APP_URL ?? req.url;
  const loginUrl = new URL(ROUTES.LOGIN, appUrl);

  const nonce = req.cookies.get(OAUTH_NONCE_COOKIE)?.value;
  (await cookies()).delete(OAUTH_NONCE_COOKIE);

  if (!token || !nonce) {
    loginUrl.searchParams.set("error", "missing_token");
    return NextResponse.redirect(loginUrl);
  }

  let apiUrl: string;
  try {
    apiUrl = baseURL();
  } catch {
    loginUrl.searchParams.set("error", "config");
    return NextResponse.redirect(loginUrl);
  }

  let res: Response;
  let body: unknown;
  try {
    const forwarded = req.headers.get("x-forwarded-for");
    const result = await authFetchWithCookies(
      "/api/auth/social/exchange",
      { token, nonce },
      forwarded ? { headers: { "X-Forwarded-For": forwarded } } : undefined,
    );
    res = result.response;
    body = result.body;
  } catch {
    loginUrl.searchParams.set("error", "network");
    return NextResponse.redirect(loginUrl);
  }

  if (!res.ok) {
    loginUrl.searchParams.set("error", "exchange_failed");
    return NextResponse.redirect(loginUrl);
  }

  const mfaStep = await startMfaStep(body);
  if (mfaStep) return NextResponse.redirect(new URL(mfaStep, appUrl));

  await forwardSetCookies(res.headers);

  const legalRedirect = await resolveLegalGateRedirect(apiUrl, res.headers);
  if (legalRedirect) {
    return NextResponse.redirect(new URL(legalRedirect, appUrl));
  }

  const data =
    body && typeof body === "object"
      ? (body as Record<string, unknown>).data
      : undefined;

  const onboardingCompleted =
    data && typeof data === "object"
      ? (data as Record<string, unknown>).onboarding_completed
      : undefined;

  const redirectTo =
    onboardingCompleted === false ? ROUTES.ONBOARDING : ROUTES.DASHBOARD;

  return NextResponse.redirect(new URL(redirectTo, appUrl));
}
