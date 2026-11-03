import { getCurrentUser } from "@/lib/server/auth";
import { AdaptiveShell } from "@/components/layout/adaptive-shell";
import { Suspense } from "react";
import { RecapOptInGate } from "@/components/layout/recap-opt-in-gate";
import { DeviceTimezoneSync } from "@/components/layout/device-timezone-sync";
import { AccountSyncGuard } from "@/components/layout/account-sync-guard";
import { AnonProgressMigrator } from "@/components/courses/anon-progress-migrator";

export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const user = await getCurrentUser();
  return (
    <>
      {user && <AccountSyncGuard userId={user.id} />}
      <AnonProgressMigrator user={user} />
      <DeviceTimezoneSync user={user} />
      <Suspense>
        <RecapOptInGate user={user} />
      </Suspense>
      <AdaptiveShell user={user}>{children}</AdaptiveShell>
    </>
  );
}
