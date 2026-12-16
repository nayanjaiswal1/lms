import Link from "next/link";
import { ArrowUpRight, CheckCircle2, ChevronRight, CircleHelp, GraduationCap, Route, StickyNote, type LucideIcon } from "lucide-react";

import { JournalMarkdown } from "@/components/journal/journal-markdown";

import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { DayItem, LearningDay } from "@/lib/server/days";

interface DayCardProps {
  day: LearningDay;
}

const TYPE: Record<DayItem["type"], { label: string; icon: LucideIcon }> = {
  note: { label: "Notes", icon: StickyNote },
  question: { label: "Questions", icon: CircleHelp },
  task: { label: "Tasks", icon: CheckCircle2 },
  path: { label: "Path", icon: Route },
  course: { label: "Course", icon: GraduationCap },
};

const parse = (date: string) => new Date(`${date}T00:00:00`);

const LEADING_DATE = /^\d{4}-\d{2}-\d{2}[\s:\-–—·]*/;

const hrefFor = (item: DayItem) => {
  if (item.type === "path") return ROUTES.learningPath(item.slug);
  if (item.type === "course") return ROUTES.course(item.slug);
  if (item.type === "task") return ROUTES.NOW;
  return ROUTES.learningConcept(item.subject, item.concept);
};

const groupBy = (items: DayItem[], key: (item: DayItem) => string) => {
  const groups = new Map<string, DayItem[]>();
  for (const item of items) {
    const k = key(item);
    groups.set(k, [...(groups.get(k) ?? []), item]);
  }
  return [...groups.values()];
};

const ROW = "flex min-h-11 items-center gap-2 rounded-md px-3 text-sm text-foreground transition-colors duration-fast ease-smooth hover:bg-muted focus-visible:bg-muted";

function ItemRow({ item }: { item: DayItem }) {
  const title = item.title.replace(LEADING_DATE, "") || item.title;
  const content = item.body || item.detail;
  const open = `Open ${TYPE[item.type].label.toLowerCase()}`;
  if (!content) {
    return (
      <li className="min-w-0">
        <Link aria-label={`${title}: ${open}`} className={cn(ROW, "group")} href={hrefFor(item)}>
          <span aria-hidden className="size-4 shrink-0" />
          <span className="min-w-0 flex-1 truncate">{title}</span>
          <ArrowUpRight aria-hidden className="size-4 shrink-0 text-muted-foreground transition-colors duration-fast group-hover:text-foreground" />
        </Link>
      </li>
    );
  }
  return (
    <li className="min-w-0">
      <details className="group rounded-md open:bg-muted/50">
        <summary className={cn(ROW, "cursor-pointer list-none [&::-webkit-details-marker]:hidden")}>
          <ChevronRight aria-hidden className="size-4 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-90" />
          <span className="min-w-0 flex-1 truncate">{title}</span>
        </summary>
        <div className="flex min-w-0 flex-col gap-3 px-3 pb-3 pl-9 text-sm">
          <JournalMarkdown content={content} />
          <Link className="inline-flex w-fit items-center gap-1 font-medium text-primary underline-offset-4 hover:underline" href={hrefFor(item)}>
            {open}
            <ArrowUpRight aria-hidden className="size-3.5" />
          </Link>
        </div>
      </details>
    </li>
  );
}

export function DayCard({ day }: DayCardProps) {
  const date = parse(day.date);
  const weekday = date.toLocaleDateString(undefined, { weekday: "long" });
  const rest = date.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });
  const total = day.items.length;
  return (
    <section aria-label={`${weekday}, ${rest}`} className="flex min-w-0 flex-col gap-4 border-t border-border pt-5">
      <header className="flex min-w-0 flex-wrap items-baseline gap-x-2 gap-y-0.5">
        <h2 className="section-title">{weekday}</h2>
        <p className="text-sm text-muted-foreground">{rest}</p>
        <p className="text-xs text-muted-foreground">
          · {total} {total === 1 ? "item" : "items"}
        </p>
      </header>
      <div className="flex min-w-0 flex-col gap-5 border-l border-border pl-4">
        {groupBy(day.items, (i) => `${i.type}|${i.context}`).map((group) => {
          const { label, icon: Icon } = TYPE[group[0].type];
          const subgroups = groupBy(group, (i) => i.sub);
          const inline = subgroups.length === 1 ? subgroups[0][0].sub : "";
          return (
            <div className="flex min-w-0 flex-col gap-2" key={`${group[0].type}|${group[0].context}`}>
              <h3 className="flex min-w-0 items-center gap-2 text-sm font-medium text-foreground">
                <Icon aria-hidden className="size-4 shrink-0 text-muted-foreground" />
                <span className="sr-only">{label}: </span>
                <span className="min-w-0 truncate">{group[0].context}</span>
                {inline ? (
                  <>
                    <ChevronRight aria-hidden className="size-3.5 shrink-0 text-muted-foreground" />
                    <span className="min-w-0 truncate font-normal text-muted-foreground">{inline}</span>
                  </>
                ) : null}
                <span className="shrink-0 text-xs font-normal text-muted-foreground">{group.length}</span>
              </h3>
              {subgroups.map((subgroup) => (
                <div className="flex min-w-0 flex-col border-l border-border pl-3" key={subgroup[0].sub}>
                  {subgroup[0].sub && !inline ? (
                    <h4 className="flex min-w-0 items-baseline gap-1.5 px-3 pb-1 pt-2 text-xs font-medium text-muted-foreground">
                      <span className="min-w-0 truncate">{subgroup[0].sub}</span>
                      <span className="shrink-0 font-normal">{subgroup.length}</span>
                    </h4>
                  ) : null}
                  <ul className="flex flex-col">
                    {subgroup.map((item) => (
                      <ItemRow item={item} key={`${item.type}-${item.id}`} />
                    ))}
                  </ul>
                </div>
              ))}
            </div>
          );
        })}
      </div>
    </section>
  );
}
