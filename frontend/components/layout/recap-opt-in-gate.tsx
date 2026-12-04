import { apiAction } from "@/lib/server/api";
import type { AuthUser } from "@/lib/server/auth";
import { RecapOptInDialog } from "@/components/layout/recap-opt-in-dialog";

interface RecapOptInGateProps {
  user: AuthUser | null;
}

export async function RecapOptInGate({ user }: RecapOptInGateProps) {
  if (!user) return null;
  const result = await apiAction<{ ask_nightly: boolean; ask_weekly: boolean }>("GET", "/api/me/recap-prompt");
  const ask = result.data;
  return ask && (ask.ask_nightly || ask.ask_weekly) ? (
    <RecapOptInDialog askNightly={ask.ask_nightly} askWeekly={ask.ask_weekly} />
  ) : null;
}
