import type { ReactNode } from "react";
import { getCurrentUser } from "@/lib/server/auth";

interface ViewerSwitchProps {
  anonymous: ReactNode;
  member: ReactNode;
}

export async function ViewerSwitch({ anonymous, member }: ViewerSwitchProps) {
  return (await getCurrentUser()) ? member : anonymous;
}
