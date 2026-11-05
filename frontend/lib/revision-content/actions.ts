"use server";

import type { JSONContent } from "@tiptap/react";
import { apiAction, apiUpload } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";

export async function saveRevisionContentAction(courseID: string, content: JSONContent): Promise<ActionResult> {
  return apiAction("PUT", `/api/courses/${courseID}/revision-content`, { content });
}

// Images and PDFs go through the generic course upload endpoint (courses.edit).
export async function uploadRevisionFileAction(formData: FormData): Promise<ActionResult<{ url: string; storage_key: string }>> {
  return apiUpload<{ url: string; storage_key: string }>("/api/upload", formData);
}
