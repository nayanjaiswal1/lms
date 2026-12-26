import type { LedgerEntry, MentorSession } from "@/lib/server/sessions";
import type { HomeworkKind } from "@/lib/cohort/types";

export interface TutorClass {
  group_id: string;
  teachers: { id: string; name: string }[];
}

export interface TutorStudent {
  id: string;
  name: string;
  email: string;
  joined_at: string;
  classes_done: number;
  classes_missed: number;
  last_class_at: string | null;
  next_class_at: string | null;
  credits: number;
  homework_given: number;
  homework_done: number;
  homework_late: number;
  homework_to_check: number;
}

export interface TutorStudentPage {
  items: TutorStudent[];
  total: number;
  page_size: number;
}

export interface TutorStudentHomework {
  id: string;
  title: string;
  kind: HomeworkKind;
  due_at: string;
  max_points: number;
  opened_at: string | null;
  submitted_at: string | null;
  score: number | null;
}

export interface TutorStudentDetail {
  student: TutorStudent;
  classes: MentorSession[];
  homework: TutorStudentHomework[];
  ledger: LedgerEntry[];
}
