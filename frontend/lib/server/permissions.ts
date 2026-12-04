import "server-only"
import { notFound } from "next/navigation"
import { getBootstrap } from "@/lib/server/bootstrap"

export async function getMyPermissions(): Promise<string[]> {
  return (await getBootstrap()).permissions?.permissions ?? []
}

export async function requireAnyPermission(codes: readonly string[]): Promise<void> {
  const held = await getMyPermissions()
  if (!codes.some((c) => held.includes(c))) notFound()
}
