import { BookOpen, CalendarDays, Clock, FileText, GraduationCap, Layers, Tag, type LucideIcon } from "lucide-react";
import { MODULE_TYPE_ICON, MODULE_TYPE_LABEL } from "@/lib/courses/module-types";
import { formatMinutes } from "@/lib/courses/tracker";
import { formatDuration as formatDays } from "@/lib/paths/duration";
import type { CourseDetailForViewer } from "@/lib/server/courses";

interface CourseIncludesProps {
  course: CourseDetailForViewer;
  /** Visitors see how many lessons they can open without enrolling. */
  showPreviews?: boolean;
}

/** "This course includes": the lesson types and how many of each. */
export function CourseIncludes({ course, showPreviews = false }: CourseIncludesProps) {
  const modules = course.sections.flatMap((s) => s.modules);
  const counts = modules.reduce<Record<string, number>>((acc, m) => ({ ...acc, [m.type]: (acc[m.type] ?? 0) + 1 }), {});
  const breakdown = Object.entries(counts).sort(([, a], [, b]) => b - a);
  const previews = showPreviews ? modules.filter((m) => m.is_free_preview).length : 0;
  if (breakdown.length === 0) return null;

  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm font-medium">This course includes</p>
      <ul className="flex list-none flex-col gap-2.5">
        {breakdown.map(([type, count]) => {
          const Icon = MODULE_TYPE_ICON[type] ?? FileText;
          return (
            <li className="flex items-center gap-2.5 text-sm text-muted-foreground" key={type}>
              <Icon aria-hidden className="h-4 w-4 shrink-0 text-primary" />
              <span>
                {count} {MODULE_TYPE_LABEL[type] ?? type}
                {count === 1 ? "" : "s"}
              </span>
            </li>
          );
        })}
        {previews > 0 && (
          <li className="flex items-center gap-2.5 text-sm text-muted-foreground">
            <Tag aria-hidden className="h-4 w-4 shrink-0 text-primary" />
            <span>
              {previews} free preview{previews === 1 ? "" : "s"}
            </span>
          </li>
        )}
      </ul>
    </div>
  );
}

/** The course's numbers at a glance, plus what it includes; the enrolled page keeps it below the lessons. */
export function CourseDetails({ course }: { course: CourseDetailForViewer }) {
  const modules = course.sections.flatMap((s) => s.modules);
  const totalMinutes = modules.reduce((sum, m) => sum + (m.estimated_minutes ?? 0), 0);
  const stats: { icon: LucideIcon; label: string; value: string }[] = [
    { icon: Layers, label: "Sections", value: String(course.sections.length) },
    { icon: BookOpen, label: "Modules", value: String(modules.length) },
    { icon: Clock, label: "Content", value: totalMinutes > 0 ? formatMinutes(totalMinutes) : course.estimated_hours ? `${course.estimated_hours}h` : "Self-paced" },
    ...(course.duration_days ? [{ icon: CalendarDays, label: "Timeline", value: formatDays(course.duration_days) }] : []),
    { icon: GraduationCap, label: "Level", value: course.difficulty },
  ];

  return (
    <div className="flex flex-col gap-5 p-5">
      <h2 className="section-title">Course details</h2>
      <dl className="grid grid-cols-2 gap-x-4 gap-y-3">
        {stats.map(({ icon: Icon, label, value }) => (
          <div className="flex items-center gap-2 text-sm" key={label}>
            <Icon aria-hidden className="h-4 w-4 shrink-0 text-primary" />
            <dt className="sr-only">{label}</dt>
            <dd className="truncate font-medium capitalize">{label === "Sections" || label === "Modules" ? `${value} ${label}` : value}</dd>
          </div>
        ))}
      </dl>
      <div className="border-t border-border pt-4">
        <CourseIncludes course={course} />
      </div>
    </div>
  );
}
