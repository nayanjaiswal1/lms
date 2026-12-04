import { FOCUS_IN_PROGRESS_LIMIT } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import type { Enrollment } from "@/lib/server/courses";
import type { UserPathSummary } from "@/lib/server/paths";

export type LoadItemKind = "course" | "path";

export interface LoadItem {
  kind: LoadItemKind;
  id: string;
  title: string;
  href: string;
  pct: number;
  pause: "archive" | "untrack" | null;
}

export interface LearningLoad {
  items: LoadItem[];
  remind: boolean;
}

export function buildLoadItems(enrollments: Enrollment[], tracked: UserPathSummary[]): LoadItem[] {
  const courses: LoadItem[] = enrollments
    .filter((e) => !e.completed_at && (e.progress.total === 0 || e.progress.completed < e.progress.total))
    .map((e) => ({ kind: "course", id: e.course.id, title: e.course.title, href: ROUTES.courseLearn(e.course.slug), pct: Math.round(e.progress.pct), pause: null }));
  const paths: LoadItem[] = tracked.flatMap((p): LoadItem[] => {
    if (p.status !== "active" || p.item_count === 0 || p.solved_count >= p.item_count) return [];
    return [{
      kind: "path",
      id: p.id,
      title: p.name,
      href: ROUTES.learningPath(p.slug),
      pct: Math.round((p.solved_count / p.item_count) * 100),
      pause: p.role === "subscriber" ? "untrack" : "archive",
    }];
  });
  return [...courses, ...paths].sort((a, b) => b.pct - a.pct);
}

export function wouldOverload(load: LearningLoad): boolean {
  return load.remind && load.items.length >= FOCUS_IN_PROGRESS_LIMIT;
}

export function isOverloaded(load: LearningLoad): boolean {
  return load.remind && load.items.length > FOCUS_IN_PROGRESS_LIMIT;
}
