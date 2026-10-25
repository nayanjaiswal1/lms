import type { ReactNode } from "react";
import { getCurrentUser } from "@/lib/server/auth";

interface ViewerSwitchProps {
  /** Rendered for a signed-out visitor; it must do its own access check (public item, or redirect to /login). */
  anonymous: ReactNode;
  /** Rendered for a signed-in user. */
  member: ReactNode;
}

/** One body for a signed-out visitor, another for a signed-in user, at the same URL. Only the chosen one renders. */
export async function ViewerSwitch({ anonymous, member }: ViewerSwitchProps) {
  return (await getCurrentUser()) ? member : anonymous;
}
