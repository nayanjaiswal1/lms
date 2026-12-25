export type HomeworkKind = "assignment" | "project" | "material";

export const HOMEWORK_KIND_LABEL: Record<HomeworkKind, string> = {
  assignment: "Assignment",
  project: "Project",
  material: "Link or material",
};

export interface Homework {
  id: string;
  title: string;
  instructions: string;
  kind: HomeworkKind;
  max_points: number;
  due_at: string;
  allow_late: boolean;
  late_penalty_percent: number;
  peer_review_required: boolean;
  min_peer_reviews: number;
  peer_allocated_at: string | null;
  submitted: number;
  graded: number;
  my_submitted_at: string | null;
  my_score: number | null;
  my_opened_at: string | null;
  student_ids: string[];
  assigned: number;
  opened: number;
}

export interface Recipient {
  user_id: string;
  name: string;
  opened_at: string | null;
  submitted_at: string | null;
  graded_at: string | null;
}

export type HomeworkInput = Pick<
  Homework,
  "title" | "instructions" | "kind" | "max_points" | "due_at" | "allow_late" | "late_penalty_percent" | "peer_review_required" | "min_peer_reviews" | "student_ids"
>;

export interface Submission {
  id: string;
  user_id: string;
  name: string;
  body: string;
  link_url: string | null;
  submitted_at: string;
  is_late: boolean;
  raw_score: number | null;
  score: number | null;
  feedback: string | null;
  graded_at: string | null;
  showcase_requested: boolean;
  showcase_approved: boolean;
  peer_rating: number | null;
  peer_done: number;
  peer_total: number;
}

export interface ReviewTask {
  id: string;
  body: string;
  link_url: string | null;
  rating: number | null;
  feedback: string | null;
  reviewed_at: string | null;
}

export interface ReceivedReview {
  id: string;
  rating: number;
  feedback: string | null;
  is_helpful: boolean | null;
}

export interface HomeworkDetail {
  homework: Homework;
  submission: Submission | null;
  to_review: ReviewTask[];
  received: ReceivedReview[];
}

export interface ShowcaseItem {
  id: string;
  title: string;
  author: string;
  summary: string;
  link_url: string | null;
  group: string;
  submitted_at: string;
}

export type AttendanceStatus = "present" | "late" | "partial" | "absent" | "excused";

export interface AttendanceRow {
  user_id: string;
  name: string;
  joined_at: string | null;
  left_at: string | null;
  override: AttendanceStatus | null;
  status: AttendanceStatus | "";
}

export interface Grading {
  assignments: number;
  quizzes: number;
  attendance: number;
  projects: number;
  pass_mark: number;
  late_after_minutes: number;
  min_attended_percent: number;
}

export type RiskFlag = "low_grade" | "low_attendance" | "behind" | "inactive";

export interface StudentGrade {
  user_id: string;
  name: string;
  assignments: number | null;
  quizzes: number | null;
  attendance: number | null;
  projects: number | null;
  final: number | null;
  passed: boolean | null;
  progress: number | null;
  expected: number | null;
  last_active_on: string | null;
  risks: RiskFlag[];
}

export interface Gradebook {
  grading: Grading;
  items: StudentGrade[];
  is_staff: boolean;
}

export interface FormQuestion {
  id: string;
  prompt: string;
  type: "mcq" | "text";
  options: string[] | null;
  correct?: string;
  required: boolean;
  points: number;
}

export interface AdmissionForm {
  is_open: boolean;
  closes_at: string | null;
  intro: string;
  questions: FormQuestion[];
  pass_threshold: number | null;
}

export type ApplicationStatus = "pending" | "accepted" | "waitlisted" | "rejected" | "withdrawn";

export interface Application {
  id: string;
  user_id: string;
  name: string;
  email: string;
  motivation: string;
  questions: FormQuestion[];
  answers: Record<string, string>;
  points: Record<string, number>;
  score: number | null;
  suggested: "accepted" | "waitlisted" | null;
  status: ApplicationStatus;
  decision_note: string | null;
  applied_at: string;
}

export interface OpenAdmission {
  group_id: string;
  name: string;
  description: string | null;
  intro: string;
  starts_at: string | null;
  closes_at: string | null;
  my_status: ApplicationStatus | null;
  my_note: string | null;
  is_open: boolean;
}

export interface ActionItem {
  id: string;
  session_id: string;
  session_title: string;
  owner_id: string;
  owner_name: string;
  description: string;
  due_on: string | null;
  status: "open" | "done" | "dropped";
  carried: boolean;
  overdue: boolean;
}
