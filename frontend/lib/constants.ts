// ─────────────────────────────────────────────
// App-wide constants & option lists.
// Never define these inside a component.
// Import the *_OPTIONS arrays as `options` props.
// ─────────────────────────────────────────────

import ROUTES from "@/lib/routes";


// Sidebar/mobile-nav logo click destination and post-login/app-open landing, user-configurable in Settings >
// Profile > Preferences. Mirrors backend/internal/profile/models.go's
// ValidDefaultLandingPages and the user_profiles_default_landing_page_check
// DB constraint — keep all three in sync. Restricted to routes with no
// feature/permission gate (lib/nav.ts's ALL_NAV_ITEMS) so the chosen page is
// always reachable regardless of the user's org features or RBAC permissions.
export const DEFAULT_LANDING_PAGE_OPTIONS = [
  { label: "Dashboard",    value: ROUTES.DASHBOARD },
  { label: "Learn",        value: ROUTES.LEARN },
  { label: "Calendar",     value: ROUTES.CALENDAR },
  { label: "Last page I visited", value: ROUTES.LAST_VISITED },
] as const;

// Cookie the proxy keeps current with the last app page viewed; read by the
// ROUTES.LAST_VISITED route handler.
export const LAST_PAGE_COOKIE = "last_page";
/** Request header the proxy sets on signed-out /paths pages so the layout renders the public shell. */
export const GUEST_SHELL_HEADER = "x-mf-guest-shell";
// Public entry pages that bounce a signed-in user straight to their landing page. They must never be remembered as
// the "last page": /last-visited would send the user there and the page would send them back, looping forever.
export const SIGNED_IN_REDIRECT_PATHS: ReadonlySet<string> = new Set([ROUTES.HOME, ROUTES.ORG_LANDING, ROUTES.LOGIN, ROUTES.REGISTER]);
// Epoch-ms of the last DB sync of that page; throttles the cross-device write.
export const LAST_PAGE_SYNC_COOKIE = "last_page_sync";
export const LAST_PAGE_SYNC_INTERVAL_MS = 60_000;

// ─────────────────────────────────────────────

// Floating running-lab pill shown outside the lab's own page (components/labs/active-labs-bar.tsx).
export const ACTIVE_LAB_PILL_COPY = {
  RESUME_LABEL: "Resume lab",
  STOP_LABEL:   "Stop lab",
  RESUME:       "Resume",
  STOP:         "Stop",
  COLLAPSE_LABEL: "Collapse lab controls",
};

// Closing card of My Courses (components/courses/browse-more-card.tsx).
export const BROWSE_MORE_COPY = {
  CTA: "Browse all courses",
  title: (n: number) => (n === 1 ? "1 more course waiting" : `${n} more courses waiting`),
  stats: (hours: number, free: number) =>
    [hours > 0 && `${hours}h of content`, free > 0 && `${free} free`].filter(Boolean).join(" · ") || "Pick your next course",
};

// Learner archive / unenroll copy (components/courses/course-actions-menu.tsx, archived list).
/** Hover time before an enrolled course card opens its enlarged popover. */
export const COURSE_CARD_HOVER_DELAY_MS = 500
/** Grace period after the pointer leaves, so a slip off the edge does not snap the popover shut. */
export const COURSE_CARD_LEAVE_DELAY_MS = 200

export const COURSE_ENROLLMENT_COPY = {
  ARCHIVE:            "Archive course",
  UNARCHIVE:          "Unarchive course",
  UNENROLL:           "Unenroll",
  OPTIONS_LABEL:      "Course actions",
  DETAILS_LABEL:      "View details",
  CONTINUE_LABEL:     "Continue",
  START_LABEL:        "Start",
  REVIEW_LABEL:       "Review",
  COMPLETED_LABEL:    "Completed",
  instructorLabel:    (name: string) => `with ${name}`,
  progressLabel:      (done: number, total: number) => `${done} of ${total} lessons`,
  // Shown in the card's hover panel for a course that has no description of its own.
  basicDescription:   (difficulty: string, tags: string[]) =>
    tags.length > 0 ? `A ${difficulty} course covering ${tags.slice(0, 3).join(", ")}.` : `A ${difficulty} self-paced course.`,
  PAID_HINT:          "Paid courses can't be unenrolled. Archive it instead.",
  ARCHIVED_TOAST:     "Course archived. It's hidden from My Courses but stays open here.",
  UNARCHIVED_TOAST:   "Course restored to My Courses.",
  UNENROLLED_TOAST:   "You've been unenrolled and your progress was deleted.",
  ARCHIVE_ERROR:      "Could not update the course.",
  UNENROLL_ERROR:     "Could not unenroll from the course.",
  CONFIRM_TITLE:      "Unenroll from this course?",
  CONFIRM_BODY:       "Your progress in this course will be permanently deleted. You can enroll again later, but you'll start from scratch.",
  ARCHIVED_TITLE:     "Archived courses",
  ARCHIVED_SUBTITLE:  "Hidden from My Courses. You keep access and progress.",
  ARCHIVED_EMPTY:     "No archived courses.",
  ARCHIVED_LINK:      "Archived",
} as const;

const CONTENT_REPORT_REASON = {
  ILLEGAL:     "illegal",
  COPYRIGHT:   "copyright",
  SPAM:        "spam",
  HARASSMENT:  "harassment",
  OTHER:       "other",
} as const;

export const CONTENT_REPORT_REASON_OPTIONS = [
  { label: "Illegal content",  value: CONTENT_REPORT_REASON.ILLEGAL },
  { label: "Copyright infringement", value: CONTENT_REPORT_REASON.COPYRIGHT },
  { label: "Spam",             value: CONTENT_REPORT_REASON.SPAM },
  { label: "Harassment",       value: CONTENT_REPORT_REASON.HARASSMENT },
  { label: "Other",            value: CONTENT_REPORT_REASON.OTHER },
] as const;

const CONTENT_REPORT_STATUS = {
  PENDING:   "pending",
  REVIEWING: "reviewing",
  REMOVED:   "removed",
  DISMISSED: "dismissed",
} as const;

export const CONTENT_REPORT_STATUS_OPTIONS = [
  { label: "Pending",   value: CONTENT_REPORT_STATUS.PENDING },
  { label: "Reviewing", value: CONTENT_REPORT_STATUS.REVIEWING },
  { label: "Removed",   value: CONTENT_REPORT_STATUS.REMOVED },
  { label: "Dismissed", value: CONTENT_REPORT_STATUS.DISMISSED },
] as const;

