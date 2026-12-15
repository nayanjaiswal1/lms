"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { apiAction, type ActionResult } from "@/lib/server/api";
import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import { revalidatePath } from "next/cache";
import ROUTES from "@/lib/routes";

export interface Nominee {
  name: string;
  relationship: string;
  contact: string;
}

export interface PrivacySettingsData {
  ai_consent: boolean;
  ai_consent_at: string | null;
  nominee: Nominee | null;
}

export interface NomineeState {
  error?: string;
  fieldErrors?: Partial<Record<keyof Nominee, string>>;
  values?: Nominee;
  saved?: boolean;
}

export interface StepUp {
  password: string;
  code: string;
}

export async function exportMyDataAction(stepUp: StepUp): Promise<ActionResult<Record<string, unknown>>> {
  return apiAction<Record<string, unknown>>("POST", "/api/privacy/export", stepUp);
}

export async function deleteMyAccountAction(stepUp: StepUp): Promise<ActionResult> {
  const result = await apiAction("POST", "/api/privacy/delete-account", stepUp);
  if (result.error) return result;

  const store = await cookies();
  store.delete("access_token");
  store.delete("refresh_token");
  store.delete("csrf_token");

  redirect(ROUTES.HOME);
}

export async function setAiConsentAction(consent: boolean): Promise<ActionResult<PrivacySettingsData>> {
  const result = await apiAction<PrivacySettingsData>("PUT", "/api/privacy/ai-consent", { consent });
  if (!result.error) revalidatePath(ROUTES.SETTINGS_PRIVACY);
  return result;
}

export async function saveNomineeAction(_previous: NomineeState, formData: FormData): Promise<NomineeState> {
  const field = (key: string) => formString(formData, key).trim();
  const nominee = { name: field("name"), relationship: field("relationship"), contact: field("contact") };
  const result = await apiAction<PrivacySettingsData>("PUT", "/api/privacy/nominee", { nominee });
  if (result.fieldErrors) return { fieldErrors: result.fieldErrors, values: nominee };
  if (result.error) return { error: result.error, values: nominee };
  revalidatePath(ROUTES.SETTINGS_PRIVACY);
  return { saved: true, values: nominee };
}

export interface TutorMemory {
  enabled: boolean;
  summary: string;
  weak_topics: string[];
  updated_at: string | null;
}

export async function setTutorMemoryEnabledAction(enabled: boolean): Promise<ActionResult<TutorMemory>> {
  const result = await apiAction<TutorMemory>("PUT", "/api/tutor/memory", { enabled });
  if (!result.error) revalidatePath(ROUTES.SETTINGS_PRIVACY);
  return result;
}

export async function clearTutorMemoryAction(): Promise<ActionResult<TutorMemory>> {
  const result = await apiAction<TutorMemory>("DELETE", "/api/tutor/memory");
  if (!result.error) revalidatePath(ROUTES.SETTINGS_PRIVACY);
  return result;
}
