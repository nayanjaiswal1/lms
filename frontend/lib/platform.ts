export type PlatformRole = "user" | "platform_admin" | "super_admin";

export const PLATFORM_ROLE_LABEL: Record<PlatformRole, string> = {
  user: "User",
  platform_admin: "Platform staff",
  super_admin: "Platform owner",
};

interface WithPlatformRole {
  platform_role?: string | null;
}

export function isPlatformStaff(user: WithPlatformRole | null | undefined): boolean {
  return user?.platform_role === "platform_admin" || user?.platform_role === "super_admin";
}

export function isPlatformOwner(user: WithPlatformRole | null | undefined): boolean {
  return user?.platform_role === "super_admin";
}