const DIFFICULTY = {
  EASY:   "easy",
  MEDIUM: "medium",
  HARD:   "hard",
} as const;

/** Units a path's duration can be entered in; days per unit is in lib/paths/duration.ts. */
export const DURATION_UNIT_OPTIONS = [
  { label: "Days",   value: "days" },
  { label: "Weeks",  value: "weeks" },
  { label: "Months", value: "months" },
] as const;

export const DIFFICULTY_OPTIONS = [
  { label: "Easy",   value: DIFFICULTY.EASY },
  { label: "Medium", value: DIFFICULTY.MEDIUM },
  { label: "Hard",   value: DIFFICULTY.HARD },
] as const;

// ─────────────────────────────────────────────

const ORG_MEMBER_STATUS = {
  ACTIVE:    "active",
  SUSPENDED: "suspended",
} as const;

export const ORG_MEMBER_STATUS_OPTIONS = [
  { label: "Active",    value: ORG_MEMBER_STATUS.ACTIVE },
  { label: "Suspended", value: ORG_MEMBER_STATUS.SUSPENDED },
] as const;

// ─────────────────────────────────────────────



// ─────────────────────────────────────────────

const CODE_LANGUAGE = {
  PYTHON:     "python",
  JAVASCRIPT: "javascript",
  TYPESCRIPT: "typescript",
  GO:         "go",
  JAVA:       "java",
  CPP:        "cpp",
  RUST:       "rust",
} as const;

export const CODE_LANGUAGE_OPTIONS = [
  { label: "Python",     value: CODE_LANGUAGE.PYTHON },
  { label: "JavaScript", value: CODE_LANGUAGE.JAVASCRIPT },
  { label: "TypeScript", value: CODE_LANGUAGE.TYPESCRIPT },
  { label: "Go",         value: CODE_LANGUAGE.GO },
  { label: "Java",       value: CODE_LANGUAGE.JAVA },
  { label: "C++",        value: CODE_LANGUAGE.CPP },
  { label: "Rust",       value: CODE_LANGUAGE.RUST },
] as const;

// ─────────────────────────────────────────────



// ─────────────────────────────────────────────



// ─────────────────────────────────────────────



// ─────────────────────────────────────────────



// ─────────────────────────────────────────────



// ─────────────────────────────────────────────

const USER_ROLE = {
  STUDENT:    "student",
  INSTRUCTOR: "instructor",
  MENTOR:     "mentor",
  ORG_ADMIN:  "admin",
} as const;

export const ORG_ROLE_OPTIONS = [
  { label: "Student",    value: USER_ROLE.STUDENT },
  { label: "Instructor", value: USER_ROLE.INSTRUCTOR },
  { label: "Mentor",     value: USER_ROLE.MENTOR },
] as const;

// ─────────────────────────────────────────────
// Assessment & Evaluation domain (mirrors backend enums)
// ─────────────────────────────────────────────

export const QUESTION_TYPE = {
  MCQ:    "mcq",
  CODING: "coding",
} as const;

export const QUESTION_TYPE_OPTIONS = [
  { label: "Multiple Choice", value: QUESTION_TYPE.MCQ },
  { label: "Coding",          value: QUESTION_TYPE.CODING },
] as const;

const ASSESSMENT_DIFFICULTY = {
  BEGINNER:     "beginner",
  INTERMEDIATE: "intermediate",
  ADVANCED:     "advanced",
  EXPERT:       "expert",
} as const;

export const ASSESSMENT_DIFFICULTY_OPTIONS = [
  { label: "Beginner",     value: ASSESSMENT_DIFFICULTY.BEGINNER },
  { label: "Intermediate", value: ASSESSMENT_DIFFICULTY.INTERMEDIATE },
  { label: "Advanced",     value: ASSESSMENT_DIFFICULTY.ADVANCED },
  { label: "Expert",       value: ASSESSMENT_DIFFICULTY.EXPERT },
] as const;

// ─────────────────────────────────────────────

// Mirrors whats_new_entries_icon_check (backend/db/migrations/032_whats_new.sql)
// and AllowedIcons (backend/internal/whatsnew/models.go) — the fixed icon set
// WHATS_NEW_ICON_MAP (lib/whats-new.ts) can render, so an admin can't pick an
// icon the sidebar panel doesn't ship.
export const WHATS_NEW_ICON = {
  SPARKLES:        "sparkles",
  BOOK_OPEN_CHECK: "book-open-check",
  LIST_CHECKS:     "list-checks",
  SHIELD_CHECK:    "shield-check",
  ROCKET:          "rocket",
  MEGAPHONE:       "megaphone",
  ZAP:             "zap",
  STAR:            "star",
} as const;

export const WHATS_NEW_ICON_OPTIONS = [
  { label: "Sparkles",  value: WHATS_NEW_ICON.SPARKLES },
  { label: "Book",      value: WHATS_NEW_ICON.BOOK_OPEN_CHECK },
  { label: "Checklist", value: WHATS_NEW_ICON.LIST_CHECKS },
  { label: "Shield",    value: WHATS_NEW_ICON.SHIELD_CHECK },
  { label: "Rocket",    value: WHATS_NEW_ICON.ROCKET },
  { label: "Megaphone", value: WHATS_NEW_ICON.MEGAPHONE },
  { label: "Lightning", value: WHATS_NEW_ICON.ZAP },
  { label: "Star",      value: WHATS_NEW_ICON.STAR },
] as const;

const ASSESSMENT_STATUS = {
  DRAFT:     "draft",
  PUBLISHED: "published",
  SCHEDULED: "scheduled",
  ACTIVE:    "active",
  COMPLETED: "completed",
  ARCHIVED:  "archived",
} as const;

export const ASSESSMENT_STATUS_OPTIONS = [
  { label: "Draft",     value: ASSESSMENT_STATUS.DRAFT },
  { label: "Published", value: ASSESSMENT_STATUS.PUBLISHED },
  { label: "Scheduled", value: ASSESSMENT_STATUS.SCHEDULED },
  { label: "Active",    value: ASSESSMENT_STATUS.ACTIVE },
  { label: "Completed", value: ASSESSMENT_STATUS.COMPLETED },
  { label: "Archived",  value: ASSESSMENT_STATUS.ARCHIVED },
] as const;

