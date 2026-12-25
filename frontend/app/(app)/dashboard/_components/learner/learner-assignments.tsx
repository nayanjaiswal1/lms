import Link from "next/link";

import { formatDue } from "@/lib/orgs/assignments";
import { getMyAssignments } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";
import { getI18n } from "@/lib/server/i18n";

export async function LearnerAssignments() {
  const { t, intlLocale } = await getI18n();
  const items = await getMyAssignments().catch(() => []);
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-assigned">
      <DashboardSectionHeader id="learner-assigned" title={t("Assigned to you")} />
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
                {a.content_type === "course" ? t("course") : t("path")} · {t("{done}/{total} done", { done: a.done, total: a.total })}
              </p>
            </div>
            <span className={`shrink-0 text-sm ${a.overdue ? "font-medium text-destructive" : "text-muted-foreground"}`}>
              {a.overdue ? t("Overdue · {date}", { date: formatDue(a.due_at, intlLocale) }) : a.due_at ? t("Due {date}", { date: formatDue(a.due_at, intlLocale) }) : t("No due date")}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
