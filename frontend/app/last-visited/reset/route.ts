import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { LAST_PAGE_COOKIE, LAST_PAGE_SYNC_COOKIE } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import { apiAction } from "@/lib/server/api";

// Target of the "Back to home" button on error pages. The proxy records a page
// before it renders, so a 404/403 page can become the "last visited" landing.
// Forget it here (this browser's cookie and the synced copy for other devices)
// so the next landing falls back to the dashboard instead of the same error.
export async function GET(): Promise<never> {
  const jar = await cookies();
  jar.delete(LAST_PAGE_COOKIE);
  jar.delete(LAST_PAGE_SYNC_COOKIE);
  // Best effort: the cookie is already cleared; a failed sync only matters on another device.
  await apiAction("PATCH", "/api/profile/me", { last_page: ROUTES.DASHBOARD });
  redirect(ROUTES.HOME);
}