// Subset of statuses the backend accepts on the generic manual status-move
// endpoint (POST /api/assessments/{id}/status — see the `allowed` map in
// handler_assessment.go SetAssessmentStatus). "published" and "scheduled"
// are deliberately excluded — those only happen via the dedicated /publish
// flow, never a manual status move.
export const ASSESSMENT_MANUAL_STATUS_OPTIONS = [
  { label: "Draft",     value: ASSESSMENT_STATUS.DRAFT,     description: "Unpublish — reopen for editing, hidden from students." },
  { label: "Active",    value: ASSESSMENT_STATUS.ACTIVE,    description: "Open and available for students to attempt." },
  { label: "Completed", value: ASSESSMENT_STATUS.COMPLETED, description: "Closed to new attempts, results remain visible." },
  { label: "Archived",  value: ASSESSMENT_STATUS.ARCHIVED,  description: "Hidden from active lists — for long-term storage." },
] as const;

export const ASSESSMENT_PARENT_TYPE = {
  STANDALONE: "standalone",
  COURSE:     "course",
  MODULE:     "module",
  ROADMAP:    "roadmap",
  GROUP:      "group",
  BOOTCAMP:   "bootcamp",
  HIRING:     "hiring",
} as const;
export type AssessmentParentType = (typeof ASSESSMENT_PARENT_TYPE)[keyof typeof ASSESSMENT_PARENT_TYPE];



// ─────────────────────────────────────────────

const EXPERIENCE_LEVEL = {
  BEGINNER:     "beginner",
  INTERMEDIATE: "intermediate",
  ADVANCED:     "advanced",
} as const;

export const EXPERIENCE_LEVEL_OPTIONS = [
  { label: "Beginner",     value: EXPERIENCE_LEVEL.BEGINNER },
  { label: "Intermediate", value: EXPERIENCE_LEVEL.INTERMEDIATE },
  { label: "Advanced",     value: EXPERIENCE_LEVEL.ADVANCED },
] as const;

// ─────────────────────────────────────────────

const SKILL_LEVEL = {
  BEGINNER:     "beginner",
  INTERMEDIATE: "intermediate",
  ADVANCED:     "advanced",
} as const;

export const SKILL_LEVEL_OPTIONS = [
  { label: "Beginner",     value: SKILL_LEVEL.BEGINNER },
  { label: "Intermediate", value: SKILL_LEVEL.INTERMEDIATE },
  { label: "Advanced",     value: SKILL_LEVEL.ADVANCED },
] as const;

/** Server limits on the roadmap generate request (backend paths.GenerateRequest); the form mirrors them. */
export const ROADMAP_LIMITS = {
  GOAL_MAX: 2000,
  ROLE_MAX: 200,
  FOCUS_AREAS_MAX: 20,
  FOCUS_AREA_MAX: 100,
  WEEKS_MAX: 104,
} as const;

// ─────────────────────────────────────────────

const LEARNING_STYLE = {
  VIDEO:    "video",
  READING:  "reading",
  HANDS_ON: "hands_on",
  MIXED:    "mixed",
} as const;

export const LEARNING_STYLE_OPTIONS = [
  { label: "Video",    value: LEARNING_STYLE.VIDEO },
  { label: "Reading",  value: LEARNING_STYLE.READING },
  { label: "Hands-On", value: LEARNING_STYLE.HANDS_ON },
  { label: "Mixed",    value: LEARNING_STYLE.MIXED },
] as const;

// ─────────────────────────────────────────────

const LEARNING_GOAL = {
  GET_FIRST_JOB:    "get_first_job",
  SWITCH_COMPANY:   "switch_company",
  BECOME_SENIOR:    "become_senior",
  LEARN_TECHNOLOGY: "learn_technology",
  CRACK_INTERVIEWS: "crack_interviews",
  UPSKILL_TEAM:     "upskill_team",
} as const;

export const LEARNING_GOAL_OPTIONS = [
  { label: "Get First Job",       value: LEARNING_GOAL.GET_FIRST_JOB },
  { label: "Switch Company",      value: LEARNING_GOAL.SWITCH_COMPANY },
  { label: "Become Senior",       value: LEARNING_GOAL.BECOME_SENIOR },
  { label: "Learn New Technology",value: LEARNING_GOAL.LEARN_TECHNOLOGY },
  { label: "Crack Interviews",    value: LEARNING_GOAL.CRACK_INTERVIEWS },
  { label: "Upskill My Team",     value: LEARNING_GOAL.UPSKILL_TEAM },
] as const;

// ─────────────────────────────────────────────

const LEARNING_DOMAIN = {
  BACKEND:          "backend",
  FRONTEND:         "frontend",
  DEVOPS:           "devops",
  CLOUD:            "cloud",
  AI_ML:            "ai_ml",
  DATA_ENGINEERING: "data_engineering",
  MOBILE:           "mobile",
  CYBERSECURITY:    "cybersecurity",
  SYSTEM_DESIGN:    "system_design",
} as const;

export const LEARNING_DOMAIN_OPTIONS = [
  { label: "Backend",          value: LEARNING_DOMAIN.BACKEND },
  { label: "Frontend",         value: LEARNING_DOMAIN.FRONTEND },
  { label: "DevOps",           value: LEARNING_DOMAIN.DEVOPS },
  { label: "Cloud",            value: LEARNING_DOMAIN.CLOUD },
  { label: "AI / ML",          value: LEARNING_DOMAIN.AI_ML },
  { label: "Data Engineering", value: LEARNING_DOMAIN.DATA_ENGINEERING },
  { label: "Mobile",           value: LEARNING_DOMAIN.MOBILE },
  { label: "Cybersecurity",    value: LEARNING_DOMAIN.CYBERSECURITY },
  { label: "System Design",    value: LEARNING_DOMAIN.SYSTEM_DESIGN },
] as const;

// ─────────────────────────────────────────────

// ─────────────────────────────────────────────
// Course content module types (Phase 5)
// ─────────────────────────────────────────────

const MODULE_CONTENT_TYPE = {
  VIDEO:      "video",
  PDF:        "pdf",
  NOTES:      "notes",
  ASSESSMENT: "assessment",
} as const;

export const MODULE_CONTENT_TYPE_OPTIONS = [
  { label: "Video",      value: MODULE_CONTENT_TYPE.VIDEO },
  { label: "PDF",        value: MODULE_CONTENT_TYPE.PDF },
  { label: "Notes",      value: MODULE_CONTENT_TYPE.NOTES },
  { label: "Assessment", value: MODULE_CONTENT_TYPE.ASSESSMENT },
] as const;

