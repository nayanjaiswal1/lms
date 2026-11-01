import { apiAction } from "@/lib/server/api";
import type { AuthUser } from "@/lib/server/auth";
import { RecapOptInDialog } from "@/components/layout/recap-opt-in-dialog";

interface RecapOptInGateProps {
  user: AuthUser | null;
}

// Asks a student which recap emails they want once they have enrolled in
// something. The backend decides what is still unanswered (and whether the org
// offers the nightly recap), so this only renders what it returns. A failed
// check means no prompt, never a broken page.
export async function RecapOptInGate({ user }: RecapOptInGateProps) {
  if (!user) return null;
  const result = await apiAction<{ ask_nightly: boolean; ask_weekly: boolean }>("GET", "/api/me/recap-prompt");
  const ask = result.data;
  return ask && (ask.ask_nightly || ask.ask_weekly) ? (
    <RecapOptInDialog askNightly={ask.ask_nightly} askWeekly={ask.ask_weekly} />
  ) : null;
}
