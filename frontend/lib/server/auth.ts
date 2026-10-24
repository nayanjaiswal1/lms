import "server-only";
import { BackendUnavailableError } from "@/lib/server/api";
import { getBootstrap } from "@/lib/server/bootstrap";

export interface AuthUser {
  id: string;
  name: string;
  email: string;
  avatar_url: string;
  platform_role: "super_admin" | "user";
  default_landing_page: string | null;
  last_page: string | null;
}

export interface AuthMeResponse {
  user: AuthUser;
  orgs: { id: string; slug: string; name: string; role: string }[];
  onboarding_completed: boolean;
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
