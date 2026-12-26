"use server"

import { revalidatePath } from "next/cache"
import type { Page } from "@nayanjaiswal1/kit/lib/pagination"
import type { LabAttachment, LabRecording, RecordingControl, SharingDecision, WatchableSession } from "@/lib/labs/sharing"
import ROUTES from "@/lib/routes"
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api"

const attachment = (id: string) => `/api/labs/attachments/${encodeURIComponent(id)}`
const session = (id: string) => `/api/labs/sessions/${encodeURIComponent(id)}`

export async function requestAttachmentAction(sessionId: string): Promise<ActionResult<LabAttachment>> {
  return apiAction<LabAttachment>("POST", `${session(sessionId)}/attachments`)
}

export async function decideAttachmentAction(id: string, decision: SharingDecision): Promise<ActionResult<LabAttachment>> {
  return apiAction<LabAttachment>("POST", `${attachment(id)}/decisions/${decision}`)
}

export async function leaveAttachmentAction(id: string): Promise<ActionResult<LabAttachment>> {
  return apiAction<LabAttachment>("POST", `${attachment(id)}/leave`)
}

export async function mintAttachTokenAction(id: string): Promise<ActionResult<{ attach_token: string }>> {
  return apiAction<{ attach_token: string }>("POST", `${attachment(id)}/ws-token`)
}

export async function setRecordingAction(sessionId: string, on: boolean): Promise<ActionResult<RecordingControl>> {
  return apiAction<RecordingControl>("PUT", `${session(sessionId)}/recording`, { on })
}

export async function deleteRecordingAction(id: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/labs/recordings/${encodeURIComponent(id)}`)
  if (result.ok) revalidatePath(ROUTES.LAB_RECORDINGS)
  return result
}

export async function loadWatchableSessionsAction(cursor: string): Promise<ActionResult<Page<WatchableSession>>> {
  return apiActionPage<WatchableSession>("/api/labs/attach/sessions", cursor)
}

export async function loadMyRecordingsAction(cursor: string): Promise<ActionResult<Page<LabRecording>>> {
  return apiActionPage<LabRecording>("/api/labs/recordings", cursor)
}

export async function loadLearnerRecordingsAction(cursor: string): Promise<ActionResult<Page<LabRecording>>> {
  return apiActionPage<LabRecording>("/api/labs/attach/recordings", cursor)
}
