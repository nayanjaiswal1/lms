import { Lock } from "lucide-react";

export function ForbiddenSection() {
  return (
    <div className="empty-state">
      <Lock aria-hidden className="empty-state-icon" />
      <p className="font-medium text-muted-foreground">You don&apos;t have access to this section.</p>
    </div>
  );
}
