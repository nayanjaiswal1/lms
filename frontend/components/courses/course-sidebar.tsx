"use client";

import { useCallback, useMemo, useState } from "react";
import Link from "next/link";
import { BookOpen, ChevronDown, CheckCircle2, Circle, Lock, Search, X } from "lucide-react";
import { cn, pluralize } from "@/lib/utils";
import type { CourseTree, ModuleProgress } from "@/lib/server/courses";
import { ModuleProblemLinks } from "@/components/courses/module-problem-links";
import { ModuleTypeIcon } from "@/components/courses/module-type-icon";
import { useLiveModuleStatus } from "@/components/courses/use-live-module-status";
import { groupSections } from "@/lib/courses/section-groups";
import { CourseProgressBar } from "@/components/courses/course-progress-bar";
import { Tooltip, TooltipTrigger, TooltipContent } from "@nayanjaiswal1/kit/ui/tooltip";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { LOCKED_MODULE_HINT } from "@/lib/courses/progress";
import { ANON_READABLE_TYPES } from "@/lib/courses/module-types";
import { formatMinutes } from "@/lib/courses/tracker";
import ROUTES from "@/lib/routes";

import { Button } from "@nayanjaiswal1/kit/ui/button";
interface CourseSidebarProps {
  course: CourseTree;
  currentModuleId?: string;
  progress: ModuleProgress[];
  isEnrolled: boolean;
  onNavigate?: () => void;
  progressClassName?: string;
  anonymous?: boolean;
}

