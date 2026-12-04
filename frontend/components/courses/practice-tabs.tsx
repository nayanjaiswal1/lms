import { Fragment } from "react";
import type { LucideIcon } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";

export interface PracticeTab<T extends string> {
  value: T;
  label: string;
  icon: LucideIcon;
  iconClassName: string;
}

interface PracticeTabsProps<T extends string> {
  tabs: readonly PracticeTab<T>[];
  value: T;
  onChange: (value: T) => void;
}

/** Flat panel-header tabs separated by thin dividers. */
export function PracticeTabs<T extends string>({ tabs, value, onChange }: PracticeTabsProps<T>) {
  return tabs.map(({ value: tab, label, icon: Icon, iconClassName }, i) => (
    <Fragment key={tab}>
      {i > 0 && <span aria-hidden className="h-4 w-px shrink-0 bg-border" />}
      <Button aria-pressed={tab === value}
        className={cn("h-7 gap-1.5 px-2 text-sm", tab === value ? "font-semibold text-foreground" : "font-normal text-muted-foreground")}
        type="button"
        variant="ghost"
        onClick={() => onChange(tab)}
      >
        <Icon aria-hidden className={cn("h-4 w-4", iconClassName)} />
        {label}
      </Button>
    </Fragment>
  ));
}
