import "server-only";

import { notFound } from "next/navigation";
import { ORG_TYPE } from "@/lib/constants";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { apiGet } from "@/lib/server/api";
import type { TutorClass, TutorStudent, TutorStudentDetail, TutorStudentPage } from "./types";

export async function isTutorOrg(): Promise<boolean> {
  return (await getCurrentOrgType()) === ORG_TYPE.TUTOR;
}

export async function requireTutorOrg(): Promise<void> {
  if (!(await isTutorOrg())) notFound();
}

export function getTutorClass(): Promise<TutorClass> {
  return apiGet<TutorClass>("/api/tutor/class");
}

export function getTutorStudents(q: string, page: number): Promise<TutorStudentPage> {
  return apiGet<TutorStudentPage>(`/api/tutor/students?${new URLSearchParams({ q, page: String(page) })}`);
}

export async function getAllTutorStudents(): Promise<TutorStudent[]> {
  const first = await getTutorStudents("", 1);
  const pages = Math.ceil(first.total / first.page_size);
  const rest = await Promise.all(Array.from({ length: Math.max(0, pages - 1) }, (_, i) => getTutorStudents("", i + 2)));
  return [first, ...rest].flatMap((p) => p.items);
}

export function getTutorStudent(id: string): Promise<TutorStudentDetail> {
  return apiGet<TutorStudentDetail>(`/api/tutor/students/${id}`);
}
