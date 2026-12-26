"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Monitor } from "lucide-react";
import { ipNetwork } from "@/lib/ip-network";
import { deviceName } from "@/lib/settings/device-name";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import { revokeSessionAction } from "@/app/(app)/settings/security/actions";
import { formatOptionalDate } from "@/components/settings/format-optional-date";
import { useI18n } from "@/lib/i18n/context";

export interface DeviceSession {
  id: string;
  device_hint: string | null;
  ip: string | null;
  started_at: string;
  last_active_at: string;
  current: boolean;
}

interface SessionsCardProps {
  sessions: DeviceSession[];
}

export function SessionsCard({ sessions }: SessionsCardProps) {
  const { t, text, intlLocale } = useI18n();
  const [target, setTarget] = useState<DeviceSession | null>(null);

  async function handleRevoke() {
    if (!target) return;
    const result = await revokeSessionAction(target.id);
    setTarget(null);
    if (!result.ok) {
      toast.error(text(result.error ?? "Couldn't sign out that device."));
      return;
    }
    toast.success(t("Device signed out."));
  }

  return (
    <section aria-labelledby="sessions-heading" className="card-base space-y-5">
      <div>
        <h2 className="section-title" id="sessions-heading">
          {t("Signed-in devices")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("Sign out any device you don't recognise. It is cut off right away.")}
        </p>
      </div>

      <ul className="divide-y divide-border">
        {sessions.map((s) => (
          <li className="flex-between gap-4 py-3" key={s.id}>
            <div className="flex min-w-0 items-center gap-3">
              <Monitor aria-hidden className="h-5 w-5 shrink-0 text-muted-foreground" />
              <div className="min-w-0">
                <p className="text-sm font-medium text-foreground truncate">
                  {deviceName(s.device_hint) ?? t("Unknown device")}
                  {s.current && <Badge className="ms-2" variant="secondary">{t("This device")}</Badge>}
                </p>
                <p className="text-xs text-muted-foreground truncate">
                  {s.ip ? `${ipNetwork(s.ip)} · ` : ""}{t("Signed in {started} · Active {active}", { started: formatOptionalDate(s.started_at, { t, intlLocale }), active: formatOptionalDate(s.last_active_at, { t, intlLocale }) })}
                </p>
              </div>
            </div>
            <Button className="touch-target shrink-0" size="sm" variant="outline" onClick={() => setTarget(s)}>
              {t("Sign out")}
            </Button>
          </li>
        ))}
      </ul>

      <AlertDialog open={target !== null} onOpenChange={(open) => !open && setTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("Sign out this device?")}</AlertDialogTitle>
            <AlertDialogDescription>
              {target?.current
                ? t("This is the device you're using now — you'll be taken to the sign-in page.")
                : t("It will need to sign in again.")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={handleRevoke}
            >
              {t("Sign out")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  );
}