export function CourseSidebar({ course, currentModuleId, progress, isEnrolled, onNavigate, progressClassName = "xl:hidden", anonymous = false }: CourseSidebarProps) {
  const [query, setQuery] = useState("");
  const revealCurrent = useCallback((list: HTMLDivElement | null) => {
    const row = currentModuleId ? list?.querySelector('[aria-current="page"]') : null;
    if (!list || !row) return;
    const rowBox = row.getBoundingClientRect();
    list.scrollTop += rowBox.top - list.getBoundingClientRect().top - (list.clientHeight - rowBox.height) / 2;
  }, [currentModuleId]);
  const trimmed = query.trim().toLowerCase();
  const isSearching = trimmed.length > 0;

  const allModules = course.sections.flatMap((s) => s.modules);
  const moduleIds = useMemo(() => course.sections.flatMap((s) => s.modules.map((m) => m.id)), [course.sections]);
  const statusOf = useLiveModuleStatus(moduleIds, progress);
  const completedCount = moduleIds.filter((id) => statusOf(id) === "completed").length;
  const totalCount = moduleIds.length;
  const hasMatches = !isSearching || allModules.some((m) => m.title.toLowerCase().includes(trimmed));

  const isModuleLocked = (mod: CourseTree["sections"][number]["modules"][number]) =>
    (!isEnrolled && !mod.is_free_preview && !(anonymous && ANON_READABLE_TYPES.has(mod.type))) || mod.locked === true;

  const renderModule = (mod: CourseTree["sections"][number]["modules"][number], sectionTitle?: string) => {
    const status = statusOf(mod.id);
    const isCurrent = mod.id === currentModuleId;
    const isLocked = isModuleLocked(mod) && !isCurrent;

    const iconOffset = sectionTitle ? "" : "mt-0.5";
    const row = (
      <>
        {status === "completed" ? (
          <CheckCircle2 aria-label="Completed" className={cn("h-4 w-4 shrink-0 text-success", iconOffset)} />
        ) : status === "in_progress" ? (
          <Circle aria-label="In progress" className={cn("h-4 w-4 shrink-0 text-primary", iconOffset)} />
        ) : (
          <ModuleTypeIcon className={cn("h-4 w-4 shrink-0 text-muted-foreground", iconOffset)} hasLab={Boolean(mod.lab_id)} type={mod.type} />
        )}
        <span className="min-w-0 flex-1 break-words leading-snug">
          {sectionTitle && <span className="mb-1 block text-xs font-normal text-muted-foreground">{sectionTitle}</span>}
          {mod.title}
        </span>
        {isLocked ? (
          <Lock aria-label={mod.locked ? "Complete the previous lesson to unlock" : "Requires enrollment"} className="ml-auto mt-1 h-3 w-3 shrink-0 text-muted-foreground" />
        ) : (
          mod.estimated_minutes && (
            <span className="ml-auto mt-0.5 shrink-0 text-xs text-muted-foreground">{formatMinutes(mod.estimated_minutes)}</span>
          )
        )}
      </>
    );

    if (mod.locked) {
      return (
        <>
        <Tooltip>
          <TooltipTrigger asChild>
            <button
              type="button"
              aria-disabled="true"
              className="flex cursor-not-allowed items-start gap-3 border-l-[3px] border-transparent py-2.5 pl-4 pr-3 text-left text-sm text-muted-foreground"
            >
              {row}
            </button>
          </TooltipTrigger>
          <TooltipContent side="right">{LOCKED_MODULE_HINT}</TooltipContent>
        </Tooltip>
        {mod.problems && <ModuleProblemLinks href={null} isCurrentLesson={false} problems={mod.problems} />}
        </>
      );
    }

    return (
      <>
      <Link
        aria-current={isCurrent ? "page" : undefined}
        className={cn(
          "flex items-start gap-3 border-l-[3px] border-transparent py-2.5 pl-4 pr-3 text-sm text-foreground transition-colors duration-fast hover:bg-muted",
          isCurrent && "border-primary bg-muted font-medium text-primary hover:bg-muted",
        )}
        href={ROUTES.courseLearnModule(course.slug, mod.id)}
        prefetch={false}
        onClick={onNavigate}
      >
        {row}
      </Link>
      {mod.problems && (
        <ModuleProblemLinks href={isLocked ? null : ROUTES.courseLearnModule(course.slug, mod.id)} isCurrentLesson={isCurrent} problems={mod.problems} onNavigate={onNavigate} />
      )}
      </>
    );
  };

  return (
    <nav aria-label="Course lessons" className="flex h-full flex-col">
      <div className="flex flex-col gap-3 px-4 pt-4">
        <div className="flex flex-col gap-3 border-b border-sidebar-border pb-4">
          <Tooltip>
            <TooltipTrigger asChild>
              <Link
                className="flex items-start gap-2.5 rounded-md px-3 py-2.5 transition-colors duration-fast hover:bg-muted"
                href={ROUTES.course(course.slug)}
              >
                <BookOpen aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
                <h2 className="line-clamp-2 min-w-0 flex-1 text-sm font-semibold leading-snug text-foreground">{course.title}</h2>
              </Link>
            </TooltipTrigger>
            <TooltipContent side="bottom">Course overview</TooltipContent>
          </Tooltip>
          <CourseProgressBar className={progressClassName} completed={completedCount} total={totalCount} />
        </div>

        <div className="relative">
          <Search aria-hidden className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            aria-label="Search lessons"
            className="pl-9 pr-9 focus-visible:ring-offset-0"
            placeholder="Search lessons…"
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          {isSearching && (
            <Button aria-label="Clear search"
              className="absolute right-1.5 top-1/2 flex h-7 w-7 -translate-y-1/2 items-center justify-center rounded text-muted-foreground transition-colors duration-fast hover:text-foreground"
              type="button"
              variant="unstyled"
              onClick={() => setQuery("")}
            >
              <X aria-hidden className="h-3.5 w-3.5" />
            </Button>
          )}
        </div>
      </div>

      <div ref={revealCurrent} className="focus-inset mt-3 flex flex-col gap-1 overflow-y-auto pb-4">
        {groupSections(course.sections).map(({ section, isGroupStart }) => {
          const sectionModules = isSearching
            ? section.modules.filter((m) => m.title.toLowerCase().includes(trimmed))
            : section.modules;

          if (isSearching && sectionModules.length === 0) return null;

          const sectionCompleted = section.modules.filter((m) => statusOf(m.id) === "completed").length;
          const chapterLocked = section.modules.every((m) => m.locked);
          const containsCurrent = section.modules.some((m) => m.id === currentModuleId);
          const onlyLesson = section.modules.length === 1 && section.modules[0].problems ? section.modules[0] : null;

          return (
            <div key={section.id}>
              {isGroupStart && (
                <p className="px-4 pb-1 pt-3 text-xs font-semibold uppercase tracking-widest text-muted-foreground">
                  {section.group_title}
                </p>
              )}
              {section.modules.length === 1 && !section.modules[0].problems ? (
                renderModule(sectionModules[0], section.title)
              ) : (
              <details className="group" open={isSearching || containsCurrent}>
                <summary className="flex cursor-pointer list-none items-start gap-2 px-4 py-2 text-sm font-semibold text-foreground transition-colors duration-fast hover:bg-muted">
                  <ChevronDown aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-180" />
{chapterLocked ? (
                    <span className="min-w-0 flex-1 break-words leading-snug">{section.title}</span>
                  ) : (
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <span className="min-w-0 flex-1 break-words leading-snug">{section.title}</span>
                      </TooltipTrigger>
                      <TooltipContent side="right">{section.title}</TooltipContent>
                    </Tooltip>
                  )}
                  {chapterLocked && (
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <Lock aria-label={LOCKED_MODULE_HINT} className="h-3 w-3 shrink-0 text-muted-foreground" />
                      </TooltipTrigger>
                      <TooltipContent side="right">{LOCKED_MODULE_HINT}</TooltipContent>
                    </Tooltip>
                  )}
                  <span className="shrink-0 text-xs font-normal text-muted-foreground">
                    {onlyLesson?.problems ? pluralize(onlyLesson.problems.length, "problem") : `${sectionCompleted}/${section.modules.length}`}
                  </span>
                </summary>

                {onlyLesson?.problems ? (
                  <ModuleProblemLinks
                    flat
                    href={isModuleLocked(onlyLesson) ? null : ROUTES.courseLearnModule(course.slug, onlyLesson.id)}
                    isCurrentLesson={onlyLesson.id === currentModuleId}
                    problems={onlyLesson.problems}
                    onNavigate={onNavigate}
                  />
                ) : (
                  <ul className="flex list-none flex-col">
                    {sectionModules.map((mod) => (
                      <li key={mod.id}>{renderModule(mod)}</li>
                    ))}
                  </ul>
                )}
              </details>
              )}
            </div>
          );
        })}

        {!hasMatches && (
          <p className="px-4 py-6 text-center text-sm text-muted-foreground">No lessons match &ldquo;{query}&rdquo;.</p>
        )}
      </div>
    </nav>
  );
}