// ─────────────────────────────────────────────

const COURSE_DIFFICULTY = {
  BEGINNER:     "beginner",
  INTERMEDIATE: "intermediate",
  ADVANCED:     "advanced",
} as const;

export const COURSE_DIFFICULTY_OPTIONS = [
  { label: "Beginner",     value: COURSE_DIFFICULTY.BEGINNER },
  { label: "Intermediate", value: COURSE_DIFFICULTY.INTERMEDIATE },
  { label: "Advanced",     value: COURSE_DIFFICULTY.ADVANCED },
] as const;

// ─────────────────────────────────────────────
// Practice / AI Interview Prep (Phase 8)
// ─────────────────────────────────────────────

export const PRACTICE_CATEGORY_OPTIONS = [
  { label: "Technical",  value: "technical" },
  { label: "Behavioral", value: "behavioral" },
] as const;

export const PRACTICE_DIFFICULTY_OPTIONS = [
  { label: "Beginner",     value: "beginner" },
  { label: "Intermediate", value: "intermediate" },
  { label: "Advanced",     value: "advanced" },
  { label: "Expert",       value: "expert" },
] as const;

export const PRACTICE_QUESTION_COUNT_OPTIONS = [
  { label: "1 question",   value: 1 },
  { label: "5 questions",  value: 5 },
  { label: "10 questions", value: 10 },
  { label: "15 questions", value: 15 },
  { label: "20 questions", value: 20 },
] as const;


// ─────────────────────────────────────────────

// ─────────────────────────────────────────────
// Mentoring — tickets, reports, ratings
// ─────────────────────────────────────────────

export const MENTOR_REPORT_REASON = {
  UNRESPONSIVE:            "unresponsive",
  INAPPROPRIATE_BEHAVIOR:  "inappropriate_behavior",
  UNQUALIFIED:             "unqualified",
  OTHER:                   "other",
} as const;
export type MentorReportReason = (typeof MENTOR_REPORT_REASON)[keyof typeof MENTOR_REPORT_REASON];

export const MENTOR_REPORT_REASON_OPTIONS = [
  { label: "Unresponsive",           value: MENTOR_REPORT_REASON.UNRESPONSIVE },
  { label: "Inappropriate behavior", value: MENTOR_REPORT_REASON.INAPPROPRIATE_BEHAVIOR },
  { label: "Unqualified",            value: MENTOR_REPORT_REASON.UNQUALIFIED },
  { label: "Other",                  value: MENTOR_REPORT_REASON.OTHER },
] as const;

const MENTOR_REPORT_STATUS = {
  OPEN:      "open",
  REVIEWING: "reviewing",
  RESOLVED:  "resolved",
  DISMISSED: "dismissed",
} as const;

const MENTOR_CHANGE_REQUEST_STATUS = {
  PENDING:  "pending",
  APPROVED: "approved",
  DENIED:   "denied",
} as const;

export type MentorReportStatus = (typeof MENTOR_REPORT_STATUS)[keyof typeof MENTOR_REPORT_STATUS];

export type MentorChangeRequestStatus =
  (typeof MENTOR_CHANGE_REQUEST_STATUS)[keyof typeof MENTOR_CHANGE_REQUEST_STATUS];

// ─────────────────────────────────────────────

// Reported by the backend's warm-pool reconciler, never selected by a user:
// pool sizing is automatic, with `fixed`/`off` reachable only through the
// operator's LABS_WARM_POOL_OVERRIDES. No options list here for that reason.
export const WARM_POOL_MODE = {
  AUTO:  "auto",
  FIXED: "fixed",
  OFF:   "off",
} as const;

// ─────────────────────────────────────────────

export const ORG_TYPE = {
  SCHOOL:     "school",
  COLLEGE:    "college",
  UNIVERSITY: "university",
  BOOTCAMP:   "bootcamp",
  CORPORATE:  "corporate",
} as const;
export type OrgType = (typeof ORG_TYPE)[keyof typeof ORG_TYPE];

export const ORG_TYPE_OPTIONS = [
  { label: "School",             value: ORG_TYPE.SCHOOL },
  { label: "College",            value: ORG_TYPE.COLLEGE },
  { label: "University",         value: ORG_TYPE.UNIVERSITY },
  { label: "Bootcamp",           value: ORG_TYPE.BOOTCAMP },
  { label: "Company / Corporate", value: ORG_TYPE.CORPORATE },
] as const;

// ─────────────────────────────────────────────

export const SUGGESTED_SKILLS = [
  "Python", "JavaScript", "TypeScript", "Go", "Java", "Rust", "C++",
  "React", "Next.js", "Vue", "Angular", "Node.js",
  "PostgreSQL", "MySQL", "MongoDB", "Redis",
  "Docker", "Kubernetes", "Terraform", "Ansible",
  "AWS", "GCP", "Azure",
  "Git", "Linux", "Bash",
  "GraphQL", "REST", "gRPC",
  "TensorFlow", "PyTorch", "Pandas",
] as const;

// ─────────────────────────────────────────────

// Copy for the one-time recap-email prompt shown after a first enrollment (components/layout/recap-opt-in-dialog.tsx).
export const RECAP_PROMPT_COPY = {
  title: "Stay on track with email recaps?",
  description: "Choose which summaries to get. You can change this anytime in Settings.",
  weeklyDescription: "A Monday summary of last week and what is due.",
  save: "Save choices",
  later: "Not now",
  saved: "Email preferences saved.",
  error: "Could not save your choices. Please try again.",
} as const;

// Path revision schedule: an ordered list of step lengths in days (after the solve, then after
// each revision). Mirrors backend/internal/paths/schedule.go — keep both in sync.
export const REVISION_MAX_STEPS = 10;
export const REVISION_MAX_DAYS = 365;
export const DEFAULT_REVISION_INTERVALS: readonly number[] = [1, 3, 5, 7];
/** Ready-made schedules offered in the path's revision settings; the first is the default. */
export const REVISION_PRESETS: readonly { label: string; days: readonly number[] }[] = [
  { label: "Standard", days: DEFAULT_REVISION_INTERVALS },
  { label: "Relaxed", days: [2, 7, 21, 60] },
  { label: "Intensive", days: [1, 2, 4, 7, 14] },
];

