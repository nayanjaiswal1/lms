"use server";

import { apiAction, type ActionResult } from "@/lib/server/api";
import type { ManagedVideo, VideoUpload, VideoUploadTicket } from "@/lib/courses/video";

export async function getManagedVideoAction(moduleId: string): Promise<ActionResult<ManagedVideo>> {
  return apiAction<ManagedVideo>("GET", `/api/modules/${moduleId}/video/manage`);
}

export async function startVideoUploadAction(
  moduleId: string,
  input: { mime_type: string; size_bytes: number; duration_seconds: number },
): Promise<ActionResult<VideoUploadTicket>> {
  return apiAction<VideoUploadTicket>("POST", `/api/modules/${moduleId}/video/uploads`, input);
}

export async function completeVideoUploadAction(moduleId: string, uploadId: string): Promise<ActionResult<VideoUpload>> {
  return apiAction<VideoUpload>("POST", `/api/modules/${moduleId}/video/uploads/${uploadId}/complete`);
}

export async function saveCaptionAction(moduleId: string, language: string, input: { label: string; content: string }): Promise<ActionResult> {
  return apiAction("PUT", `/api/modules/${moduleId}/video/captions/${encodeURIComponent(language)}`, input);
}

export async function deleteCaptionAction(moduleId: string, language: string): Promise<ActionResult> {
  return apiAction("DELETE", `/api/modules/${moduleId}/video/captions/${encodeURIComponent(language)}`);
}
