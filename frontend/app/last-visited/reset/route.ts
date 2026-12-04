import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { LAST_PAGE_COOKIE, LAST_PAGE_SYNC_COOKIE } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import { apiAction } from "@/lib/server/api";

export async function GET(): Promise<never> {
  const jar = await cookies();
  jar.delete(LAST_PAGE_COOKIE);
  jar.delete(LAST_PAGE_SYNC_COOKIE);
  await apiAction("PATCH", "/api/profile/me", { last_page: ROUTES.DASHBOARD });
  redirect(ROUTES.HOME);
}
