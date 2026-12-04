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
    <div className={cn("relative", className)}>
      {children}
      <Button
        aria-label="Dismiss"
        className="absolute -right-2 -top-2 h-6 w-6 rounded-full border border-border bg-background shadow-sm"
        size="icon"
        variant="ghost"
        onClick={dismiss}
      >
        <X aria-hidden className="h-3.5 w-3.5" />
      </Button>
    </div>
  );
}
