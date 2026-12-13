"use client";

import { CourseProgressBar } from "@/components/courses/course-progress-bar";
import { useLiveModuleStatus } from "@/components/courses/use-live-module-status";
import type { ModuleProgress } from "@/lib/server/courses";

interface LiveCourseProgressBarProps {
  moduleIds: string[];
  progress: ModuleProgress[];
  className?: string;
}

export function LiveCourseProgressBar({ moduleIds, progress, className }: LiveCourseProgressBarProps) {
  const statusOf = useLiveModuleStatus(moduleIds, progress);
  const completed = moduleIds.filter((id) => statusOf(id) === "completed").length;
  return <CourseProgressBar className={className} completed={completed} total={moduleIds.length} />;
}