// ─────────────────────────────────────────────
// Spaced revision (/review): card source chips (srs_cards.source_type), the
// session-length estimate and the highlight-to-queue confirmation.
export const SRS_SOURCE_LABEL: Record<string, string> = {
  quiz:      "Quiz",
  mistake:   "Mistake",
  highlight: "Highlight",
  interview: "Interview",
  capture:   "Capture",
  ai_daily:  "Daily",
};
export const SRS_SOURCE_FALLBACK_LABEL = "Card";
export const SRS_MINUTES_PER_CARD = 0.5;
export const HIGHLIGHT_ADDED_TO_QUEUE_TOAST = "Added to your revision queue";

// ─────────────────────────────────────────────
// GitLab project assignments & teams (Batch 2 — mirrors backend/internal/
// gitlab/models.go's constants; keep both in sync).
// ─────────────────────────────────────────────

const PROJECT_VISIBILITY = {
  PRIVATE:  "private",
  INTERNAL: "internal",
} as const;

export const PROJECT_VISIBILITY_OPTIONS = [
  { label: "Private",  value: PROJECT_VISIBILITY.PRIVATE },
  { label: "Internal", value: PROJECT_VISIBILITY.INTERNAL },
] as const;

/** ProjectTeam.provision_status value that allows a re-provision. */
export const PROVISION_FAILED = "failed";

export const PROVISION_STATUS_LABEL: Record<string, string> = {
  pending:      "Pending",
  provisioning: "Provisioning",
  ready:        "Ready",
  failed:       "Failed",
};

// Badge variant per ProjectTeam.provision_status — shared by every surface
// that renders a team's provisioning state (project workspace list)
// so the color mapping only needs to be right in one place.
export const PROVISION_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  pending:      "outline",
  provisioning: "secondary",
  ready:        "default",
  failed:       "destructive",
};

// project_checkpoints.kind label + select-field options (Batch 7 / Phase B) —
// mirrors backend/internal/gitlab/models.go's CheckpointKind* constants.
export const CHECKPOINT_KIND_LABEL: Record<string, string> = {
  requirement_doc:      "Requirement doc",
  design_review:        "Design review",
  architecture_review:  "Architecture review",
  mr_review:            "MR review",
  milestone:            "Milestone",
};

export const CHECKPOINT_KIND_OPTIONS = [
  { label: "Milestone",            value: "milestone" },
  { label: "Requirement doc",      value: "requirement_doc" },
  { label: "Design review",        value: "design_review" },
  { label: "Architecture review",  value: "architecture_review" },
  { label: "MR review",            value: "mr_review" },
] as const;

// project_team_checkpoints.status / ci_status label + badge-variant maps —
// mirrors backend/internal/gitlab/models.go's Batch 5 constants. Shared by
// checkpoint-submissions.tsx (staff) and any student-facing surface so the
// color/label mapping stays in one place.
export const CHECKPOINT_STATUS_LABEL: Record<string, string> = {
  open:      "Open",
  submitted: "Submitted",
  approved:  "Approved",
  merged:    "Merged",
  graded:    "Graded",
};

export const CHECKPOINT_STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  open:      "outline",
  submitted: "secondary",
  approved:  "secondary",
  merged:    "default",
  graded:    "default",
};

export const CI_STATUS_LABEL: Record<string, string> = {
  none:     "No CI run yet",
  pending:  "Pending",
  running:  "Running",
  success:  "Passing",
  failed:   "Failed",
  canceled: "Canceled",
};

export const CI_STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  none:     "outline",
  pending:  "outline",
  running:  "secondary",
  success:  "default",
  failed:   "destructive",
  canceled: "outline",
};

// Batch 6: originality report status + capstone handoff label/variant maps —
// mirrors backend/internal/gitlab/models.go's OriginalityStatus*/HandoffStatus*
// constants. Both lifecycles share the same four states, but stay separate
// maps since they describe unrelated jobs (a table shared by coincidence
// would drift the moment one gains a state the other doesn't).
export const ORIGINALITY_STATUS_LABEL: Record<string, string> = {
  pending:  "Pending",
  running:  "Running",
  complete: "Complete",
  failed:   "Failed",
};

export const ORIGINALITY_STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  pending:  "outline",
  running:  "secondary",
  complete: "default",
  failed:   "destructive",
};

// Fork pre-selected for multi-member teams, transfer for solo teams (per
// kind-herding-cookie.md §0.5) — TeamHandoffDialog picks the default, this is
// just the option list/labels.
export const HANDOFF_MODE_OPTIONS = [
  { label: "Fork — new project, team keeps its current repo", value: "fork" },
  { label: "Transfer — moves the team's project itself",      value: "transfer" },
] as const;

export const HANDOFF_STATUS_LABEL: Record<string, string> = {
  pending:  "Pending",
  running:  "Running",
  complete: "Complete",
  failed:   "Failed",
};

export const HANDOFF_STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  pending:  "outline",
  running:  "secondary",
  complete: "default",
  failed:   "destructive",
};

// ─────────────────────────────────────────────
// Mentor session booking — weekday labels (0 = Sunday … 6 = Saturday,
// matching Go's time.Weekday and AvailabilityRule.weekday) + the slot-length
// choices offered on both the weekly editor and one-off overrides.
// ─────────────────────────────────────────────

export const WEEKDAY_OPTIONS = [
  { label: "Sunday",    value: 0 },
  { label: "Monday",    value: 1 },
  { label: "Tuesday",   value: 2 },
  { label: "Wednesday", value: 3 },
  { label: "Thursday",  value: 4 },
  { label: "Friday",    value: 5 },
  { label: "Saturday",  value: 6 },
] as const;

export const SESSION_SLOT_LENGTH_OPTIONS = [
  { label: "15 minutes", value: "15" },
  { label: "30 minutes", value: "30" },
  { label: "45 minutes", value: "45" },
  { label: "60 minutes", value: "60" },
] as const;

// ─────────────────────────────────────────────
// Focus Wall — sticky-note color + category (mirrors backend/internal/
// focuswall/models.go's Color/Category constants and the focus_wall_notes
// CHECK constraints; keep all three in sync).
// ─────────────────────────────────────────────

const NOTE_COLOR = {
  YELLOW: "yellow",
  BLUE:   "blue",
  PINK:   "pink",
  GREEN:  "green",
} as const;

export const NOTE_COLOR_OPTIONS = [
  NOTE_COLOR.YELLOW,
  NOTE_COLOR.BLUE,
  NOTE_COLOR.PINK,
  NOTE_COLOR.GREEN,
] as const;

