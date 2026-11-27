import Link from "next/link";
import { ChevronDown } from "lucide-react";
import { PracticeDifficulty } from "@/components/courses/practice-difficulty";
import type { CourseModule } from "@/lib/server/courses";

interface ModuleProblemLinksProps {
  problems: NonNullable<CourseModule["problems"]>;
  /** The lesson's URL; null while the lesson is locked, which leaves the problems as plain text. */
  href: string | null;
  onNavigate?: () => void;
}

// The same border, padding, gap and icon width as a module row, so both share one set of columns.
const COLUMNS = "flex gap-3 border-l-2 border-transparent pl-4 pr-3";

/** The problems inside a coding lesson, listed under its row in the course outline. */
export function ModuleProblemLinks({ problems, href, onNavigate }: ModuleProblemLinksProps) {
  const row = `${COLUMNS} items-baseline py-1.5 text-sm`;
  return (
    <details className="group/problems pb-1" open>
      <summary className={`${COLUMNS} cursor-pointer list-none items-center py-1 text-xs text-muted-foreground transition-colors duration-fast hover:text-foreground`}>
        <ChevronDown aria-hidden className="h-4 w-4 shrink-0 -rotate-90 transition-transform duration-fast group-open/problems:rotate-0" />
        {problems.length} {problems.length === 1 ? "problem" : "problems"}
      </summary>
      <ol className="flex list-none flex-col">
        {problems.map((p, i) => {
          const label = (
            <>
              <span className="w-4 shrink-0 text-center text-xs tabular-nums text-muted-foreground">{i + 1}</span>
              <span className="min-w-0 flex-1 break-words leading-snug">{p.title}</span>
              <PracticeDifficulty className="bg-transparent px-0 text-xs" difficulty={p.difficulty} />
            </>
          );
          return (
            <li key={p.id}>
              {href ? (
                <Link className={`${row} text-foreground transition-colors duration-fast hover:bg-muted`} href={`${href}?problem=${p.id}`} prefetch={false} onClick={onNavigate}>
                  {label}
                </Link>
              ) : (
                <span className={`${row} text-muted-foreground`}>{label}</span>
              )}
            </li>
          );
        })}
      </ol>
    </details>
  );
}
