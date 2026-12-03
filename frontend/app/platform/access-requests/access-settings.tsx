"use client";

import { useState } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Switch } from "@/components/ui/switch";
import type { SignupMode } from "@/lib/access-requests";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { saveAccessSettingsAction } from "./actions";

interface AccessSettings {
  mode: SignupMode;
  notify: boolean;
}

const MODES: { value: SignupMode; label: string }[] = [
  { value: "closed", label: "Invite only" },
  { value: "open", label: "Open" },
];
const ITEM_WIDTH = "6.5rem";

/** Saver that remembers what the server holds, so a failed save rolls the screen back to it. */
function createSaver(initial: AccessSettings, rollback: (settings: AccessSettings) => void) {
  let confirmed = initial;
  const saver = new DebouncedSaver<AccessSettings>(
    async (changes) => {
      const result = await saveAccessSettingsAction(changes);
      if (result.ok) confirmed = { ...confirmed, ...changes };
      return { ok: Boolean(result.ok), error: result.error };
    },
    {
      onError: (message) => {
        toast.error(message);
        rollback(confirmed);
      },
    },
  );
  return { queue: (changes: Partial<AccessSettings>) => saver.queue(changes, confirmed) };
}

interface AccessSettingsPanelProps {
  initial: AccessSettings;
}

/** Sign-up mode and this admin's new-request email, saved as one debounced batch with optimistic UI. */
export function AccessSettingsPanel({ initial }: AccessSettingsPanelProps) {
  const [settings, setSettings] = useState<AccessSettings>(initial);
  const [saver] = useState(() => createSaver(initial, setSettings));

  function change(next: Partial<AccessSettings>) {
    setSettings((prev) => ({ ...prev, ...next }));
    saver.queue(next);
  }

  return (
    <div className="card-base stack-md p-5">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="min-w-0">
          <p className="font-medium text-foreground">Sign-ups</p>
          <p className="text-sm text-muted-foreground">
            {settings.mode === "closed"
              ? "Invite only: visitors request access and you approve them. Invited and allowlisted emails can still register."
              : "Open: anyone can create an account right away."}
          </p>
        </div>
        <fieldset aria-label="Sign-up mode" className="segmented shrink-0">
          <span
            aria-hidden
            className="segmented-pill"
            style={{ "--i": MODES.findIndex((m) => m.value === settings.mode), width: ITEM_WIDTH } as React.CSSProperties}
          />
          {MODES.map((m) => (
            <Button
              aria-pressed={m.value === settings.mode}
              className="segmented-item text-sm font-medium"
              key={m.value}
              style={{ width: ITEM_WIDTH }}
              type="button"
              variant="unstyled"
              onClick={() => change({ mode: m.value })}
            >
              {m.label}
            </Button>
          ))}
        </fieldset>
      </div>
      <div className="flex items-center justify-between gap-3">
        <label className="min-w-0 text-sm text-foreground" htmlFor="notify-access-requests">
          Email me when someone requests access
        </label>
        <Switch
          checked={settings.notify}
          id="notify-access-requests"
          onCheckedChange={(notify) => change({ notify })}
        />
      </div>
    </div>
  );
}
