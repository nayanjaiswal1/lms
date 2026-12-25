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
  CONTESTS: {
    MANAGE: "contests.manage",
  },
  INTEGRITY: {
    REVIEW: "integrity.review",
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
    APPROVE:          "content.approve",
  },
  ADMIN: {
    VIEW_MEMBERS:       "admin.view_members",
    MANAGE_MEMBERS:     "admin.manage_members",
    MANAGE_ROLES:       "admin.manage_roles",
    MANAGE_PERMISSIONS: "admin.manage_permissions",
    VIEW_AUDIT_LOG:     "admin.view_audit_log",
    VIEW_REPORTS:       "admin.view_reports",
    MANAGE_ASSIGNMENTS: "admin.manage_assignments",
    MANAGE_ORG:         "admin.manage_org",
    MANAGE_SECURITY:    "admin.manage_security",
  },
  PAYMENTS: {
    MANAGE_COUPONS: "payments.manage_coupons",
    MANAGE_REFUNDS: "payments.manage_refunds",
    MANAGE_REGIONAL_PRICING: "payments.manage_regional_pricing",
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
    CREATE:  "projects.create",
    OVERSEE: "projects.oversee",
  },
  CALENDAR: {
    MANAGE_EVENTS: "calendar.events.manage",
  },
  LABS: {
    ATTACH: "labs.attach",
  },
  LABAUTHOR: {
    COMPOSE:       "labauthor.compose",
    MANAGE_BLOCKS: "labauthor.manage_blocks",
  },
} as const

export const ACCESS = {
  LABS:     [PERMISSIONS.COURSES.EDIT, PERMISSIONS.LABAUTHOR.COMPOSE],
  CALENDAR: [
    PERMISSIONS.PRACTICE.USE,
    PERMISSIONS.COURSES.CREATE,
    PERMISSIONS.MENTORING.MANAGE_BATCHES,
    PERMISSIONS.CALENDAR.MANAGE_EVENTS,
  ],
  PRACTICE: [PERMISSIONS.PRACTICE.USE],
  CONTESTS: [PERMISSIONS.PRACTICE.USE, PERMISSIONS.CONTESTS.MANAGE],
  AI_DRAFTS: [
    PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS,
    PERMISSIONS.COURSES.CREATE,
    PERMISSIONS.LABAUTHOR.COMPOSE,
  ],
  TEACH_HUB: [
    PERMISSIONS.COURSES.CREATE,
    PERMISSIONS.ASSESSMENTS.CREATE,
    PERMISSIONS.LABAUTHOR.COMPOSE,
  ],
} as const satisfies Record<string, readonly string[]>
