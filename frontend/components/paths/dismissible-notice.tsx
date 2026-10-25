"use client";

import { useSyncExternalStore, type ReactNode } from "react";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface DismissibleNoticeProps {
  /** localStorage key; once set the notice stays closed in this browser. */
  storageKey: string;
  className?: string;
  children: ReactNode;
}

const listeners = new Set<() => void>();

function subscribe(onChange: () => void) {
  listeners.add(onChange);
  return () => listeners.delete(onChange);
}

// keys closed this page view, so a browser that blocks storage still hides the notice
const closed = new Set<string>();

function isDismissed(key: string) {
  if (closed.has(key)) return true;
  try {
    return localStorage.getItem(key) === "1";
  } catch {
    return false;
  }
}

/** A notice the visitor closes once. Hidden on the server render so a closed one never flashes. */
export function DismissibleNotice({ storageKey, className, children }: DismissibleNoticeProps) {
  // ponytail: per-browser, not on the account; guests have none and a closed hint is not worth a backend field.
  const dismissed = useSyncExternalStore(
    subscribe,
    () => isDismissed(storageKey),
    () => true,
  );

  if (dismissed) return null;

  function dismiss() {
    closed.add(storageKey);
    try {
      localStorage.setItem(storageKey, "1");
    } catch {
      // storage blocked: closed for this page view only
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
