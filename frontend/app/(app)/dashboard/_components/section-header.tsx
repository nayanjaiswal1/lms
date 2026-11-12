import Link from "next/link";
import { ArrowRight } from "lucide-react";
import { cn } from "@/lib/utils";

interface DashboardSectionLink {
  href: string;
  label: string;
}

interface DashboardSectionHeaderProps {
  title: string;
  /** "section" for page-level sections, "subsection" for headers inside cards. */
  size?: "section" | "subsection";
  link?: DashboardSectionLink | DashboardSectionLink[];
  /** Heading id, for a section's aria-labelledby. */
  id?: string;
}

// Single config-driven header for every dashboard section — title plus an
// optional trailing link, so the markup can't drift between sections.
export function DashboardSectionHeader({ title, size = "section", link, id }: DashboardSectionHeaderProps) {
  const links = link ? [link].flat() : [];
  return (
    <div className={cn("flex-between gap-4", size === "section" && "mb-4")}>
      <h2 className={size === "section" ? "section-title" : "subsection-title"} id={id}>{title}</h2>
      {links.length > 0 && (
        <div className="flex items-center gap-4">
          {links.map((l) => (
            <Link className="flex items-center gap-1 text-sm text-primary hover:underline" href={l.href} key={l.href}>
              {l.label} <ArrowRight aria-hidden className="h-3.5 w-3.5" />
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
