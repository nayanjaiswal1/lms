import { BookOpen, CalendarDays, Clock, FileText, GraduationCap, Layers, Tag, type LucideIcon } from "lucide-react";
import { MODULE_TYPE_ICON, moduleKind, moduleKindLabel } from "@/lib/courses/module-types";
import { courseDurationLabel } from "@/lib/courses/tracker";
import { formatDuration as formatDays } from "@/lib/paths/duration";
import type { CourseDetailForViewer } from "@/lib/server/courses";
import { getI18n } from "@/lib/server/i18n";

interface CourseIncludesProps {
  course: CourseDetailForViewer;
  showPreviews?: boolean;
}

export async function CourseIncludes({ course, showPreviews = false }: CourseIncludesProps) {
  const { t, text, plural } = await getI18n();
  const modules = course.sections.flatMap((s) => s.modules);
  const counts = modules.reduce<Record<string, number>>((acc, m) => {
    const kind = moduleKind(m.type, Boolean(m.lab_id));
    return { ...acc, [kind]: (acc[kind] ?? 0) + 1 };
  }, {});
  const breakdown = Object.entries(counts).sort(([, a], [, b]) => b - a);
  const previews = showPreviews ? modules.filter((m) => m.is_free_preview).length : 0;
  if (breakdown.length === 0) return null;

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm font-medium">{t("This course includes")}</p>
      <ul className="flex list-none flex-col gap-2.5">
        {breakdown.map(([type, count]) => {
          const Icon = MODULE_TYPE_ICON[type] ?? FileText;
          return (
            <li className="flex items-center gap-2.5 text-sm text-muted-foreground" key={type}>
              <Icon aria-hidden className="h-4 w-4 shrink-0 text-primary" />
              <span>
                {plural({ one: "{count} {kind}", other: "{count} {kind}s" }, count, { kind: text(moduleKindLabel(type, false)) })}
              </span>
            </li>
          );
        })}
        {previews > 0 && (
          <li className="flex items-center gap-2.5 text-sm text-muted-foreground">
            <Tag aria-hidden className="h-4 w-4 shrink-0 text-primary" />
            <span>
              {plural({ one: "{count} free preview", other: "{count} free previews" }, previews)}
            </span>
          </li>
        )}
      </ul>
    </div>
  );
}

export async function CourseDetails({ course }: { course: CourseDetailForViewer }) {
  const { t, text, plural } = await getI18n();
  const modules = course.sections.flatMap((s) => s.modules);
  const totalMinutes = modules.reduce((sum, m) => sum + (m.estimated_minutes ?? 0), 0);
  const stats: { icon: LucideIcon; label: string; value: string }[] = [
    { icon: Layers, label: t("Sections"), value: `${course.sections.length} ${t("Sections")}` },
    { icon: BookOpen, label: t("Lessons"), value: `${modules.length} ${t("Lessons")}` },
    { icon: Clock, label: t("Content"), value: courseDurationLabel(course.estimated_hours, totalMinutes, t) },
    ...(course.duration_days ? [{ icon: CalendarDays, label: t("Timeline"), value: formatDays(course.duration_days, { plural }) }] : []),
    { icon: GraduationCap, label: t("Level"), value: text(course.difficulty) },
  ];

  return (
    <div className="flex flex-col gap-5 p-5">
      <h2 className="section-title">{t("Course details")}</h2>
      <dl className="grid grid-cols-2 gap-x-4 gap-y-3">
        {stats.map(({ icon: Icon, label, value }) => (
          <div className="flex items-center gap-2 text-sm" key={label}>
            <Icon aria-hidden className="h-4 w-4 shrink-0 text-primary" />
            <dt className="sr-only">{label}</dt>
            <dd className="truncate font-medium capitalize">{value}</dd>
          </div>
        ))}
      </dl>
      <div className="border-t border-border pt-4">
        <CourseIncludes course={course} />
      </div>
    </div>
  );
}
