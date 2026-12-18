"use server";

import { apiAction } from "@/lib/server/api";

export async function saveWishlistAction(changes: Partial<Record<string, boolean>>): Promise<{ ok: boolean; error?: string }> {
  const result = await apiAction("PUT", "/api/wishlist", { changes });
  return { ok: Boolean(result.ok), error: result.error };
}
