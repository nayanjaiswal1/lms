"use client";

import { useState, useSyncExternalStore, type ReactNode } from "react";
import { X } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { savePathPreferencesAction } from "@/lib/paths/actions";
import { cn } from "@/lib/utils";

interface DismissibleNoticeProps {
  notice: string;
  account: { dismissed: boolean } | null;
  guestStorageKey: string;
  className?: string;
  children: ReactNode;
}

const listeners = new Set<() => void>();

function subscribe(onChange: () => void) {
  listeners.add(onChange);
  return () => listeners.delete(onChange);
}

const closed = new Set<string>();

function isGuestDismissed(key: string) {
  if (closed.has(key)) return true;
  try {
    return localStorage.getItem(key) === "1";
  } catch {
    return false;
  }
}

export function DismissibleNotice({ notice, account, guestStorageKey: guestKey, className, children }: DismissibleNoticeProps) {
  const guestDismissed = useSyncExternalStore(
    subscribe,
    () => isGuestDismissed(guestKey),
    () => true,
  );
  const [accountDismissed, setAccountDismissed] = useState(account?.dismissed ?? false);
  const dismissed = account ? accountDismissed : guestDismissed;

  if (dismissed) return null;

  async function dismiss() {
    if (account) {
      setAccountDismissed(true);
      const result = await savePathPreferencesAction({ dismiss_notice: notice });
      if (!result.ok) {
        setAccountDismissed(false);
        toast.error(result.error ?? "Couldn't save that. Try again.");
      }
      return;
    }
    closed.add(guestKey);
    try {
      localStorage.setItem(guestKey, "1");
    } catch {
    }
    listeners.forEach((l) => l());
  }

  return (
    <div className={cn("flex items-start gap-2 rounded-lg border border-border bg-muted/40 p-4", className)}>
      <div className="min-w-0 flex-1">{children}</div>
      <Button
        aria-label="Dismiss"
        className="-me-2 -mt-2 shrink-0 text-muted-foreground"
        size="icon"
        variant="ghost"
        onClick={dismiss}
      >
        <X aria-hidden className="h-4 w-4" />
      </Button>
    </div>
  );
}
