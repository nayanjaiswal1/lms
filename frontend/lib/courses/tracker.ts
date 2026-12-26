import { gatherGroups } from "@/lib/courses/section-groups";
import { ENGLISH } from "@/lib/i18n/translate";
import type { Translate } from "@/lib/i18n/translate";
import { moduleKind } from "@/lib/courses/module-types";
import type { ItemGroup } from "@/lib/paths/group-items";
import type { ProgressUpdate } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";
import type { CourseModule, CourseSection, ModuleProgress } from "@/lib/server/courses";
import { isDone } from "@/lib/paths/status";

const TICKABLE_TYPES: ReadonlySet<string> = new Set(["video", "pdf", "notes", "system_design"]);

export const NOT_TICKABLE_REASON: Record<string, string> = {
  lab: "Completes when you pass the lab",
  assessment: "Completes when you pass the assessment",
  auto: "Completes when you finish it",
  check: "Completes when you answer the knowledge check",
  attachedLab: "Completes when you finish the attached lab",
  locked: "Finish the earlier lessons to unlock this one",
};

export interface TrackerModule {
  id: string;
  type: string;
  hasLab: boolean;
  problemCount: number;
  tickable: boolean;
  reason: string | null;
  lockReason?: string;
}

const INLINE_CHECK = "```knowledge-check";

export function notTickableReason(m: CourseModule, checksOn = true): string | null {
  if (m.type === "lab") return NOT_TICKABLE_REASON.lab;
  if (m.type === "assessment") return NOT_TICKABLE_REASON.assessment;
  if (!TICKABLE_TYPES.has(m.type)) return NOT_TICKABLE_REASON.auto;
  if (m.lab_id && m.lab_is_required) return NOT_TICKABLE_REASON.attachedLab;
  if ((m.knowledge_check?.length ?? 0) > 0) return NOT_TICKABLE_REASON.check;
  if (checksOn && m.type === "notes" && m.content_body?.includes(INLINE_CHECK)) return NOT_TICKABLE_REASON.check;
  return null;
}

export function lockedIds(sections: CourseSection[], doneIds: ReadonlySet<string>, enforceSequential: boolean): Set<string> {
  const locked = new Set<string>();
  let closed = false;
  for (const m of sections.flatMap((s) => s.modules)) {
    if (m.lock_reason || (closed && enforceSequential)) locked.add(m.id);
    if (!doneIds.has(m.id) && (m.type !== "lab" || m.lab_is_required)) closed = true;
  }
  return locked;
}

function uniqueTitles(sections: CourseSection[]): string[] {
  const seen = new Map<string, number>();
  return sections.map((s) => {
    const n = (seen.get(s.title) ?? 0) + 1;
    seen.set(s.title, n);
    return n === 1 ? s.title : `${s.title} (${n})`;
  });
}

export function toTrackerItems(courseId: string, sections: CourseSection[], progress: ModuleProgress[]): PathItem[] {
  const done = new Set(progress.filter((p) => p.status === "completed").map((p) => p.module_id));
  const completedAt = new Map(progress.map((p) => [p.module_id, p.completed_at]));
  const titles = uniqueTitles(sections);
  return sections.flatMap((section, si) =>
    section.modules.map((m) => ({
      id: m.id,
      path_id: courseId,
      title: m.title,
      topic_tag: m.id,
      category: titles[si],
      difficulty: null,
      external_url: null,
      order_index: si * 10_000 + m.position,
      estimated_minutes: m.estimated_minutes,
      metadata: { type: moduleKind(m.type, Boolean(m.lab_id)) },
      status: done.has(m.id) ? ("known" as const) : ("new" as const),
      solved_at: completedAt.get(m.id) ?? null,
      revision_at: null,
      review_count: 0,
      reviews: [],
      notes: {},
      is_starred: false,
      no_revision: false,
      created_at: "",
    })),
  );
}

export function trackerModules(sections: CourseSection[], checksOn = true): Map<string, TrackerModule> {
  const out = new Map<string, TrackerModule>();
  for (const m of sections.flatMap((s) => s.modules)) {
    const reason = notTickableReason(m, checksOn);
    out.set(m.id, { id: m.id, type: m.type, hasLab: Boolean(m.lab_id), problemCount: m.problems?.length ?? 0, tickable: reason === null, reason, lockReason: m.lock_reason });
  }
  return out;
}

export function sectionGroups(sections: CourseSection[], visible: PathItem[]): ItemGroup[] {
  const titles = uniqueTitles(sections);
  const titleOf = new Map(sections.map((s, i) => [s, titles[i]]));
  const groups: ItemGroup[] = [];
  let lastHeading: string | null = null;
  gatherGroups(sections).forEach((section) => {
    const heading = section.group_title;
    const title = titleOf.get(section) ?? section.title;
    const rows = visible.filter((i) => i.category === title);
    if (rows.length === 0) return;
    groups.push({ label: title, items: rows, eyebrow: heading && heading !== lastHeading ? heading : undefined });
    lastHeading = heading;
  });
  return groups;
}

export function nextUp(sections: CourseSection[], doneIds: ReadonlySet<string>, locked: ReadonlySet<string>): CourseModule | null {
  return sections.flatMap((s) => s.modules).find((m) => !doneIds.has(m.id) && !locked.has(m.id)) ?? null;
}

export function minutesLeft(sections: CourseSection[], doneIds: ReadonlySet<string>): number {
  return sections.flatMap((s) => s.modules).reduce((sum, m) => (doneIds.has(m.id) ? sum : sum + (m.estimated_minutes ?? 0)), 0);
}

export function formatMinutes(totalMinutes: number, t: Translate["t"] = ENGLISH.t): string {
  if (totalMinutes <= 0) return t("Self-paced");
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  if (hours === 0) return t("{minutes}m", { minutes });
  return minutes === 0 ? t("{hours}h", { hours }) : t("{hours}h {minutes}m", { hours, minutes });
}

export function formatHours(hours: number, t?: Translate["t"]): string {
  return formatMinutes(Math.round(hours * 60), t);
}

export function courseDurationLabel(estimatedHours: number | null, moduleMinutes: number, t?: Translate["t"]): string {
  return moduleMinutes > 0 || !estimatedHours ? formatMinutes(moduleMinutes, t) : formatHours(estimatedHours, t);
}

export function answeredItem(courseId: string, moduleId: string, completed: boolean): PathItem {
  return {
    id: moduleId,
    path_id: courseId,
    title: "",
    topic_tag: moduleId,
    category: null,
    difficulty: null,
    external_url: null,
    order_index: 0,
    status: completed ? "known" : "new",
    solved_at: completed ? new Date().toISOString() : null,
    revision_at: null,
    review_count: 0,
    reviews: [],
    notes: {},
    is_starred: false,
    no_revision: false,
    created_at: "",
  };
}

export interface ModuleChange {
  moduleId: string;
  completed: boolean;
}

export function lastChanges(updates: ProgressUpdate[]): ModuleChange[] {
  const out = new Map<string, boolean>();
  for (const { topic_tag, ops } of updates) {
    const last = ops.findLast((op) => op.type === "status");
    if (last) out.set(topic_tag, isDone(last.status));
  }
  return [...out].map(([moduleId, completed]) => ({ moduleId, completed }));
}
