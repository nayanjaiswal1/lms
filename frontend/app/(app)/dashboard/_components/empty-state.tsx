import Link from "next/link";
import type { LucideIcon } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";

interface DashboardEmptyStateAction {
  href: string;
  label: string;
}

interface DashboardEmptyStateProps {
  icon: LucideIcon;
  message: string;
  action?: DashboardEmptyStateAction;
  /** One-line row for queues that are usually non-empty, instead of the tall centred block. */
  compact?: boolean;
}

// Single config-driven empty state for dashboard sections — icon, message,
// and an optional CTA, so sections can't drift apart.
export function DashboardEmptyState({ icon: Icon, message, action, compact = false }: DashboardEmptyStateProps) {
  if (compact) {
    return (
      <div className="card-base flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
        <p className="flex items-center gap-3 text-sm text-muted-foreground">
          <Icon aria-hidden className="h-5 w-5 shrink-0" />
          {message}
        </p>
        {action && (
          <Button asChild size="sm" variant="outline">
            <Link href={action.href}>{action.label}</Link>
          </Button>
        )}
      </div>
    );
  }
  return (
    <div className="empty-state">
      <Icon aria-hidden className="h-10 w-10 text-muted-foreground" />
      <p className="text-muted-foreground">{message}</p>
      {action && (
        <Button asChild size="sm" variant="outline">
          <Link href={action.href}>{action.label}</Link>
        </Button>
      )}
    </div>
  );
}
