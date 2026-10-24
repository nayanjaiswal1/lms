import Link from "next/link";
import { Check, RotateCcw, Star, type LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

export type StatusFilter = "done" | "revisit" | "starred";

interface StatusFilterToggleProps {
  activeSlug: string;
  activeFilters: Set<StatusFilter>;
  /** Other active query params (e.g. `group=topic`) to carry over when toggling. */
  extraParams?: Record<string, string | undefined>;
}

const OPTIONS: { value: StatusFilter; label: string; icon: LucideIcon }[] = [
  { value: "done", label: "Done", icon: Check },
  { value: "revisit", label: "Revisit", icon: RotateCcw },
  { value: "starred", label: "Starred", icon: Star },
];

// Toggle chips (same look as the courses FilterChip): each one adds/removes its value in the `filter` URL param.
export function StatusFilterToggle({ activeSlug, activeFilters, extraParams }: StatusFilterToggleProps) {
  return (
    <div aria-label="Filter by status" className="flex flex-wrap items-center gap-2" role="group">
      {OPTIONS.map((option) => {
        const isActive = activeFilters.has(option.value);
        const nextFilters = new Set(activeFilters);
        if (isActive) nextFilters.delete(option.value);
        else nextFilters.add(option.value);

        const qs = new URLSearchParams();
        for (const [key, value] of Object.entries(extraParams ?? {})) {
          if (value) qs.set(key, value);
        }
        if (nextFilters.size > 0) qs.set("filter", [...nextFilters].join(","));
        const query = qs.toString();
        const href = `${ROUTES.sheet(activeSlug)}${query ? `?${query}` : ""}`;
        const Icon = option.icon;

        return (
          <Link
            aria-pressed={isActive}
            className={cn(
              "inline-flex min-h-9 shrink-0 items-center gap-1.5 rounded-full border px-3 text-xs font-medium transition-colors duration-fast",
              isActive
                ? "border-primary bg-primary/10 text-primary"
                : "border-border text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
            href={href}
            key={option.value}
            replace
            scroll={false}
          >
            <Icon aria-hidden className={cn("h-3.5 w-3.5", isActive && option.value === "starred" && "fill-current")} />
            {option.label}
          </Link>
        );
      })}
    </div>
  );
}
