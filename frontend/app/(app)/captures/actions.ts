"use server";

import { revalidatePath } from "next/cache";

import { apiAction, apiUpload, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { Capture, PromoteCaptureInput } from "@/lib/server/captures";

export async function uploadCapturesAction(formData: FormData): Promise<ActionResult<Capture[]>> {
  const result = await apiUpload<Capture[]>("/api/captures", formData);
  if (result.ok) revalidatePath(ROUTES.CAPTURES);
  return result;
}

export async function createCapturesAction(items: string[]): Promise<ActionResult<Capture[]>> {
  const urls = items.filter((item) => item.startsWith("http://") || item.startsWith("https://"));
  const html = items.filter((item) => !urls.includes(item));
  const result = await apiAction<Capture[]>("POST", "/api/captures", { urls, html });
  if (result.ok) revalidatePath(ROUTES.CAPTURES);
  return result;
}

export async function retryCaptureAction(id: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/captures/${encodeURIComponent(id)}/retry`);
  if (result.ok) revalidatePath(ROUTES.CAPTURES);
  return result;
}

export async function dismissCaptureAction(id: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/captures/${encodeURIComponent(id)}/dismiss`);
  if (result.ok) revalidatePath(ROUTES.CAPTURES);
  return result;
}

export async function promoteCaptureAction(id: string, input: PromoteCaptureInput): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/captures/${encodeURIComponent(id)}/promote`, input);
  if (result.ok) revalidatePath(ROUTES.CAPTURES);
  return result;
}
