import Link from "next/link";
import { cn } from "@/lib/utils";

export type KindFilter = "all" | "list" | "roadmap";

// Equal-width tabs so the sliding pill (translateX(i * 100%)) lines up with the active one.
const TAB_WIDTH = { width: "6rem" } as const;

const OPTIONS: { value: KindFilter; label: string }[] = [
  { value: "all", label: "All" },
  { value: "list", label: "Lists" },
  { value: "roadmap", label: "Roadmaps" },
];

interface PathsKindToggleProps {
  kind: KindFilter;
  /** The page the tabs live on, e.g. the list or the create flow. */
  basePath: string;
  /** Kinds on offer; the create flow has no "All". */
  values?: readonly KindFilter[];
  /** Spacing around the tabs; the default leaves room below. */
  className?: string;
}

export function PathsKindToggle({ kind, basePath, values = ["all", "list", "roadmap"], className = "mb-4" }: PathsKindToggleProps) {
  const options = OPTIONS.filter((o) => values.includes(o.value));
  const activeIndex = Math.max(options.findIndex((o) => o.value === kind), 0);
  return (
    <nav aria-label="Kind" className={cn("segmented", className)}>
      <span
        aria-hidden
        className="segmented-pill"
        style={{ "--i": activeIndex, ...TAB_WIDTH } as React.CSSProperties}
      />
      {options.map((o) => (
        <Link
          aria-pressed={o.value === kind}
          className="segmented-item text-sm"
          href={o.value === "all" ? basePath : `${basePath}?kind=${o.value}`}
          key={o.value}
          replace
          style={TAB_WIDTH}
        >
          {o.label}
        </Link>
      ))}
    </nav>
  );
}
