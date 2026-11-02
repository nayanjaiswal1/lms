"use client";

import { useEffect, useRef } from "react";
import { savePreferencesAction } from "@/app/(app)/settings/preferences/actions";
import type { AuthUser } from "@/lib/server/auth";

interface DeviceTimezoneSyncProps {
  user: AuthUser | null;
}

// Mounted once in the authenticated app shell (app/(app)/layout.tsx). Accounts
// with no saved time zone (created before onboarding captured it, or skipped
// it) get the device's zone, so local-hour features such as the nightly digest
// fire at the student's evening rather than at UTC. Never overwrites a zone the
// student chose. Same documented no-useEffect exception as AnonProgressMigrator:
// it reads a browser API once and syncs it to the server.
export function DeviceTimezoneSync({ user }: DeviceTimezoneSyncProps) {
  const ranRef = useRef(false);

  useEffect(() => {
    if (!user || user.timezone || ranRef.current) return;
    ranRef.current = true;
    const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
    if (timezone) void savePreferencesAction({ timezone });
  }, [user]);

  return null;
}
