import "server-only"
import { redirect } from "next/navigation"
import { getBootstrap } from "@/lib/server/bootstrap"
import ROUTES from "@/lib/routes"

export async function getMyPermissions(): Promise<string[]> {
  return (await getBootstrap()).permissions?.permissions ?? []
}

export async function requireAnyPermission(codes: readonly string[]): Promise<void> {
  const held = await getMyPermissions()
  if (!codes.some((c) => held.includes(c))) redirect(`${ROUTES.UNAVAILABLE}?reason=permission`)
}
