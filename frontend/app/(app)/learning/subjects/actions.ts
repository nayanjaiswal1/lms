"use server";

import { revalidatePath } from "next/cache";
import { z } from "zod";
import { apiAction } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { MAX_BODY, MAX_SECTION_OPS, MAX_TITLE, NOTEBOOK_GROUPS, NOTEBOOK_VIEWS, SECTION_KINDS } from "@/lib/learning/notebook";

type Result = { ok: boolean; error?: string };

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

const sectionsPath = (concept: string) => `/api/concepts/${encodeURIComponent(concept)}/sections`;

/** Applies a debounced batch of edits, deletes and a new order in one request (one transaction on the server). */
export async function editSectionsAction(concept: string, batch: z.input<typeof batchSchema>): Promise<Result> {
  const parsed = batchSchema.safeParse(batch);
  if (!parsed.success) return { ok: false, error: "Those changes are not valid." };
  const result = await apiAction("PATCH", sectionsPath(concept), parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your changes." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true };
}

/** Adds one block to the concept's page. */
export async function addSectionAction(concept: string, section: z.input<typeof sectionSchema>): Promise<Result> {
  const parsed = sectionSchema.safeParse(section);
  if (!parsed.success) return { ok: false, error: "Give the block a title and some text." };
  const result = await apiAction("POST", sectionsPath(concept), parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't add the block." };
  revalidatePath(ROUTES.LEARNING_SUBJECTS, "layout");
  return { ok: true };
}

/** Saves the learner's view and grouping on the account. */
export async function saveNotebookPrefsAction(prefs: z.input<typeof prefsSchema>): Promise<Result> {
  const parsed = prefsSchema.safeParse(prefs);
  if (!parsed.success) return { ok: false, error: "Those settings are not valid." };
  const result = await apiAction("PUT", "/api/concepts/preferences", parsed.data);
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your settings." };
  return { ok: true };
}
