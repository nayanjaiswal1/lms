import { getAuthMe } from "@/lib/server/auth";
import { SuspendedOrgNotice } from "@/components/layout/suspended-org-notice";
import { isOrgBlocked } from "@/lib/platform-orgs";
import { AdaptiveShell } from "@/components/layout/adaptive-shell";
import { Suspense } from "react";
import { RecapOptInGate } from "@/components/layout/recap-opt-in-gate";
import { DeviceTimezoneSync } from "@/components/layout/device-timezone-sync";
import { ViewAsBanner } from "@/components/layout/view-as-banner";
import { AccountSyncGuard } from "@/components/layout/account-sync-guard";
import { AnonProgressMigrator } from "@/components/courses/anon-progress-migrator";

export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const me = await getAuthMe();
  const user = me?.user ?? null;
  // Every org the user belongs to is suspended or deleted: say so instead of
  // letting each page fail on the backend's 403. Users with another usable org
  // (or none, like solo learners) keep the app.
  const blocked = me?.orgs.find((o) => isOrgBlocked(o.status));
  if (blocked && me?.orgs.every((o) => isOrgBlocked(o.status))) {
    return <SuspendedOrgNotice orgName={blocked.name} status={blocked.status} />;
  }
  return (
    <>
      {user && me?.view_as && (
        <ViewAsBanner
          email={user.email}
          expiresAt={me.view_as.expires_at}
          name={user.name}
          reason={me.view_as.reason}
          userId={user.id}
        />
      )}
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
