import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";
import type { ActionItem, AdmissionForm, Application, AttendanceRow, Gradebook, Homework, HomeworkDetail, OpenAdmission, Recipient, ShowcaseItem, Submission } from "./types";

export async function getHomework(groupId: string): Promise<Homework[]> {
  return (await apiGet<{ items: Homework[] }>(`/api/groups/${groupId}/homework`)).items;
}

export function getHomeworkDetail(groupId: string, id: string): Promise<HomeworkDetail> {
  return apiGet<HomeworkDetail>(`/api/groups/${groupId}/homework/${id}`);
}

export async function getSubmissions(groupId: string, id: string): Promise<Submission[]> {
  return (await apiGet<{ items: Submission[] }>(`/api/groups/${groupId}/homework/${id}/submissions`)).items;
}

export async function getRecipients(groupId: string, id: string): Promise<Recipient[]> {
  return (await apiGet<{ items: Recipient[] }>(`/api/groups/${groupId}/homework/${id}/recipients`)).items;
}

export function getGradebook(groupId: string): Promise<Gradebook> {
  return apiGet<Gradebook>(`/api/groups/${groupId}/grades`);
}

export function getAttendance(groupId: string, sessionId: string): Promise<{ items: AttendanceRow[]; can_mark: boolean }> {
  return apiGet(`/api/groups/${groupId}/sessions/${sessionId}/attendance`);
}

export function getAdmissionForm(groupId: string): Promise<AdmissionForm> {
  return apiGet<AdmissionForm>(`/api/groups/${groupId}/admissions`);
}

export function getApplications(groupId: string, filter: { status?: string; q?: string; page?: string }): Promise<{ items: Application[]; total: number; page_size: number }> {
  const query = new URLSearchParams(Object.entries(filter).filter((e): e is [string, string] => Boolean(e[1])));
  return apiGet(`/api/groups/${groupId}/applications?${query}`);
}

export async function getOpenAdmissions(): Promise<OpenAdmission[]> {
  return (await apiGet<{ items: OpenAdmission[] }>("/api/admissions")).items;
}

export function getApplicantForm(groupId: string): Promise<AdmissionForm> {
  return apiGet<AdmissionForm>(`/api/admissions/${groupId}`);
}

export async function getSessionActionItems(sessionId: string): Promise<ActionItem[]> {
  return (await apiGet<{ items: ActionItem[] }>(`/api/mentor-sessions/${sessionId}/action-items`)).items;
}

export async function getMyActionItems(): Promise<ActionItem[]> {
  return (await apiGet<{ items: ActionItem[] }>("/api/me/action-items")).items;
}

export function getShowcase(orgSlug: string): Promise<{ org_name: string; items: ShowcaseItem[] }> {
  return apiGetPublic(`/api/public/showcase/${encodeURIComponent(orgSlug)}`, { revalidate: 300 });
}
