import "server-only";
import { BackendUnavailableError } from "@/lib/server/api";
import { getBootstrap } from "@/lib/server/bootstrap";
import { isPlatformOwner, isPlatformStaff, type PlatformRole } from "@/lib/platform";
import { notFound, redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

export interface AuthUser {
  id: string;
  name: string;
  email: string;
  avatar_url: string;
  platform_role: PlatformRole;
  default_landing_page: string | null;
  last_page: string | null;
  timezone: string | null;
}

export interface AuthMeResponse {
  user: AuthUser;
  orgs: { id: string; slug: string; name: string; role: string; status: string }[];
  onboarding_completed: boolean;
  /** Present while a platform owner is viewing this account read-only. */
  view_as?: { reason: string; expires_at: string };
}

export async function getAuthMe(): Promise<AuthMeResponse | null> {
  const boot = await getBootstrap();
  // Rethrow so pages hit error.tsx; returning null here would send a logged-in
  // user to /login (callers treat null as logged out) whenever the backend restarts.
  if (boot.unavailable) throw new BackendUnavailableError("GET /api/me");
  return boot.me ?? null;
}

export async function getCurrentUser(): Promise<AuthUser | null> {
  const me = await getAuthMe();
  return me?.user ?? null;
}

/** Page guard for the platform console: staff (or owner) only; anyone else goes to the dashboard. */
export async function requirePlatformStaff(): Promise<AuthUser> {
  const user = await getCurrentUser();
  if (!user || !isPlatformStaff(user)) redirect(ROUTES.DASHBOARD);
  return user;
}

/** Page guard for owner-only console pages: staff get a 404 so the page's existence stays unknown. */
export async function requirePlatformOwner(): Promise<AuthUser> {
  const user = await requirePlatformStaff();
  if (!isPlatformOwner(user)) notFound();
  return user;
}

export async function isCurrentUserPlatformOwner(): Promise<boolean> {
  return isPlatformOwner(await getCurrentUser());
}
