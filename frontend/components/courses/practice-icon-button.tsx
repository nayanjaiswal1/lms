import type { LucideIcon } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";

interface PracticeIconButtonProps {
  label: string;
  icon: LucideIcon;
  pressed?: boolean;
  iconClassName?: string;
  onClick: () => void;
}

export function PracticeIconButton({ label, icon: Icon, pressed, iconClassName, onClick }: PracticeIconButtonProps) {
  return (
    <Button aria-label={label} aria-pressed={pressed} className="h-7 w-7 shrink-0 p-0 text-muted-foreground" size="sm" title={label} type="button" variant="ghost" onClick={onClick}>
      <Icon aria-hidden className={cn("h-4 w-4", iconClassName)} />
    </Button>
  );
}
