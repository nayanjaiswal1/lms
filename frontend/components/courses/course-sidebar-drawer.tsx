"use client";

import { useState } from "react";
import Link from "next/link";
import { ArrowLeft, ListTree, X } from "lucide-react";
import { CourseSidebar } from "@/components/courses/course-sidebar";
import { cn } from "@/lib/utils";
import type { CourseTree, ModuleProgress } from "@/lib/server/courses";
import ROUTES from "@/lib/routes";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useI18n } from "@/lib/i18n/context";
interface CourseSidebarDrawerProps {
  course: CourseTree;
  currentModuleId: string;
  currentModuleTitle: string;
  progress: ModuleProgress[];
  isEnrolled: boolean;
  anonymous?: boolean;
}

export function CourseSidebarDrawer({
  course,
  currentModuleId,
  currentModuleTitle,
  progress,
  isEnrolled,
  anonymous = false,
}: CourseSidebarDrawerProps) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);

  return (
    <>
      <div className="app-subheader -mx-4 flex items-center gap-3 border-b border-border bg-background/95 px-4 py-3 backdrop-blur-sm sm:-mx-6 sm:px-6 lg:hidden">
        <Link
          aria-label={t("Back to course overview")}
          className="touch-target -ms-2 flex shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors duration-fast hover:bg-muted hover:text-foreground"
          href={ROUTES.course(course.slug)}
        >
          <ArrowLeft aria-hidden className="h-5 w-5" />
        </Link>
        <span className="min-w-0 flex-1 truncate text-sm font-medium">{currentModuleTitle}</span>
        <Button aria-label={t("Open course contents")}
          className="touch-target flex shrink-0 items-center gap-1.5 rounded-md border border-border px-3 text-xs font-medium transition-colors duration-fast hover:bg-muted"
          variant="unstyled"
          onClick={() => setOpen(true)}
        >
          <ListTree aria-hidden className="h-4 w-4" />
          {t("Contents")}
        </Button>
      </div>

      {open && (
        <Button aria-label={t("Close course contents")}
          className="sidebar-drawer-backdrop"
          type="button"
          variant="unstyled"
          onClick={() => setOpen(false)}
        />
      )}

      <aside
        aria-hidden={!open}
        aria-label={t("Course contents")}
        className={cn(
          "fixed inset-y-0 end-0 z-modal flex w-72 sidebar-drawer-right flex-col border-s border-sidebar-border bg-sidebar transition-transform duration-normal ease-smooth lg:hidden",
          "safe-top safe-bottom safe-right",
          open ? "translate-x-0" : "translate-x-full rtl:-translate-x-full",
        )}
        inert={!open}
      >
        <div className="flex-between border-b border-sidebar-border px-4 py-4">
          <span className="text-sm font-semibold">{t("Course contents")}</span>
          <Button aria-label={t("Close course contents")}
            className="touch-target flex items-center justify-center rounded-md transition-colors duration-fast hover:bg-accent/60"
            variant="unstyled"
            onClick={() => setOpen(false)}
          >
            <X aria-hidden className="h-5 w-5" />
          </Button>
        </div>
        <CourseSidebar
          anonymous={anonymous}
          course={course}
          currentModuleId={currentModuleId}
          isEnrolled={isEnrolled}
          progress={progress}
          onNavigate={() => setOpen(false)}
        />
      </aside>
    </>
  );
}
