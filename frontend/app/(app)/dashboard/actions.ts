"use server";

import { cookies } from "next/headers";
import { revalidatePath } from "next/cache";

import { BUILD_MODE_COOKIE, BUILD_MODE_MAX_AGE_S, BUILD_MODE_ON } from "@/lib/build-mode";
import ROUTES from "@/lib/routes";

export async function setBuildModeAction(build: boolean): Promise<void> {
  const store = await cookies();
  if (build) {
    store.set(BUILD_MODE_COOKIE, BUILD_MODE_ON, { path: "/", maxAge: BUILD_MODE_MAX_AGE_S, sameSite: "lax" });
  } else {
    store.delete(BUILD_MODE_COOKIE);
  }
  revalidatePath(ROUTES.DASHBOARD);
}
