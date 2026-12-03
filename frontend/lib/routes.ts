const ROUTES = {
  // Public
  HOME:                "/",
  ORG_LANDING:         "/org",
  COURSES:             "/courses",
  COURSES_BROWSE:      "/courses/browse",
  COURSES_ARCHIVED:    "/courses/archived",
  DEMO:                "/demo",
  DEMO_TOUR:           "/demo/tour",
  demoTour:            (tab: string, selection?: string) => (tab === "dashboard" ? "/demo/tour" : `/demo/tour/${tab}${selection ? `/${selection}` : ""}`),
  LEGAL_TERMS:         "/legal/terms",
  LEGAL_PRIVACY:       "/legal/privacy",
  LEGAL_REFUND_POLICY: "/legal/refund-policy",
  LEGAL_GRIEVANCE:     "/legal/grievance",
  LEGAL_SECURITY:      "/legal/security",
  LEGAL_COOKIES:       "/legal/cookies",
  LEGAL_ACCEPTABLE_USE: "/legal/acceptable-use",
  LEGAL_DPA:           "/legal/dpa",
  CONTACT:             "/contact",

  // Auth
  LOGIN:               "/login",
  LOGIN_MFA:           "/login/mfa",
  REGISTER:            "/register",
  FORGOT_PASSWORD:     "/forgot-password",
  RESET_PASSWORD:      "/reset-password",
  VERIFY_EMAIL:        "/verify-email",
  ORG_SELECT:          "/org-select",
  AUTH_CALLBACK:       "/auth/callback",
  // Invite-email landing pages (links built by backend jobs/handlers).
  ORG_JOIN:            "/orgs/join",
  GROUP_INVITATION:    "/invitations/accept",

  // Onboarding
  ONBOARDING:          "/onboarding",

  // Student
  DASHBOARD:           "/dashboard",
  LAST_VISITED:        "/last-visited",
  LAST_VISITED_RESET:  "/last-visited/reset",
  LEARN:               "/learn",
  TEACH:               "/teach",
  TEACH_ANALYTICS:     "/teach/analytics",
  LIBRARY:             "/library",
  NOW:                 "/now",
  PLAN:                "/plan",
  BOARD:               "/board",
  GITLAB_PLANNING:     "/gitlab/planning",
  // The mobile "Active Task" pane and its section: /gitlab/planning/task[/<section>]
  gitlabPlanningTask:  (section?: string) => (section ? `/gitlab/planning/task/${section}` : "/gitlab/planning/task"),
  GITLAB_ISSUES:       "/gitlab/issues",
  HABITS:              "/habits",
  CALENDAR:            "/calendar",
  CALENDAR_SESSIONS:   "/calendar/sessions",
  LEADERBOARD:         "/leaderboard",
  REVIEW:              "/learning/revision",
  WEEKLY_RECAP:        "/learning/recap",
  LEARNING:            "/learning",
  LEARNING_IMPROVING:  "/learning/improving",
  LEARNING_RESOLVED:   "/learning/resolved",
  LEARNING_KNOWLEDGE:  "/learning/knowledge",
  LEARNING_SUBJECTS:   "/learning/subjects",
  // Subject and concept keys can hold "/", so each is one encoded path segment.
  learningSubject:     (subject: string) => `/learning/subjects/${encodeURIComponent(subject)}`,
  learningConcept:     (subject: string, concept: string) => `/learning/subjects/${encodeURIComponent(subject)}/${encodeURIComponent(concept)}`,
  PATHS:               "/paths",
  PATHS_NEW:           "/paths/new",
  PATHS_GENERATE:      "/paths/new/generate",
  // The journal is the second view of /diary (diary/layout.tsx switches between them); /journal redirects here.
  JOURNAL:             "/diary/journal",
  JOURNAL_NEW:         "/journal/new",
  CAPTURES:            "/captures",
  DIARY:               "/diary",
  diaryEntry:          (date: string) => `/diary/${date}`,

  // Mentoring
  MENTORING:               "/mentoring",
  TICKETS:                 "/tickets",
  MENTORING_TICKETS:       "/tickets?kind=mentorship",
  MENTORING_CONVERSATIONS: "/mentoring/conversations",

  // Mentor directory
  MENTORS:             "/mentors",

  // Mentor session booking
  SESSION_CREDITS:          "/sessions/credits",
  SESSION_AVAILABILITY:     "/mentoring/availability",
  SESSION_BOOKING_SETTINGS: "/settings/session-booking",

  // Courses — "/courses" already serves both students and staff, branching
  // by permission (see app/(app)/courses/page.tsx)
  COURSE_NEW:              "/courses/new",
  BUNDLE_NEW:              "/bundles/new",

  // Assessments — "/assessments" now serves both students and staff,
  // branching by permission (see app/(app)/assessments/page.tsx)
  ASSESSMENT_NEW:          "/assessments/new",

  // Question bank
  QUESTION_BANK:           "/question-bank",

  // Groups (rosters, courses, assessments, projects)
  GROUPS:                  "/groups",
  GROUP_PROJECTS:          "/groups/projects",
  GROUP_PROJECTS_NEW:      "/groups/projects/new",

  // Project Workspace — corporate-style project lifecycle (distinct from the
  // GitLab-assignment PROJECTS_* routes above and the marketplace PROJECTS_*
  // routes below them).
  WORKSPACES:     "/workspaces",
  WORKSPACES_NEW: "/workspaces/new",
  WORKSPACES_DISCOVER:    "/workspaces/discover",

  // Assessments — student
  ASSESSMENTS:         "/assessments",

  // Interview Prep — single entry point for both quick topic drills and a
  // full job-title/JD-derived scored mock test (see plan_type on PrepPlan)
  INTERVIEW_PREP:      "/interview-prep",
  INTERVIEW_PREP_NEW:  "/interview-prep/new",

  // Interview practice readiness
  INTERVIEW_PROGRESS:  "/interview/progress",
  INTERVIEW_SKILLS:    "/interview/skills",

  // Tools (feature-gated)
  WIKI:                "/wiki",

  // Algorithm Visualizer — personal tool, ungated
  ALGO_VISUALIZER:     "/algo-visualizer",

  // Interview Experiences — crowd-sourced company/position Q&A board.
  INTERVIEW_EXP:       "/interview-exp",
  INTERVIEW_EXP_NEW:   "/interview-exp/new",
  INTERVIEW_EXP_FAQ:   "/interview-exp/faq",

  // Platform
  BILLING:             "/billing",

  // Highlights (AI-assisted text selection + saved revision)
  HIGHLIGHTS:          "/learning/highlights",

  // Support — general-purpose helpdesk tickets. /support is the learner's own
  // tickets; /support/queue is the staff queue (support.manage).
  SUPPORT:             "/support",
  SUPPORT_QUEUE:       "/tickets?kind=support",

  // Focus Wall — personal sticky-note corkboard
  FOCUS_WALL:          "/focus-wall",

  // Settings
  SETTINGS_PROFILE:               "/settings/profile",
  settingsProfileTab:             (tab: string) => (tab === "overview" ? "/settings/profile" : `/settings/profile/${tab}`),
  SETTINGS_PREFERENCES:           "/settings/preferences",
  SETTINGS_SECURITY:              "/settings/security",
  SETTINGS_PRIVACY:               "/settings/privacy",
  SETTINGS_INTEGRATIONS:          "/settings/integrations",
  SETTINGS_INTEGRATIONS_ACTIVITY: "/settings/integrations/activity",

  // Legal — consent holding page shown when a policy version changes
  LEGAL_ACCEPT:        "/legal/accept",

  // Admin — RBAC
  ADMIN_RBAC_ROLES:        "/admin/rbac/roles",
  ADMIN_RBAC_PERMISSIONS:  "/admin/rbac/permissions",
  USERS:                   "/users",
  userDetail:              (id: string)                        => `/users/${id}`,
  userDetailTab:           (id: string, tab: string)           => (tab === "overview" ? `/users/${id}` : `/users/${id}/${tab}`),

  // Admin — Labs
  ADMIN_LABS_WARM_POOLS:   "/admin/labs/warm-pools",
  ADMIN_LABS_USAGE:        "/admin/labs/usage",

  // Admin — Payments
  ADMIN_COUPONS:           "/admin/coupons",

  // Admin — Moderation
  ADMIN_CONTENT_REPORTS:   "/admin/content-reports",

  // Platform Admin (super_admin console — cross-tenant)
  PLATFORM_HOME:           "/platform",
  PLATFORM_LABS:           "/platform/labs",
  PLATFORM_JOBS:           "/platform/jobs",
  PLATFORM_HIGHLIGHTS:            "/platform/highlights",
  PLATFORM_HIGHLIGHTS_BY_SOURCE:  "/platform/highlights/by-source",
  PLATFORM_HIGHLIGHTS_BY_MODEL:   "/platform/highlights/by-model",
  PLATFORM_FEATURES:       "/platform/features",
  PLATFORM_FEATURE_GROUPS: "/platform/feature-groups",
  PLATFORM_PRICING:        "/platform/pricing",
  PLATFORM_LAB_ECONOMICS:  "/platform/lab-economics",
  PLATFORM_WHATS_NEW:      "/platform/whats-new",
  PLATFORM_ACCESS_REQUESTS: "/platform/access-requests",
  PLATFORM_SITE_STATUS: "/platform/site-status",
  PLATFORM_USERS: "/platform/users",
  PLATFORM_USERS_ERASED: "/platform/users/erased",
  PLATFORM_AUDIT_LOG: "/platform/audit-log",
  PLATFORM_ORGS: "/platform/orgs",
  PLATFORM_PAYMENTS: "/platform/payments",
  PLATFORM_PAYMENTS_WEBHOOKS: "/platform/payments/webhooks",
  PLATFORM_PAYMENTS_REVENUE: "/platform/payments/revenue",
  PLATFORM_AI_USAGE: "/platform/ai-usage",
  PLATFORM_AI_USAGE_ORGS: "/platform/ai-usage/orgs",
  PLATFORM_EMAIL: "/platform/email",
  PLATFORM_EMAIL_SUPPRESSIONS: "/platform/email/suppressions",
  PLATFORM_CHANGE_REQUESTS: "/platform/change-requests",
  PLATFORM_CHANGE_REQUESTS_HISTORY: "/platform/change-requests/history",
  platformUser:            (userId: string) => `/platform/users/${userId}`,
  platformJob:             (id: string) => `/platform/jobs/${id}`,
  platformPurchase:        (purchaseID: string) => `/platform/payments/purchases/${purchaseID}`,
  platformOrg:             (orgID: string) => `/platform/orgs/${orgID}`,
  platformOrgQuotas:       (orgID: string) => `/platform/orgs/${orgID}/quotas`,
  platformOrgFeatures:     (orgID: string) => `/platform/features/${orgID}`,

  // Org management
  ORG_CREATE:              "/org/create",
  ORG_SETUP:               "/org/setup",
  ORG_SETTINGS:            "/org/settings",
  ORG_SETTINGS_DOMAINS:    "/org/settings/domains",
  ORG_SETTINGS_AUTH:       "/org/settings/authentication",
  ORG_SETTINGS_AUDIT:      "/org/settings/audit-log",
  ORG_SETTINGS_JOBS:       "/org/settings/jobs",
  ORG_SETTINGS_INVITES:    "/org/settings/invites",
  ORG_SETTINGS_INTEGRATIONS: "/org/settings/integrations",
  ORG_SETTINGS_LABS:       "/org/settings/labs",
  ORG_SETTINGS_CONTENT_APPROVAL: "/org/settings/content-approval",
  ORG_SETTINGS_USAGE:      "/org/settings/usage",
  ORG_SETTINGS_DATA:       "/org/settings/data",
  ORG_REPORTS:             "/org/reports",
  ORG_ASSIGNMENTS:         "/org/assignments",
  orgAssignment:        (id: string) => `/org/assignments/${id}`,
  orgReportsCourse:     (courseId: string) => `/org/reports/courses/${courseId}`,
  orgSettingsJobs:      (orgId: string) => `/org/settings/jobs/${orgId}`,
  orgSettingsJob:       (orgId: string, jobId: string) => `/org/settings/jobs/${orgId}/${jobId}`,

  // Dynamic builders
  course:                   (slug: string)                      => `/courses/${slug}`,
  courseLearn:              (slug: string)                      => `/courses/${slug}/learn`,
  courseLearnModule:        (slug: string, moduleId: string)    => `/courses/${slug}/learn/${moduleId}`,
  courseSolve:              (slug: string, problem: string)     => `/courses/${slug}/solve/${problem}`,
  courseReceipt:            (slug: string, purchaseId: string)  => `/courses/${slug}/checkout/receipt/${purchaseId}`,
  module:                   (slug: string, moduleId: string)    => `/courses/${slug}/${moduleId}`,
  courseEdit:               (slug: string)                      => `/courses/${slug}/edit`,
  courseEditSettings:       (slug: string)                      => `/courses/${slug}/edit/settings`,
  courseEditAnalytics:      (slug: string)                      => `/courses/${slug}/edit/analytics`,
  courseEditRevision:       (slug: string)                      => `/courses/${slug}/edit/revision`,
  bundle:                   (slug: string)                      => `/bundles/${slug}`,
  bundleEdit:               (slug: string)                      => `/bundles/${slug}/edit`,
  group:                    (id: string)                        => `/groups/${id}`,
  groupTab:                 (id: string, tab: string)           => (tab === "members" ? `/groups/${id}` : `/groups/${id}/${tab}`),
  groupProjects:            (id: string)                        => `/groups/${id}/projects`,
  groupProjectsNew:         (id: string)                        => `/groups/${id}/projects/new`,
  groupProject:             (id: string, projectId: string)     => `/groups/${id}/projects/${projectId}`,
  groupProjectTab:          (id: string, projectId: string, tab: string) => (tab === "teams" ? `/groups/${id}/projects/${projectId}` : `/groups/${id}/projects/${projectId}/${tab}`),
  // Group-less (workspace-origin) projects live under /groups/projects/<id>; a null group id picks that space.
  projectTab:               (groupId: string | null, projectId: string, tab: string): string => {
    const base = groupId ? `/groups/${groupId}/projects/${projectId}` : `/groups/projects/${projectId}`;
    return tab === "teams" ? base : `${base}/${tab}`;
  },
  assessmentEdit:           (id: string)                        => `/assessments/${id}/edit`,
  assessmentEditGroups:     (id: string)                        => `/assessments/${id}/edit/groups`,
  assessmentEditSettings:   (id: string)                        => `/assessments/${id}/edit/settings`,
  assessmentResults:        (id: string)                        => `/assessments/${id}/results`,
  assessmentReview:         (id: string)                        => `/assessments/${id}/review`,
  mentoringTicketDetail:    (id: string)                        => `/mentoring/tickets/${id}`,
  mentoringTicketChat:      (id: string)                        => `/mentoring/tickets/${id}/chat`,
  mentor:                   (id: string)                        => `/mentors/${id}`,
  session:                  (id: string)                        => `/sessions/${id}`,
  menteeProgress:           (studentId: string)                 => `/mentoring/mentees/${studentId}`,
  mentorConversation:       (id: string)                        => `/mentoring/conversations/${id}/chat`,
  platformFeatureGroup:     (slug: string)                      => `/platform/feature-groups/${slug}`,
  practiceSession:          (id: string)                        => `/practice/${id}`,
  interviewPrepPlan:        (id: string)                        => `/interview-prep/${id}`,
  interviewPrepCoding:      (id: string)                        => `/interview-prep/${id}/coding`,
  interviewPrepReport:      (id: string)                        => `/interview-prep/${id}/report`,
  certificate:              (uuid: string)                      => `/certificates/${uuid}`,
  learningPath:             (slug: string)                      => `/paths/${slug}`,
  pathJoin:                 (slug: string)                      => `/paths/join/${slug}`,
  journalEdit:              (id: string)                        => `/journal/${id}/edit`,
  assessmentTake:           (id: string)                        => `/assessments/${id}/take`,
  assessmentResult:         (attemptId: string)                 => `/assessments/result/${attemptId}`,
  attemptProctoring:        (attemptId: string)                 => `/assessments/attempts/${attemptId}/proctoring`,
  courseFinalTest:          (slug: string)                     => `/courses/${slug}/final-test`,
  courseRevision:           (slug: string)                     => `/courses/${slug}/revision`,
  courseFaq:                (slug: string)                     => `/courses/${slug}/faq`,
  courseReviews:            (slug: string)                     => `/courses/${slug}/reviews`,
  courseCheckoutReturn:     (slug: string)                     => `/courses/${slug}/checkout/return`,
  wikiSpace:                (spaceSlug: string)                 => `/wiki/${spaceSlug}`,
  wikiPage:                 (spaceSlug: string, ...path: string[]) => `/wiki/${spaceSlug}/${path.join("/")}`,
  interviewExpPost:         (id: string)                        => `/interview-exp/${id}`,
  wikiEdit:                 (spaceSlug: string, ...path: string[]) => `/wiki/${spaceSlug}/edit/${path.join("/")}`,
  publicProfile:            (slug: string)                      => `/u/${slug}`,

  // Labs
  LABS:                     "/labs",
  LABS_CATALOG:             "/labs/catalog",
  lab:                      (labId: string)                     => `/labs/${labId}`,
  labSession:               (sessionId: string)                 => `/labs/sessions/${sessionId}`,
  labSessionResult:         (sessionId: string)                 => `/labs/sessions/${sessionId}/result`,

  // Debug lab builder (instructor)
  LAB_BUILDER:              "/teach/labs",
  LAB_BUILDER_BLOCKS:       "/teach/labs/blocks",
  labBuilderNew:            (courseId?: string, sectionId?: string) =>
    courseId && sectionId ? `/teach/labs/new?course=${courseId}&section=${sectionId}` : "/teach/labs/new",
  labBuilderRecipe:         (recipeId: string, step?: string)   => step ? `/teach/labs/${recipeId}?step=${step}` : `/teach/labs/${recipeId}`,
  labBuilderBlock:          (blockId: string)                   => `/teach/labs/blocks/${blockId}`,
  labBuilderBlockNew:       (kind?: string)                     => kind ? `/teach/labs/blocks/new?kind=${kind}` : "/teach/labs/blocks/new",
  labBuilderBlockEdit:      (blockId: string)                   => `/teach/labs/blocks/${blockId}/edit`,

  // Hiring / public assessment (no login required)
  hireLanding:              (code: string)                      => `/hire/${code}`,

  // Calendar invite acceptance (no login required)
  calendarInviteAccept:     (token: string)                     => `/calendar/invite/${token}`,

  // Project Workspace
  workspace:              (id: string) => `/workspaces/${id}`,
  workspaceCheckpoints:   (id: string) => `/workspaces/${id}/checkpoints`,
  workspaceInterests:     (id: string) => `/workspaces/${id}/interests`,
  workspaceMembers:       (id: string) => `/workspaces/${id}/members`,
  workspaceTracks:        (id: string) => `/workspaces/${id}/tracks`,
  workspaceOnboarding:    (id: string) => `/workspaces/${id}/onboarding`,
  workspaceRequirement:   (id: string) => `/workspaces/${id}/requirement`,
  workspaceSettings:      (id: string) => `/workspaces/${id}/settings`,
  workspaceBoard:         (id: string) => `/workspaces/${id}/board`,
  workspaceList:          (id: string) => `/workspaces/${id}/list`,
  workspaceItem:          (id: string, key: string) => `/workspaces/${id}/items/${key}`,
  workspaceBrief:         (id: string) => `/workspaces/${id}/brief`,
  workspaceBugs:          (id: string) => `/workspaces/${id}/bugs`,
  workspaceMeetings:      (id: string) => `/workspaces/${id}/meetings`,
  workspaceDashboard:     (id: string) => `/workspaces/${id}/dashboard`,
  workspaceSprints:       (id: string) => `/workspaces/${id}/sprints`,
  workspaceReleases:      (id: string) => `/workspaces/${id}/releases`,
  workspaceFeedback:      (id: string) => `/workspaces/${id}/feedback`,
  workspaceMemberReport:  (id: string, userId: string) => `/workspaces/${id}/members/${userId}/report`,
  // Public workspace share link (no login required)
  joinWorkspace:          (token: string) => `/join/${token}`,
} as const;

const COURSE_LEARN_ROUTE = /^\/courses\/[^/]+\/learn\/[^/]+/;

/** True for the course module reader (`/courses/:slug/learn/:moduleId`) — the
 * one page that hides the product sidebar for a distraction-free read. */
export function isCourseLearnRoute(pathname: string): boolean {
  return COURSE_LEARN_ROUTE.test(pathname);
}

const PROCTORED_ASSESSMENT_ROUTE = /^\/assessments\/[^/]+\/take(\/|$)/;

/** True for the proctored assessment-taking flow (`/assessments/:id/take`) —
 * camera/mic capture and monitoring rules, so no floating global UI (e.g. the
 * active-lab resume bar) should render on top of it. */
export function isProctoredAssessmentRoute(pathname: string): boolean {
  return PROCTORED_ASSESSMENT_ROUTE.test(pathname);
}

/** Where the brand mark goes: the saved landing page, or the dashboard when none is saved or it is "last visited" (that one only applies when the app opens; as a click target it bounces back to the current page). */
export function homeHref(landing: string | null | undefined): string {
  return landing && landing !== ROUTES.LAST_VISITED ? landing : ROUTES.DASHBOARD;
}

export default ROUTES;
