"use client";

import { useEffect, useRef } from "react";
import { savePreferencesAction } from "@/app/(app)/settings/preferences/actions";
import type { AuthUser } from "@/lib/server/auth";

interface DeviceTimezoneSyncProps {
  user: AuthUser | null;
}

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