export const NOTE_CATEGORY = {
  ALL:      "all",
  PERSONAL: "personal",
  STUDY:    "study",
  URGENT:   "urgent",
} as const;

export const NOTE_CATEGORY_FILTER_OPTIONS = [
  { label: "All",      value: NOTE_CATEGORY.ALL },
  { label: "Personal", value: NOTE_CATEGORY.PERSONAL },
  { label: "Study",    value: NOTE_CATEGORY.STUDY },
  { label: "Urgent",   value: NOTE_CATEGORY.URGENT },
] as const;

// Habit tracker's per-habit color. Fixed 8-hue categorical set (not free-form
// hex) so every combination stays CVD-safe — see the `--habit-*` tokens and
// `bg-habit-*`/`fill-habit-*` utilities in globals.css. Order matches the
// backend's ColorPalette (habit/models.go), which is also the default
// rotation a new habit is assigned.
const HABIT_COLOR = {
  BLUE:    "blue",
  ORANGE:  "orange",
  AQUA:    "aqua",
  YELLOW:  "yellow",
  MAGENTA: "magenta",
  GREEN:   "green",
  VIOLET:  "violet",
  RED:     "red",
} as const;
export type HabitColorValue = (typeof HABIT_COLOR)[keyof typeof HABIT_COLOR];

export const HABIT_COLOR_OPTIONS = [
  { label: "Blue",    value: HABIT_COLOR.BLUE },
  { label: "Orange",  value: HABIT_COLOR.ORANGE },
  { label: "Aqua",    value: HABIT_COLOR.AQUA },
  { label: "Yellow",  value: HABIT_COLOR.YELLOW },
  { label: "Magenta", value: HABIT_COLOR.MAGENTA },
  { label: "Green",   value: HABIT_COLOR.GREEN },
  { label: "Violet",  value: HABIT_COLOR.VIOLET },
  { label: "Red",     value: HABIT_COLOR.RED },
] as const;

// ─────────────────────────────────────────────
// Tickets — shared support + mentorship ticket lifecycle
// (backend/internal/tickets; kind=support|mentorship)
// ─────────────────────────────────────────────

export const TICKET_KIND = {
  SUPPORT: "support",
  MENTORSHIP: "mentorship",
} as const;
export type TicketKind = (typeof TICKET_KIND)[keyof typeof TICKET_KIND];

// Union of both kinds' status vocabularies — in_progress/resolved are
// support-only, assigned is mentorship-only (mirrors tickets.IsValidStatus).
const TICKET_STATUS = {
  OPEN:        "open",
  IN_PROGRESS: "in_progress",
  ASSIGNED:    "assigned",
  RESOLVED:    "resolved",
  CLOSED:      "closed",
} as const;
export type TicketStatus = (typeof TICKET_STATUS)[keyof typeof TICKET_STATUS];

export const SUPPORT_STATUS_OPTIONS = [
  { label: "Open",        value: TICKET_STATUS.OPEN },
  { label: "In progress", value: TICKET_STATUS.IN_PROGRESS },
  { label: "Resolved",    value: TICKET_STATUS.RESOLVED },
  { label: "Closed",      value: TICKET_STATUS.CLOSED },
] as const;


// Category/priority — support tickets only.
const TICKET_CATEGORY = {
  TECHNICAL:      "technical",
  BILLING:        "billing",
  ACCOUNT:        "account",
  COURSE_CONTENT: "course_content",
  OTHER:          "other",
} as const;
export type TicketCategory = (typeof TICKET_CATEGORY)[keyof typeof TICKET_CATEGORY];

export const TICKET_CATEGORY_OPTIONS = [
  { label: "Technical issue", value: TICKET_CATEGORY.TECHNICAL },
  { label: "Billing",         value: TICKET_CATEGORY.BILLING },
  { label: "Account",         value: TICKET_CATEGORY.ACCOUNT },
  { label: "Course content",  value: TICKET_CATEGORY.COURSE_CONTENT },
  { label: "Other",           value: TICKET_CATEGORY.OTHER },
] as const;

const TICKET_PRIORITY = {
  LOW:    "low",
  NORMAL: "normal",
  HIGH:   "high",
} as const;
export type TicketPriority = (typeof TICKET_PRIORITY)[keyof typeof TICKET_PRIORITY];

export const TICKET_PRIORITY_OPTIONS = [
  { label: "Low",    value: TICKET_PRIORITY.LOW },
  { label: "Normal", value: TICKET_PRIORITY.NORMAL },
  { label: "High",   value: TICKET_PRIORITY.HIGH },
] as const;

// Org domain verification: the TXT record an org publishes at
// `${DNS_VERIFICATION_LABEL}.<domain>`. Mirrors backend orgs.DNSVerificationLabel.
export const DNS_VERIFICATION_LABEL = "_mindforge-verification";
export const DNS_VERIFICATION_VALUE_PREFIX = "mindforge-verification=";

// Domain used for sample addresses and URLs in form placeholders and hints.
export const PLACEHOLDER_DOMAIN = "mindforge.test";

// Instructor & org analytics. Defaults mirror the backend query defaults.
export const ANALYTICS_DEFAULT_DAYS = 30;
export const ANALYTICS_TREND_DAY_OPTIONS = [
  { label: "Last 7 days",   value: 7 },
  { label: "Last 30 days",  value: 30 },
  { label: "Last 90 days",  value: 90 },
  { label: "Last 180 days", value: 180 },
] as const;

export const AT_RISK_DEFAULT_INACTIVE_DAYS = 14;
export const AT_RISK_INACTIVE_DAY_OPTIONS = [
  { label: "Inactive 7+ days",  value: 7 },
  { label: "Inactive 14+ days", value: 14 },
  { label: "Inactive 30+ days", value: 30 },
  { label: "Inactive 60+ days", value: 60 },
] as const;

export const AT_RISK_DEFAULT_PROGRESS_PCT = 25;
export const AT_RISK_PROGRESS_OPTIONS = [
  { label: "Under 10% done", value: 10 },
  { label: "Under 25% done", value: 25 },
  { label: "Under 50% done", value: 50 },
] as const;

export const RISK_REASON_LABEL: Record<string, string> = {
  inactive:     "Inactive",
  low_progress: "Low progress",
};

