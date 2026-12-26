import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { humanizeKey } from "@/lib/humanize";
import { cn } from "@/lib/utils";

const TONE: Record<string, string> = {
  active: "badge-success",
  published: "badge-success",
  completed: "badge-success",
  resolved: "badge-success",
  approved: "badge-success",
  released: "badge-success",
  merged: "badge-success",
  success: "badge-success",
  pending: "badge-warning",
  reviewing: "badge-warning",
  running: "badge-warning",
  in_progress: "badge-warning",
  assigned: "badge-warning",
  open: "badge-warning",
  opened: "badge-warning",
  failed: "badge-destructive",
  dead: "badge-destructive",
  suspended: "badge-destructive",
  rejected: "badge-destructive",
  removed: "badge-destructive",
};

export function StatusBadge({ status, className }: { status: string; className?: string }) {
  return (
    <Badge className={cn(TONE[status] ?? "badge-muted", className)} variant="outline">
      {humanizeKey(status)}
    </Badge>
  );
}
