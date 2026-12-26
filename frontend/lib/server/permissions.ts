import "server-only"
import { redirect } from "next/navigation"
import { BackendUnavailableError } from "@/lib/server/api"
import { getBootstrap } from "@/lib/server/bootstrap"
import ROUTES from "@/lib/routes"

export async function getMyPermissions(): Promise<string[]> {
  const { permissions, unavailable } = await getBootstrap()
  if (unavailable) throw new BackendUnavailableError("permissions unavailable")
  return permissions?.permissions ?? []
}

export function permissionDenied(): never {
  redirect(`${ROUTES.UNAVAILABLE}?reason=permission`)
}

export async function requireAnyPermission(codes: readonly string[]): Promise<void> {
  const held = await getMyPermissions()
  if (!codes.some((c) => held.includes(c))) permissionDenied()
}