export const ANALYTICS_PAGE_STEP = 10;
export const ANALYTICS_QUESTIONS_DEFAULT_LIMIT = 10;
export const ANALYTICS_STUDENTS_DEFAULT_LIMIT = 25;
export const ANALYTICS_MAX_LIMIT = 200;
export const ANALYTICS_LESSONS_DEFAULT_LIMIT = 100;
export const ANALYTICS_LESSONS_PAGE_STEP = 50;
export const ORG_COURSES_DEFAULT_LIMIT = 20;

// Workspace a debug lab renders, picked per organization (Org settings > Labs).
// Mirrors labs.DebugUIOld/DebugUINew in backend/internal/labs/mission.go; the
// backend resolves it per session (GET /sessions/:id -> lab_ui) and defaults to old.
export const DEBUG_UI_MODE = {
  OLD: "old",
  NEW: "new",
} as const;

export type DebugUiMode = (typeof DEBUG_UI_MODE)[keyof typeof DEBUG_UI_MODE];

export const DEBUG_UI_OPTIONS = [
  { label: "Classic — ticket and checks in a side panel", value: DEBUG_UI_MODE.OLD },
  { label: "Mission — timed briefing, rail and activity tracking", value: DEBUG_UI_MODE.NEW },
] as const;

// Notification preference labels (Settings > Profile > Preferences).
export const LANGUAGE_OPTIONS = [
  { label: "English",    value: "en" },
  { label: "हिन्दी (Hindi)", value: "hi" },
  { label: "Español",    value: "es" },
  { label: "Français",   value: "fr" },
  { label: "Deutsch",    value: "de" },
  { label: "Português",  value: "pt" },
] as const;

export const NOTIFICATION_LABELS = {
  weeklyRecap: "Weekly recap email",
  dailyRecap: "Daily learning recap",
  dailyRecapDescription: "Every evening: a recall question, what you learned, your recurring mistake and tomorrow's plan.",
} as const;

// ─────────────────────────────────────────────
// Interface preferences (Settings → Appearance); mirror user_profiles.ui_* columns
// ─────────────────────────────────────────────

/** Named accents and ready-made colours; a custom #rrggbb is also allowed (see lib/ui-accent.ts). */
export const UI_ACCENT_OPTIONS = [
  { label: "Ink",    value: "ink" },
  { label: "Amber",  value: "amber" },
  { label: "Blue",   value: "#2563eb" },
  { label: "Teal",   value: "#0d9488" },
  { label: "Green",  value: "#16a34a" },
  { label: "Violet", value: "#7c3aed" },
  { label: "Rose",   value: "#e11d48" },
] as const;

export const UI_NAV_OPTIONS = [
  { label: "Sidebar",   value: "sidebar" },
  { label: "Top bar",   value: "top" },
] as const;

export const UI_THEME_OPTIONS = [
  { label: "Light",  value: "light" },
  { label: "Dark",   value: "dark" },
  { label: "System", value: "system" },
] as const;

export const UI_FONT_OPTIONS = [
  { label: "Plus Jakarta", value: "default", sample: "var(--font-plus-jakarta)" },
  { label: "System",       value: "system",  sample: "ui-sans-serif, system-ui, sans-serif" },
  { label: "Serif",        value: "serif",   sample: "ui-serif, Georgia, serif" },
  { label: "Mono",         value: "mono",    sample: "var(--font-jetbrains-mono), ui-monospace, monospace" },
] as const;

export const UI_LEADING_OPTIONS = [
  { label: "Tight",   value: "tight" },
  { label: "Normal",  value: "normal" },
  { label: "Relaxed", value: "relaxed" },
] as const;

export const UI_RADIUS_OPTIONS = [
  { label: "Sharp",   value: "sharp" },
  { label: "Default", value: "default" },
  { label: "Round",   value: "round" },
] as const;

export const UI_MOTION_OPTIONS = [
  { label: "Follow system", value: "system" },
  { label: "Reduced",       value: "reduced" },
  { label: "Full",          value: "full" },
] as const;

/** Interface text size in px (the root font size; every rem scales with it). */
export const UI_FONT_SIZE_MIN = 12;
export const UI_FONT_SIZE_MAX = 20;
/** Text size presets: the old "compact" and "comfortable" densities. */
export const UI_FONT_SIZE_PRESETS = [
  { label: "Compact",     value: 14 },
  { label: "Comfortable", value: 16 },
] as const;

/** "ink", "amber" or a custom lowercase #rrggbb. */
type UiAccent = string;
type UiNav = (typeof UI_NAV_OPTIONS)[number]["value"];
export type UiFont = (typeof UI_FONT_OPTIONS)[number]["value"];
type UiLeading = (typeof UI_LEADING_OPTIONS)[number]["value"];
type UiRadius = (typeof UI_RADIUS_OPTIONS)[number]["value"];
type UiMotion = (typeof UI_MOTION_OPTIONS)[number]["value"];

export interface UiPreferences {
  fontSize: number;
  font: UiFont;
  leading: UiLeading;
  radius: UiRadius;
  motion: UiMotion;
  accent: UiAccent;
  nav: UiNav;
}

export const DEFAULT_UI_PREFERENCES: UiPreferences = {
  fontSize: 14,
  font: "default",
  leading: "normal",
  radius: "default",
  motion: "system",
  accent: "ink",
  nav: "top",
};

/**
 * Courses, roadmaps and practice lists a learner can have in progress before starting another
 * asks "add one more?". Not a cap: the learner can always continue. Tune from completion data.
 */
export const FOCUS_IN_PROGRESS_LIMIT = 3;

// Path item planning (day / cue / minutes). Mirrors the backend limits in backend/internal/paths; the server is authoritative.
export const PATH_ITEM_LIMITS = {
  titleMax: 200,
  cueMax: 200,
  categoryMax: 100,
  descriptionMax: 2000,
  /** Largest day_offset; the UI shows offset + 1 as "Day N". */
  dayOffsetMax: 1095,
  minutesMax: 1440,
} as const;

/** What a path item is; the API's item_type values. */
export const PATH_ITEM_TYPE_OPTIONS = [
  { label: "Course", value: "course" },
  { label: "Lab", value: "lab" },
  { label: "Practice problem", value: "dsa_problem" },
  { label: "Project", value: "project" },
  { label: "Reading", value: "reading" },
  { label: "Quiz", value: "quiz" },
] as const;

/** A problem done on another sheet but not confirmed on this one: shown unticked, one click confirms it here. */
export const PATH_SOLVED_ELSEWHERE = {
  badge: "Solved in another sheet",
  action: "Mark done here",
} as const;

