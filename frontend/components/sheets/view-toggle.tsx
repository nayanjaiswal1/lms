import Link from "next/link";
import { List, Table2, type LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

export type SheetView = "list" | "table";

interface ViewToggleProps {
  activeSlug: string;
  view: SheetView;
  /** Other active query params to carry over when switching view. */
  extraParams?: Record<string, string | undefined>;
}

const OPTIONS: { value: SheetView; label: string; icon: LucideIcon }[] = [
  { value: "list", label: "List view", icon: List },
  { value: "table", label: "Table view", icon: Table2 },
];

export function ViewToggle({ activeSlug, view, extraParams }: ViewToggleProps) {
  return (
    <div aria-label="View" className="inline-flex items-center gap-0.5 rounded-full border border-border p-0.5" role="group">
      {OPTIONS.map((option) => {
        const isActive = option.value === view;
        const qs = new URLSearchParams();
        for (const [key, value] of Object.entries(extraParams ?? {})) {
          if (value) qs.set(key, value);
        }
        if (option.value !== "list") qs.set("view", option.value);
        const query = qs.toString();
        const Icon = option.icon;
        return (
          <Link
            aria-label={option.label}
            aria-pressed={isActive}
            className={cn(
              "inline-flex h-8 w-8 items-center justify-center rounded-full transition-colors duration-fast",
              isActive ? "bg-primary/10 text-primary" : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
            href={`${ROUTES.sheet(activeSlug)}${query ? `?${query}` : ""}`}
            key={option.value}
            replace
            scroll={false}
            title={option.label}
          >
            <Icon aria-hidden className="h-4 w-4" />
          </Link>
        );
      })}
    </div>
  );
}
