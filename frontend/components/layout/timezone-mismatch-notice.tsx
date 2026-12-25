"use client";

import { useState, useSyncExternalStore, useTransition } from "react";
import { Clock } from "lucide-react";
import { toast } from "sonner";

import { savePreferencesAction } from "@/app/(app)/settings/preferences/actions";
import { shouldOfferDeviceTimezone } from "@/lib/timezone-offer";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useI18n } from "@/lib/i18n/context";

const DISMISS_KEY = "mf:timezone-mismatch-dismissed";

function subscribe(): () => void {
  return () => {};
}

function deviceTimezone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone ?? "";
}

function dismissedFor(): string {
  try {
    return window.localStorage.getItem(DISMISS_KEY) ?? "";
  } catch {
    return ""; // storage blocked (private mode)
  }
}

export function TimezoneMismatchNotice({ savedTimezone }: { savedTimezone: string }) {
  const { t, text } = useI18n();
  const device = useSyncExternalStore(subscribe, deviceTimezone, () => "");
  const dismissed = useSyncExternalStore(subscribe, dismissedFor, () => "");
  const [hidden, setHidden] = useState(false);
  const [isPending, startTransition] = useTransition();

  if (hidden || !shouldOfferDeviceTimezone(savedTimezone, device, dismissed)) return null;

  const keep = () => {
    try {
      window.localStorage.setItem(DISMISS_KEY, device);
    } catch {
      // storage blocked: the notice only hides for this page view
    }
    setHidden(true);
  };

  const switchZone = () =>
    startTransition(async () => {
      const result = await savePreferencesAction({ timezone: device });
      if (!result.ok) {
        toast.error(text(result.error ?? "Couldn't change your time zone."));
        return;
      }
      toast.success(t("Time zone set to {zone}.", { zone: device }));
      setHidden(true);
    });

  return (
    <output className="flex flex-wrap items-center justify-between gap-2 border-b bg-muted px-4 py-2 text-sm">
      <p className="flex min-w-0 items-center gap-2">
        <Clock aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
        <span className="min-w-0 break-words">
          {t("Your time zone is set to {saved}, but this device is on {device}. Streaks, reminders and activity times follow your saved time zone.", { saved: savedTimezone, device })}
        </span>
      </p>
      <span className="flex gap-2">
        <Button disabled={isPending} onClick={switchZone} size="sm">
          {t("Use {zone}", { zone: device })}
        </Button>
        <Button disabled={isPending} onClick={keep} size="sm" variant="ghost">
          {t("Keep {zone}", { zone: savedTimezone })}
        </Button>
      </span>
    </output>
  );
}
