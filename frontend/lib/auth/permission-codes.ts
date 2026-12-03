export const PERMISSIONS = {
  COURSES: {
    VIEW:           "courses.view",
    ENROLL:         "courses.enroll",
    CREATE:         "courses.create",
    EDIT:           "courses.edit",
    PUBLISH:        "courses.publish",
    DELETE:         "courses.delete",
    VIEW_ANALYTICS: "courses.view_analytics",
  },
  ASSESSMENTS: {
    TAKE:             "assessments.take",
    VIEW_ASSIGNED:    "assessments.view_assigned",
    CREATE:           "assessments.create",
    EDIT:             "assessments.edit",
    PUBLISH:          "assessments.publish",
    DELETE:           "assessments.delete",
    VIEW_RESULTS:     "assessments.view_results",
    MANAGE_QUESTIONS: "assessments.manage_questions",
    MANAGE_BATCHES:   "assessments.manage_batches",
  },
  GROUPS: {
    MANAGE: "groups.manage",
  },
  PRACTICE: {
    USE: "practice.use",
  },
  MENTORING: {
    CHAT:            "mentoring.chat",
    MANAGE_BATCHES:  "mentoring.manage_batches",
    VIEW_STUDENTS:   "mentoring.view_students",
    VIEW_TICKETS:    "mentoring.view_tickets",
    ASSIGN_TICKETS:  "mentoring.assign_tickets",
    MANAGE_REPORTS:  "mentoring.manage_reports",
    VERIFY_MENTORS:  "mentoring.verify_mentors",
    MANAGE_SESSION_BOOKING: "mentoring.manage_session_booking",
    CLAIM_TICKETS:   "mentoring.claim_tickets",
  },
  MESSAGING: {
    MODERATE: "messaging.moderate",
  },
  WIKI: {
    MANAGE_SPACES: "wiki.manage_spaces",
    CREATE_SPACES: "wiki.create_spaces",
  },
  CONTENT: {
    WIKI:            "content.wiki",
    SYSTEM_DESIGN:   "content.system_design",
    PATHS:           "content.paths",
    SRS:             "content.srs",
    CERTIFICATES:    "content.certificates",
    INTERVIEW_EXP:   "content.interview_exp",
    ENTRIES:         "content.entries",
    CAPTURES:         "content.captures",
    // Approve or reject imported course releases before learners are served them.
    APPROVE:          "content.approve",
  },
  ADMIN: {
    VIEW_MEMBERS:       "admin.view_members",
    MANAGE_MEMBERS:     "admin.manage_members",
    MANAGE_ROLES:       "admin.manage_roles",
    MANAGE_PERMISSIONS: "admin.manage_permissions",
    VIEW_AUDIT_LOG:     "admin.view_audit_log",
    // Learner progress reports and their CSV export (/org/reports).
    VIEW_REPORTS:       "admin.view_reports",
    // Assign courses/paths to groups or people with due dates (/org/assignments).
    MANAGE_ASSIGNMENTS: "admin.manage_assignments",
    MANAGE_ORG:         "admin.manage_org",
    // Owner-only: domains, sign-in, integrations, activation (org_owner role).
    MANAGE_SECURITY:    "admin.manage_security",
  },
  PAYMENTS: {
    MANAGE_COUPONS: "payments.manage_coupons",
    MANAGE_REFUNDS: "payments.manage_refunds",
  },
  SUPPORT: {
    MANAGE: "support.manage",
  },
  MODERATION: {
    MANAGE: "content.moderate",
  },
  PROJECTS: {
    VIEW:    "projects.view",
    MANAGE:  "projects.manage",
    // Project Workspace (corporate-style project lifecycle) — distinct from
    // the GitLab-assignment VIEW/MANAGE pair above. CREATE grants workspace
    // creation (becomes owner); OVERSEE lets tenant_admin act as owner on
    // every workspace in the org without being a member (see 02-auth-security.md §1).
    CREATE:  "projects.create",
    OVERSEE: "projects.oversee",
  },
  CALENDAR: {
    MANAGE_EVENTS: "calendar.events.manage",
  },
  // Lab-authoring engine (composed labs: block library + recipes). Publishing a
  // built lab reuses COURSES.PUBLISH.
  LABAUTHOR: {
    COMPOSE:       "labauthor.compose",
    MANAGE_BLOCKS: "labauthor.manage_blocks",
  },
} as const


// Any-of permission sets shared by a nav item and the server guard on the page
// it links to, so the two cannot disagree. Mirror the backend route gates.
export const ACCESS = {
  // Labs catalog is author-only; learners reach labs via courses/paths/assignments.
  LABS:     [PERMISSIONS.COURSES.EDIT, PERMISSIONS.LABAUTHOR.COMPOSE],
  CALENDAR: [
    PERMISSIONS.PRACTICE.USE,
    PERMISSIONS.COURSES.CREATE,
    PERMISSIONS.MENTORING.MANAGE_BATCHES,
    PERMISSIONS.CALENDAR.MANAGE_EVENTS,
  ],
  PRACTICE: [PERMISSIONS.PRACTICE.USE],
  TEACH_HUB: [
    PERMISSIONS.COURSES.CREATE,
    PERMISSIONS.ASSESSMENTS.CREATE,
    PERMISSIONS.LABAUTHOR.COMPOSE,
  ],
} as const satisfies Record<string, readonly string[]>
