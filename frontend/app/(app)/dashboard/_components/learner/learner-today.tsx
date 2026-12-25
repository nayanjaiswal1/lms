import Link from "next/link";
import { BookOpen, CheckCircle2, Code2, GraduationCap, RotateCcw } from "lucide-react";
import { getRecommendations } from "@/lib/adaptive/server";
import type { Recommendation } from "@/lib/adaptive/types";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";
import { getI18n } from "@/lib/server/i18n";

const KIND = {
  challenge: { icon: Code2, label: "Daily challenge" },
  review: { icon: RotateCcw, label: "Review" },
  lesson: { icon: BookOpen, label: "Next lesson" },
  course: { icon: GraduationCap, label: "New course" },
} as const;

function hrefFor(item: Recommendation): string {
  if (item.kind === "review") return ROUTES.learningPath(item.path_slug ?? "");
  if (item.kind === "course") return ROUTES.course(item.course_slug ?? "");
  return ROUTES.courseLearnModule(item.course_slug ?? "", item.module_id ?? "");
}

export async function LearnerToday() {
  const { t, text } = await getI18n();
  const items = await getRecommendations().catch(() => []);
  if (items.length === 0) return null;
  return (
    <section aria-labelledby="learner-today">
      <DashboardSectionHeader id="learner-today" title={t("Picked for you today")} />
      <ul className="divide-y divide-border rounded-xl border border-border">
        {items.map((item) => {
          const { icon: Icon, label } = KIND[item.kind];
          return (
            <li className="flex items-center gap-4 p-4" key={`${item.kind}-${item.id}`}>
              <Icon aria-hidden className="h-5 w-5 shrink-0 text-muted-foreground" />
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <Link className="truncate font-medium text-foreground no-underline hover:underline" href={hrefFor(item)}>{item.title}</Link>
                <p className="text-xs text-muted-foreground">
                  {t(label)}{item.difficulty ? ` · ${text(item.difficulty)}` : ""} · {text(item.reason)}
                </p>
              </div>
              {item.done && <CheckCircle2 aria-label={t("Done")} className="h-5 w-5 shrink-0 text-primary" />}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
