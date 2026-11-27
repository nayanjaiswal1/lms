import type { ItemGroup } from "@/lib/paths/group-items";
import type { ProgressUpdate } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";
import type { CourseModule, CourseSection, ModuleProgress } from "@/lib/server/courses";

// Mirrors backend/internal/courses (clientCompletableModuleTypes): lab and assessment modules complete only through a
// server-checked pass, so the overview never offers a tick for them.
const TICKABLE_TYPES: ReadonlySet<string> = new Set(["video", "pdf", "notes", "system_design"]);

export const NOT_TICKABLE_REASON: Record<string, string> = {
  lab: "Completes when you pass the lab",
  assessment: "Completes when you pass the assessment",
  auto: "Completes when you finish it",
  check: "Completes when you answer the knowledge check",
  attachedLab: "Completes when you finish the attached lab",
  locked: "Finish the earlier lessons to unlock this one",
};

/** What a row needs beyond the shared item shape. */
export interface TrackerModule {
  id: string;
  type: string;
  /** A lab is attached to this module. */
  hasLab: boolean;
  /** Practice problems inside a coding lesson; 0 elsewhere. */
  problemCount: number;
  tickable: boolean;
  /** Why the row has no tick, when it has none. */
  reason: string | null;
}

/** Why a learner cannot tick this module from the overview; null when they can. */
export function notTickableReason(m: CourseModule): string | null {
  if (m.type === "lab") return NOT_TICKABLE_REASON.lab;
  if (m.type === "assessment") return NOT_TICKABLE_REASON.assessment;
  if (!TICKABLE_TYPES.has(m.type)) return NOT_TICKABLE_REASON.auto;
  if (m.lab_id && m.lab_is_required) return NOT_TICKABLE_REASON.attachedLab;
  if ((m.knowledge_check?.length ?? 0) > 0) return NOT_TICKABLE_REASON.check;
  return null;
}

/** Same rule as the backend's lockTree: after the first unfinished required module, everything is locked. */
export function lockedIds(sections: CourseSection[], doneIds: ReadonlySet<string>, enforceSequential: boolean): Set<string> {
  const locked = new Set<string>();
  if (!enforceSequential) return locked;
  let closed = false;
  for (const m of sections.flatMap((s) => s.modules)) {
    if (closed) locked.add(m.id);
    if (!doneIds.has(m.id) && (m.type !== "lab" || m.lab_is_required)) closed = true;
  }
  return locked;
}

/** Section titles can repeat across a group; the accordion keys on the title, so repeats get a number. */
function uniqueTitles(sections: CourseSection[]): string[] {
  const seen = new Map<string, number>();
  return sections.map((s) => {
    const n = (seen.get(s.title) ?? 0) + 1;
    seen.set(s.title, n);
    return n === 1 ? s.title : `${s.title} (${n})`;
  });
}

/**
 * The course's modules as the items the paths page lists: the module id is the key, the section is the category,
 * and completed modules are "done". Everything the paths page tracks beyond that stays at its empty value.
 */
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
      metadata: { type: m.type },
      status: done.has(m.id) ? ("done" as const) : ("todo" as const),
      solved_at: completedAt.get(m.id) ?? null,
      revision_at: null,
      review_count: 0,
      reviews: [],
      notes: {},
      is_starred: false,
      no_revision: false,
      solved_elsewhere: false,
      created_at: "",
    })),
  );
}

/** Per-module extras the row needs, by module id. */
export function trackerModules(sections: CourseSection[]): Map<string, TrackerModule> {
  const out = new Map<string, TrackerModule>();
  for (const m of sections.flatMap((s) => s.modules)) {
    const reason = notTickableReason(m);
    out.set(m.id, { id: m.id, type: m.type, hasLab: Boolean(m.lab_id), problemCount: m.problems?.length ?? 0, tickable: reason === null, reason });
  }
  return out;
}

/** The sections that still have rows after filtering, in course order; a "group_title" heading sits on the first of each run. */
export function sectionGroups(sections: CourseSection[], visible: PathItem[]): ItemGroup[] {
  const titles = uniqueTitles(sections);
  const groups: ItemGroup[] = [];
  let lastHeading: string | null = null;
  sections.forEach((section, si) => {
    const heading = section.group_title;
    const rows = visible.filter((i) => i.category === titles[si]);
    if (rows.length === 0) return;
    groups.push({ label: titles[si], items: rows, eyebrow: heading && heading !== lastHeading ? heading : undefined });
    lastHeading = heading;
  });
  return groups;
}

/** The first module the learner can open that is not done yet. */
export function nextUp(sections: CourseSection[], doneIds: ReadonlySet<string>, locked: ReadonlySet<string>): CourseModule | null {
  return sections.flatMap((s) => s.modules).find((m) => !doneIds.has(m.id) && !locked.has(m.id)) ?? null;
}

export function minutesLeft(sections: CourseSection[], doneIds: ReadonlySet<string>): number {
  return sections.flatMap((s) => s.modules).reduce((sum, m) => (doneIds.has(m.id) ? sum : sum + (m.estimated_minutes ?? 0)), 0);
}

/** "1h 20m", "45m"; "Self-paced" when there is no time to show. */
export function formatMinutes(totalMinutes: number): string {
  if (totalMinutes <= 0) return "Self-paced";
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  if (hours === 0) return `${minutes}m`;
  return minutes === 0 ? `${hours}h` : `${hours}h ${minutes}m`;
}

/**
 * What the server now holds for a module just saved, in the shape the save queue keeps on screen until the refreshed
 * page arrives. Only the progress fields are read from it.
 */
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
    status: completed ? "done" : "todo",
    solved_at: completed ? new Date().toISOString() : null,
    revision_at: null,
    review_count: 0,
    reviews: [],
    notes: {},
    is_starred: false,
    no_revision: false,
    solved_elsewhere: false,
    created_at: "",
  };
}

export interface ModuleChange {
  moduleId: string;
  completed: boolean;
}

/** One change per module: the last tick or untick it got, in the order the modules were first touched. */
export function lastChanges(updates: ProgressUpdate[]): ModuleChange[] {
  const out = new Map<string, boolean>();
  for (const { topic_tag, ops } of updates) {
    const last = ops.findLast((op) => op.type === "status");
    if (last) out.set(topic_tag, last.status === "done");
  }
  return [...out].map(([moduleId, completed]) => ({ moduleId, completed }));
}
