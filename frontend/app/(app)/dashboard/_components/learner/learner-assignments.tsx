import Link from "next/link";

import { formatDue } from "@/lib/orgs/assignments";
import { getMyAssignments } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";

// What the org has assigned and the learner has not finished, soonest due first. Renders nothing when empty.
export async function LearnerAssignments() {
  const items = await getMyAssignments().catch(() => []);
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-assigned">
      <DashboardSectionHeader id="learner-assigned" title="Assigned to you" />
      <ul className="divide-y divide-border rounded-xl border border-border">
        {items.map((a) => (
          <li className="flex items-center gap-4 p-4" key={a.assignment_id}>
            <div className="flex min-w-0 flex-1 flex-col gap-1">
              <Link
                className="truncate font-medium text-foreground no-underline hover:underline"
                href={a.content_type === "course" ? ROUTES.course(a.slug) : ROUTES.learningPath(a.slug)}
              >
                {a.title}
              </Link>
              <p className="text-xs capitalize text-muted-foreground">
                {a.content_type} · {a.done}/{a.total} done
              </p>
            </div>
            <span className={`shrink-0 text-sm ${a.overdue ? "font-medium text-destructive" : "text-muted-foreground"}`}>
              {a.overdue ? `Overdue · ${formatDue(a.due_at)}` : a.due_at ? `Due ${formatDue(a.due_at)}` : "No due date"}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
