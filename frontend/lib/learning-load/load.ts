import { FOCUS_IN_PROGRESS_LIMIT } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import type { Enrollment } from "@/lib/server/courses";
import type { UserPathSummary } from "@/lib/server/paths";

// What counts as "in progress" for the too-many-at-once reminder. Shared by the enroll/follow
// dialog (via getLearningLoadAction) and the dashboard note, so both count the same things.

export type LoadItemKind = "course" | "roadmap" | "list";

export interface LoadItem {
  kind: LoadItemKind;
  id: string;
  title: string;
  href: string;
  pct: number;
  /** Roadmaps archive (and reactivate later); subscribed lists untrack. Both keep progress. Courses can't pause. */
  pause: "archive" | "untrack" | null;
}

export interface LearningLoad {
  /** Nearest to done first. */
  items: LoadItem[];
  /** False once the learner chose "Don't show this again" (ui_prefs.focus_nudge = "off"). */
  remind: boolean;
}

export function buildLoadItems(enrollments: Enrollment[], tracked: UserPathSummary[]): LoadItem[] {
  const courses: LoadItem[] = enrollments
    .filter((e) => !e.completed_at && (e.progress.total === 0 || e.progress.completed < e.progress.total))
    .map((e) => ({ kind: "course", id: e.course.id, title: e.course.title, href: ROUTES.courseLearn(e.course.slug), pct: Math.round(e.progress.pct), pause: null }));
  const paths: LoadItem[] = tracked.flatMap((p): LoadItem[] => {
    if (p.kind === "roadmap") {
      return p.status === "active"
        ? [{ kind: "roadmap", id: p.id, title: p.name, href: ROUTES.learningPath(p.slug), pct: Math.round(p.progress_pct ?? 0), pause: "archive" }]
        : [];
    }
    if (p.item_count === 0 || p.solved_count >= p.item_count) return [];
    return [{
      kind: "list",
      id: p.id,
      title: p.name,
      href: ROUTES.learningPath(p.slug),
      pct: Math.round((p.solved_count / p.item_count) * 100),
      pause: p.role === "subscriber" ? "untrack" : null,
    }];
  });
  return [...courses, ...paths].sort((a, b) => b.pct - a.pct);
}

/** Starting one more would go past the limit. */
export function wouldOverload(load: LearningLoad): boolean {
  return load.remind && load.items.length >= FOCUS_IN_PROGRESS_LIMIT;
}

/** Already past the limit (dashboard note). */
export function isOverloaded(load: LearningLoad): boolean {
  return load.remind && load.items.length > FOCUS_IN_PROGRESS_LIMIT;
}
