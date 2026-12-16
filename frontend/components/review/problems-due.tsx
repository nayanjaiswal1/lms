import Link from "next/link";
import { RotateCcw } from "lucide-react";

import ROUTES from "@/lib/routes";
import type { RevisionDue } from "@/app/(app)/dashboard/_components/learner/learner-data";

export function ProblemsDue({ revisions }: { revisions: RevisionDue[] }) {
  if (revisions.length === 0) return null;
  return (
    <section aria-labelledby="problems-due-title" className="card-base flex flex-col gap-3 p-5">
      <h2 className="subsection-title flex items-center gap-2" id="problems-due-title">
        <RotateCcw aria-hidden className="size-4 text-primary" />
        Problems to revise today
      </h2>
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
    </section>
  );
}
