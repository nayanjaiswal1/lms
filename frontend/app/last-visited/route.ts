import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { LAST_PAGE_COOKIE, SIGNED_IN_REDIRECT_PATHS } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { safeNextPath } from "@/lib/utils";

function resumable(path: string | null | undefined): string | null {
  const safe = safeNextPath(path);
  return safe && !SIGNED_IN_REDIRECT_PATHS.has(new URL(safe, "http://internal.invalid").pathname) ? safe : null;
}

export async function GET(): Promise<never> {
  const cookieValue = (await cookies()).get(LAST_PAGE_COOKIE)?.value;
  const last = resumable(cookieValue) ?? resumable((await getCurrentUser().catch(() => null))?.last_page);
  redirect(last ?? ROUTES.DASHBOARD);
}
