"use server";

import { revalidatePath } from "next/cache";
import { z } from "zod";
import { apiAction } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { MAX_BODY, MAX_SECTION_OPS, MAX_TITLE, NOTEBOOK_GROUPS, NOTEBOOK_VIEWS, SECTION_KINDS } from "@/lib/learning/notebook";
import { EVENT_STATUSES } from "@/lib/learning/timeline";

type Result = { ok: boolean; error?: string };

const MAX_EDITS = 100;

const editsSchema = z
  .array(
    z.strictObject({
      concept: z.string().min(1),
      point: z.string().min(1),
      op: z.enum(["reset", "known", "suppress", "relabel"]),
      label: z.string().trim().min(1).max(200).optional(),
    }),
  )
  .min(1)
  .max(MAX_EDITS);

export type PointEdit = z.infer<typeof editsSchema>[number];

export async function editKnowledgePointsAction(edits: PointEdit[]): Promise<{ ok: boolean; error?: string }> {
  const parsed = editsSchema.safeParse(edits);
  if (!parsed.success) return { ok: false, error: "Those changes are not valid." };
  const result = await apiAction("PATCH", "/api/knowledge/points", { edits: parsed.data });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your changes." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true };
}

const kind = z.enum(SECTION_KINDS.map((k) => k.value) as [string, ...string[]]);
const title = z.string().trim().min(1).max(MAX_TITLE);
const body = z.string().trim().min(1).max(MAX_BODY);
const id = z.string().uuid();

const batchSchema = z.strictObject({
  edits: z.array(z.strictObject({ id, kind: kind.optional(), title: title.optional(), body: body.optional() })).max(MAX_SECTION_OPS),
  delete: z.array(id).max(MAX_SECTION_OPS),
  order: z.array(id).max(MAX_SECTION_OPS),
});
const sectionSchema = z.strictObject({ kind, title, body });
const prefsSchema = z.strictObject({ view: z.enum(NOTEBOOK_VIEWS), group: z.enum(NOTEBOOK_GROUPS) });

const statusSchema = z.strictObject({ id, at: z.string().datetime({ offset: true }), status: z.enum(EVENT_STATUSES) });

const sectionsPath = (concept: string) => `/api/concepts/${encodeURIComponent(concept)}/sections`;

export async function editSectionsAction(concept: string, batch: z.input<typeof batchSchema>): Promise<Result> {
  const parsed = batchSchema.safeParse(batch);
  if (!parsed.success) return { ok: false, error: "Those changes are not valid." };
  const result = await apiAction("PATCH", sectionsPath(concept), parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your changes." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true };
}

export async function addSectionAction(concept: string, section: z.input<typeof sectionSchema>): Promise<Result> {
  const parsed = sectionSchema.safeParse(section);
  if (!parsed.success) return { ok: false, error: "Give the block a title and some text." };
  const result = await apiAction("POST", sectionsPath(concept), parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't add the block." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true };
}

export async function saveNotebookPrefsAction(prefs: z.input<typeof prefsSchema>): Promise<Result> {
  const parsed = prefsSchema.safeParse(prefs);
  if (!parsed.success) return { ok: false, error: "Those settings are not valid." };
  const result = await apiAction("PUT", "/api/concepts/preferences", parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your settings." };
  return { ok: true };
}

export async function setEventStatusAction(input: z.input<typeof statusSchema>): Promise<Result & { id?: string }> {
  const parsed = statusSchema.safeParse(input);
  if (!parsed.success) return { ok: false, error: "That status is not valid." };
  const { id: eventId, at, status } = parsed.data;
  const query = new URLSearchParams({ scope: "single", occurrence_starts_at: at });
  const result = await apiAction<{ id: string }>("PATCH", `/api/calendar/events/${eventId}?${query}`, { status });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save the status." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS);
  return { ok: true, id: result.data?.id ?? eventId };
}

const restructureSchema = z.strictObject({
  op: z.enum(["rename_subject", "rename_topic", "move_topic", "delete_topic"]),
  subject: z.string().trim().max(80).optional(),
  topic: z.string().trim().max(80).optional(),
  to_subject: z.string().trim().max(80).optional(),
  to_topic: z.string().trim().max(80).optional(),
});

export async function restructureNotebookAction(req: z.input<typeof restructureSchema>): Promise<Result & { label?: string }> {
  const parsed = restructureSchema.safeParse(req);
  if (!parsed.success) return { ok: false, error: "Give it a name first." };
  const result = await apiAction<{ label: string }>("POST", "/api/notebook/restructure", parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't change the notebook." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true, label: result.data?.label };
}

export async function undoNotebookAction(): Promise<Result> {
  const result = await apiAction("POST", "/api/notebook/undo");
  if (!result.ok) return { ok: false, error: result.error ?? "Nothing to undo." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true };
}

export async function mergeDuplicatesAction(): Promise<Result & { removed?: number }> {
  const result = await apiAction<{ removed: number }>("POST", "/api/learning/questions/merge-duplicates");
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't merge the duplicates." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true, removed: result.data?.removed ?? 0 };
}
