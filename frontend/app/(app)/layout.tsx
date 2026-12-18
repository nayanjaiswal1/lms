import { getAuthMe } from "@/lib/server/auth";
import { SuspendedOrgNotice } from "@/components/layout/suspended-org-notice";
import { isOrgBlocked } from "@/lib/platform-orgs";
import { AdaptiveShell } from "@/components/layout/adaptive-shell";
import { Suspense } from "react";
import { RecapOptInGate } from "@/components/layout/recap-opt-in-gate";
import { DeviceTimezoneSync } from "@/components/layout/device-timezone-sync";
import { TimezoneMismatchNotice } from "@/components/layout/timezone-mismatch-notice";
import { ViewAsBanner } from "@/components/layout/view-as-banner";
import { AccountSyncGuard } from "@/components/layout/account-sync-guard";
import { ShortcutHelp } from "@/components/layout/shortcut-help";
import { AnonProgressMigrator } from "@/components/courses/anon-progress-migrator";

export default async function AppLayout({ children, modal }: { children: React.ReactNode; modal: React.ReactNode }) {
  const me = await getAuthMe();
  const user = me?.user ?? null;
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
      {user?.timezone && <TimezoneMismatchNotice savedTimezone={user.timezone} />}
      <Suspense>
        <RecapOptInGate user={user} />
      </Suspense>
      <AdaptiveShell user={user}>{children}</AdaptiveShell>
      {modal}
      <ShortcutHelp />
    </>
  );
}