export const PATH_PLAN_COPY = {
  editPhase: "Edit phase",
  editMilestone: "Edit milestone",
  groupName: "Name",
  groupDescription: "Description",
  groupWeeks: "Weeks",
  groupHours: "Hours",
  groupSaved: "Saved.",
  groupNameRequired: "Name is required.",
  groupSpanInvalid: "Enter a whole number, or leave it empty.",
  categoryLabel: "Category",
  difficultyLabel: "Difficulty",
  typeLabel: "Type",
  phaseLabel: "Phase",
  milestoneLabel: "Milestone",
  groupInvalid: "Phase and milestone must not contain \"/\".",
  milestoneNeedsPhase: "Add a phase before a milestone.",
  noneOption: "None",
  disclosure: "Plan this item (day, cue, minutes)",
  day: "Day",
  cue: "Cue",
  cuePlaceholder: "after breakfast, at my desk",
  minutes: "Minutes",
  titleRequired: "Title is required.",
  categoryTooLong: `Category must be ${PATH_ITEM_LIMITS.categoryMax} characters or fewer.`,
  descriptionLabel: "Details",
  descriptionTooLong: `Details must be ${PATH_ITEM_LIMITS.descriptionMax} characters or fewer.`,
  titleTooLong: `Title must be ${PATH_ITEM_LIMITS.titleMax} characters or fewer.`,
  urlInvalid: "Link must start with http:// or https://.",
  dayInvalid: `Day must be a whole number from 1 to ${PATH_ITEM_LIMITS.dayOffsetMax + 1}.`,
  cueTooLong: `Cue must be ${PATH_ITEM_LIMITS.cueMax} characters or fewer.`,
  minutesInvalid: `Minutes must be a whole number from 1 to ${PATH_ITEM_LIMITS.minutesMax}.`,
  startsLabel: "Day 1 starts",
  restart: "Restart from today",
  startSaveFailed: "Couldn't save your start date.",
  remindLabel: "Remind me at",
  remindClear: "Clear reminder",
  remindSaveFailed: "Couldn't save your reminder.",
  fork: "Fork this path",
  forking: "Forking…",
  forked: "Copied to your paths.",
  forkFailed: "Couldn't fork this path.",
  editItem: "Edit item",
  editTitle: "Edit item",
  save: "Save changes",
  saving: "Saving…",
  cancel: "Cancel",
} as const;

/** Soft limits of the day-by-day plan: they warn, they never block. */
export const LEARNING_LIMITS = {
  dayMinutesSoft: 60,
  activityWindowDays: 14,
} as const;

export const LEARNING_COPY = {
  todayTitle: "Today",
  todayEmpty: "Nothing planned for today.",
  carriedOver: "carried over",
  minutes: (n: number) => `${n} min`,
  totalToday: (n: number) => `${n} min today`,
  noteLabel: "What clicked? What will you use?",
  notePlaceholder: "One line you could use tomorrow",
  noteSaveFailed: "Couldn't save your note.",
  logLabel: "Daily log",
  logPlaceholder: "How did today go?",
  logSaveFailed: "Couldn't save your daily log.",
  tickFailed: "Couldn't save your progress.",
  activeDays: (n: number, window: number) => `${n} of last ${window} days`,
  overloaded: (list: string) => `Heads up: ${list} over ${LEARNING_LIMITS.dayMinutesSoft} min. A smaller day is easier to keep.`,
  paused: (day: number) => `Day ${day} is here whenever you're ready. Nothing piles up while you're away.`,
  moveOn: (day: number) => `Move on to day ${day}`,
  moveOnFailed: "Couldn't move on to the next day.",
  fromPaths: "From your paths",
  fromPathsEmpty: "Nothing due from your paths today.",
  templateTitle: "Start from a template",
  templateHint: "Pick a ready-made path, then plan it day by day.",
  howTitle: "How to learn with this",
  howSteps: [
    "Set a cue time so the session has a place in your day.",
    "Keep the load small; a short day you finish beats a long one you skip.",
    "Write one recall line after each item: what clicked, what you will use.",
    "Invite one study buddy to keep each other company.",
  ],
} as const;

export const BUDDY_COPY = {
  title: "Study buddy",
  linkSwitch: "Invite by link",
  linkHint: "Anyone in your workspace with this link can ask to join. You accept or decline each request.",
  copyLink: "Copy link",
  linkCopied: "Link copied.",
  requestsTitle: "Wants to join",
  accept: "Accept",
  decline: "Decline",
  waiting: "Waiting for approval.",
  withdraw: "Withdraw request",
  joinTitle: (name: string) => `${name} wants to study with you`,
  joinPathLabel: "Learning path",
  joinItems: (n: number) => `${n} ${n === 1 ? "item" : "items"}`,
  joinBody: "You see each other's progress. Notes stay private unless you share them.",
  joinAction: "Join",
  joinSignIn: "Log in to join",
  joinSignInHint: "Log in or sign up, then you come straight back here to join.",
  joinLater: "Not now",
  requestSent: "Request sent. You will see each other's progress once they accept.",
  remove: "Remove",
  keep: "Keep buddy",
  unknownName: "A member",
  pendingTag: "Wants to join",
  manage: "Manage buddies",
  manageTitle: "Study buddies",
  manageHint: "Everyone on this path. Removing someone ends it for both of you.",
  buddiesTitle: "Buddies",
  removeTitle: (name: string) => `Remove ${name}?`,
  removeBody: "You will stop seeing each other's progress. You can invite them again later.",
  empty: "No buddies yet. Turn on the link and share it.",
  mascotLabel: "A friendly study buddy waving hello",
  showProgress: "Show buddies' progress",
  hereMark: (name: string) => `${name} is up to this one`,
  doneMark: (name: string) => `${name} finished this`,
  notesCount: (n: number) => `Shared notes (${n})`,
  shareNotes: "Share my notes",
  buddyNotes: "Buddy's notes",
  doneOf: (done: number, total: number) => `${done} of ${total} done`,
  day: (n: number) => `Day ${n}`,
  todayDone: "Done today",
  todayOpen: "Still to do today",
  last14: "Last 14 days",
  recentDone: "Recently finished",
  nextUp: "Up next",
  pathComplete: "Finished the whole path",
  failed: "Couldn't update your study buddy.",
  tokenInvalid: "That invite link is no longer valid.",
} as const;

/** Brand loader copy. The 300 ms show-delay lives in globals.css (.brand-loader). */
export const BRAND_LOADER_COPY = {
  srLabel: "Loading",
} as const;
