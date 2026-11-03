"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiUpload, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

export async function assignCourseAction(groupId: string, courseId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/groups/${groupId}/courses`, { course_id: courseId });
  if (result.ok) revalidatePath(ROUTES.groupTab(groupId, "courses"));
  return result;
}

export async function unassignCourseAction(groupId: string, courseId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/groups/${groupId}/courses/${courseId}`);
  if (result.ok) revalidatePath(ROUTES.groupTab(groupId, "courses"));
  return result;
}

export async function addGroupMentorAction(groupId: string, userId: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/groups/${groupId}/mentors`, { user_id: userId });
  if (result.ok) revalidatePath(ROUTES.group(groupId));
  return result;
}

export async function removeGroupMentorAction(groupId: string, userId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/groups/${groupId}/mentors/${userId}`);
  if (result.ok) revalidatePath(ROUTES.group(groupId));
  return result;
}

export async function setGroupMemberRoleAction(groupId: string, userId: string, role: "student" | "mentor"): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/groups/${groupId}/members/${userId}/role`, { role });
  if (result.ok) revalidatePath(ROUTES.group(groupId));
  return result;
}

export async function uploadGroupImageAction(
  groupId: string,
  formData: FormData,
): Promise<ActionResult<{ image_url: string }>> {
  const file = formData.get("avatar") as File | null;
  if (!file) return { error: "No image selected." };

  const body = new FormData();
  body.append("image", file);

  const result = await apiUpload<{ image_url: string }>(`/api/groups/${groupId}/image`, body);
  if (!result.ok) return { error: result.error ?? "Failed to upload image." };
  revalidatePath(ROUTES.GROUPS);
  revalidatePath(ROUTES.group(groupId));
  return { ok: true, data: result.data };
}

export async function deleteGroupImageAction(groupId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/groups/${groupId}/image`);
  if (result.ok) {
    revalidatePath(ROUTES.GROUPS);
    revalidatePath(ROUTES.group(groupId));
  }
  return result;
}
