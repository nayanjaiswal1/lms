import Link from "next/link";
import { RotateCcw } from "lucide-react";

import ROUTES from "@/lib/routes";
import type { RevisionDue } from "@/app/(app)/dashboard/_components/learner/learner-data";

// Solved path problems whose spaced revision is due today, grouped by path.
export function ProblemsDue({ revisions }: { revisions: RevisionDue[] }) {
  if (revisions.length === 0) return null;
  return (
    <div className="card-base flex flex-col gap-2 p-4">
      <p className="flex items-center gap-2 text-sm font-medium">
        <RotateCcw aria-hidden className="h-4 w-4 text-primary" />
        Problems to revise today
      </p>
      <ul className="flex flex-col">
        {revisions.map((r) => (
          <li key={r.slug}>
            <Link
              className="flex items-center justify-between gap-3 rounded-md px-2 py-2 text-sm transition-colors duration-fast ease-smooth hover:bg-accent"
              href={ROUTES.learningPath(r.slug)}
            >
              <span className="truncate">{r.name}</span>
              <span className="shrink-0 tabular-nums text-muted-foreground">{r.count}</span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
