import {
  LayoutDashboard,
  BookOpen,
  MessageSquare,
  FileText,
  ListChecks,
  ClipboardCheck,
  ClipboardList,
  FileQuestion,
  Users,
  User,
  GraduationCap,
  Bug,
  Wrench,
  Shield,
  UserCheck,
  Ticket,
  LifeBuoy,
  BookmarkCheck,
  Calendar,
  FolderTree,
  Briefcase,
  Bot,
  TicketPercent,
  Lock,
  Flag,
  Building2,
  Inbox,
  PenLine,
  Binary,
  BarChart3,
  RefreshCw,
  CalendarRange,
  Target,
  Library,
  Presentation,
  CreditCard,
  SlidersHorizontal,
  Brain,
  NotebookPen,
  type LucideIcon,
} from "lucide-react";
import ROUTES from "@/lib/routes";
import { FEATURES, type Feature } from "@/lib/features";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { usePermissions } from "@/lib/auth/permissions";
import { isPermitted } from "@/lib/auth/permission-filter";
import { platformGroupsFor } from "@/lib/platform-nav";
import { isPlatformStaff } from "@/lib/platform";
import { useTerminology } from "@/lib/terminology-context";
import { useFeatureFlags } from "@/lib/feature-context";
import { type Terminology } from "@/lib/terminology";

// ─────────────────────────────────────────────
// Nav item shape
// `feature`          — if present, item is wrapped in <AccessGate> automatically.
// `requiredPermission` — RBAC permission code(s); item hidden unless the user
//                       holds it. An array is an any-of check (e.g. a hub
//                       entry that should show if the user can reach any one
//                       of the pages it links to).
// `hideForPermission`  — inverse of the above; item hidden if user holds it (or,
//                       for an array, ANY of them) — e.g. the learner-facing
//                       mentor directory is hidden from instructors, mentors
//                       and admins, who have their own mentoring surfaces.
// `hub`              — entry point to a hub page: visible only if at least one
//                       of the hub's own items is visible to the user.
// `coveredBy`        — hidden while that item is listed, because its page links to this one.
// `mode`             — how to gate: badge (show with badge), hide (remove entirely).
// `hideFromBottomNav` — item stays in the sidebar/drawer but never occupies
//                       one of the 4 mobile bottom-nav slots (e.g. Help &
//                       Support — reachable via the Menu drawer instead).
// ─────────────────────────────────────────────

interface NavItem {
  label:               string;
  /** One line shown under the title in the top-bar menus. */
  description?:        string;
  href:                string;
  icon:                LucideIcon;
  feature?:            Feature;
  requiredPermission?: string | string[];
  hideForPermission?:  string | string[];
  hub?:                () => NavGroup[];
  coveredBy?:          () => NavItem;
  mode?:               "badge" | "hide";
  exact?:              boolean;
  hideFromBottomNav?:  boolean;
}

export interface NavGroup {
  label?: string;
  items:  NavItem[];
}

// ─────────────────────────────────────────────
// SETTINGS SIDEBAR
// ─────────────────────────────────────────────

export const SETTINGS_NAV: NavGroup[] = [
  {
    label: "Account",
    items: [
      { label: "Profile",      href: ROUTES.SETTINGS_PROFILE,      icon: User },
      { label: "Preferences",  href: ROUTES.SETTINGS_PREFERENCES,  icon: SlidersHorizontal, exact: true },
      { label: "Security",     href: ROUTES.SETTINGS_SECURITY,     icon: Shield, exact: true },
      { label: "Privacy",      href: ROUTES.SETTINGS_PRIVACY,      icon: Lock,   exact: true },
      { label: "Integrations", href: ROUTES.SETTINGS_INTEGRATIONS, icon: Bot,    exact: true },
      // public: every signed-in user sees their own plan, entitlements and usage.
      { label: "Billing",      href: ROUTES.BILLING,               icon: CreditCard, exact: true },
    ],
  },
];

// ─────────────────────────────────────────────
// ALL NAV ITEMS — permission-keyed catalogue
//
// The sidebar renders items from this map filtered by the current user's
// effective RBAC permissions. No role names ever appear here.
// The backend returns permission codes; the frontend renders only items
// whose requiredPermission is in that set.
// ─────────────────────────────────────────────

export const ALL_NAV_ITEMS: Record<string, NavItem> = {
  // public: every signed-in user lands here; it only shows what they can access.
  dashboard: {
    label: "Dashboard",
    href:  ROUTES.DASHBOARD,
    icon:  LayoutDashboard,
    exact: true,
  },
  courses: {
    label:               "Courses",
    description:         "Pick up your enrolled courses",
    href:                ROUTES.COURSES,
    icon:                GraduationCap,
    feature:             FEATURES.COURSES,
    requiredPermission:  PERMISSIONS.COURSES.VIEW,
    mode:                "badge",
  },
  interview_prep: {
    label:               "Interview",
    description:         "Mock interviews, answer review and real interview experiences",
    href:                ROUTES.INTERVIEW_PREP,
    icon:                ClipboardCheck,
    feature:             FEATURES.PRACTICE_AI,
    requiredPermission:  PERMISSIONS.PRACTICE.USE,
    mode:                "badge",
  },
  labs: {
    label:              "Labs",
    description:         "Hands-on practice in real environments",
    href:               ROUTES.LABS_CATALOG,
    icon:               Bug,
    requiredPermission: [...ACCESS.LABS],
  },
  assessments: {
    label:               "Assessments",
    description:         "Quizzes and tests to check your level",
    href:                ROUTES.ASSESSMENTS,
    icon:                ClipboardCheck,
    feature:             FEATURES.ASSESSMENTS,
    requiredPermission:  PERMISSIONS.ASSESSMENTS.TAKE,
    mode:                "badge",
  },
  mentors: {
    label:              "Mentors",
    description:         "Find a mentor and book time",
    href:               ROUTES.MENTORS,
    icon:               UserCheck,
    requiredPermission: PERMISSIONS.MENTORING.CHAT,
    // Learner directory only: instructors, mentors and admins have their own
    // mentoring surfaces.
    hideForPermission:  [
      PERMISSIONS.MENTORING.VIEW_TICKETS,
      PERMISSIONS.MENTORING.MANAGE_BATCHES,
      PERMISSIONS.ADMIN.MANAGE_ROLES,
    ],
  },
  // public: every signed-in user can raise a ticket.
  support: {
    label:  "Help & Support",
    href:   ROUTES.SUPPORT,
    icon:   LifeBuoy,
    hideFromBottomNav: true,
    exact: true,
  },
  learn_hub: {
    label: "Learn",
    href:  ROUTES.LEARN,
    icon:  BookOpen,
    hub:   () => LEARN_HUB_GROUPS,
  },
  teach_hub: {
    label:              "Instructor",
    href:               ROUTES.TEACH,
    icon:               Presentation,
    requiredPermission: [...ACCESS.TEACH_HUB],
  },
  calendar: {
    label:              "Calendar",
    description:         "Sessions, deadlines and events",
    href:               ROUTES.CALENDAR,
    icon:               Calendar,
    requiredPermission: [...ACCESS.CALENDAR],
  },
  highlights: {
    label:              "Saved Highlights",
    description:         "Passages you saved from lessons",
    href:               ROUTES.HIGHLIGHTS,
    icon:               BookmarkCheck,
    requiredPermission: [...ACCESS.PRACTICE],
  },
  review: {
    label:              "Revision",
    description:         "Spaced revision of what you learned",
    href:               ROUTES.REVIEW,
    icon:               RefreshCw,
    requiredPermission: PERMISSIONS.CONTENT.SRS,
  },
  weekly_recap: {
    label:              "Weekly recap",
    description:         "Your week, compared with the one before",
    href:               ROUTES.WEEKLY_RECAP,
    icon:               CalendarRange,
    requiredPermission: PERMISSIONS.CONTENT.SRS,
  },
  learning: {
    label:              "My learning",
    description:         "Weak spots, revision and highlights",
    href:               ROUTES.LEARNING,
    icon:               Target,
    requiredPermission: [...ACCESS.PRACTICE],
  },
  knowledge: {
    label:              "What I know",
    description:         "Your knowledge by topic, with the gaps and stuck points",
    href:               ROUTES.LEARNING_KNOWLEDGE,
    icon:               Brain,
    requiredPermission: [...ACCESS.PRACTICE],
    feature:            FEATURES.KNOWLEDGE_MEMORY,
  },
  notebook: {
    label:              "Notebook",
    description:         "One page per concept: notes, revision, mistakes and attempts",
    href:               ROUTES.LEARNING_SUBJECTS,
    icon:               NotebookPen,
    requiredPermission: [...ACCESS.PRACTICE],
    feature:            FEATURES.KNOWLEDGE_MEMORY,
  },
  algo_visualizer: {
    label:              "Algorithm Visualizer",
    description:         "Step through algorithms visually",
    href:               ROUTES.ALGO_VISUALIZER,
    icon:               Binary,
    requiredPermission: [...ACCESS.PRACTICE],
  },
  paths: {
    label:               "Paths",
    description:         "Problem lists and learning roadmaps",
    href:                ROUTES.PATHS,
    icon:                ListChecks,
    feature:             FEATURES.PATH_TRACKER,
    requiredPermission:  PERMISSIONS.CONTENT.PATHS,
    mode:                "badge",
  },
  captures: {
    label:               "Captures",
    description:         "Screenshots, PDFs and links inbox",
    href:                ROUTES.CAPTURES,
    icon:                Inbox,
    requiredPermission:  PERMISSIONS.CONTENT.CAPTURES,
    feature:             FEATURES.CAPTURES,
    mode:                "hide",
  },
  diary: {
    label:               "Diary",
    description:         "Daily notes and learning journal",
    href:                ROUTES.DIARY,
    icon:                PenLine,
    requiredPermission:  PERMISSIONS.CONTENT.ENTRIES,
    mode:                "badge",
  },
  wiki: {
    label:               "Wiki",
    description:         "Notes and docs you can search",
    href:                ROUTES.WIKI,
    icon:                FileText,
    feature:             FEATURES.WIKI,
    requiredPermission:  PERMISSIONS.CONTENT.WIKI,
    mode:                "hide",
  },
  interview_exp: {
    label:               "Interview Experiences",
    description:         "Real interview stories from learners",
    href:                ROUTES.INTERVIEW_EXP,
    icon:                MessageSquare,
    feature:             FEATURES.INTERVIEW_EXP,
    requiredPermission:  PERMISSIONS.CONTENT.INTERVIEW_EXP,
    // Reached through the Interview hub's Experiences tab for anyone who has that hub.
    coveredBy:           () => ALL_NAV_ITEMS.interview_prep,
    mode:                "badge",
  },
  // system_design / interview_board / load_test nav items removed: those
  // routes (/design, /interview, /load-test) have no page.tsx yet. Re-add
  // once each ships. FEATURES.SYSTEM_DESIGN etc. stay defined — still used
  // by the in-course design canvas (components/courses/design-canvas.tsx).
  instructor_assessments: {
    label:               "Assessments",
    description:         "Author and grade assessments",
    href:                ROUTES.ASSESSMENTS,
    icon:                ClipboardCheck,
    feature:             FEATURES.ASSESSMENTS,
    requiredPermission:  PERMISSIONS.ASSESSMENTS.CREATE,
    mode:                "badge",
  },
  question_bank: {
    label:               "Question Bank",
    description:         "Reusable questions for tests",
    href:                ROUTES.QUESTION_BANK,
    icon:                FileQuestion,
    feature:             FEATURES.ASSESSMENTS,
    requiredPermission:  PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS,
    mode:                "badge",
  },
  // One entry for the whole Groups area (rosters, courses, assessments,
  // projects). Mentors reach the same page as managers, scoped to the groups
  // they mentor; the Projects half is a switcher inside the area, not a nav item.
  groups: {
    label:               "Groups",
    description:         "Rosters, courses and projects",
    href:                ROUTES.GROUPS,
    icon:                FolderTree,
    requiredPermission:  [PERMISSIONS.GROUPS.MANAGE, PERMISSIONS.MENTORING.MANAGE_BATCHES],
  },
  // Gated on projects.view, not projects.create: creating a workspace needs
  // create, but anyone who can view can be invited into someone else's
  // workspace — the create button on /workspaces is what's gated on create.
  workspaces: {
    label:              "Workspaces",
    description:         "Boards and lists for your projects",
    href:               ROUTES.WORKSPACES,
    icon:               Briefcase,
    requiredPermission: PERMISSIONS.PROJECTS.VIEW,
  },
  // One inbox for mentorship questions and support tickets; /tickets shows
  // the kinds the viewer's permissions allow.
  tickets: {
    label:               "Tickets",
    description:         "Support and mentorship requests",
    href:                ROUTES.TICKETS,
    icon:                Ticket,
    requiredPermission:  [
      PERMISSIONS.SUPPORT.MANAGE,
      PERMISSIONS.MENTORING.VIEW_TICKETS,
    ],
  },

  admin_rbac: {
    label:               "Roles & Permissions",
    description:         "Who can do what",
    href:                ROUTES.ADMIN_RBAC_ROLES,
    icon:                Shield,
    requiredPermission:  PERMISSIONS.ADMIN.MANAGE_ROLES,
  },
  admin_users: {
    label:               "Users",
    description:         "People in your organisation",
    href:                ROUTES.USERS,
    icon:                Users,
    requiredPermission:  PERMISSIONS.ADMIN.VIEW_MEMBERS,
  },
  admin_coupons: {
    label:               "Coupons",
    description:         "Discount codes",
    href:                ROUTES.ADMIN_COUPONS,
    icon:                TicketPercent,
    requiredPermission:  PERMISSIONS.PAYMENTS.MANAGE_COUPONS,
  },
  admin_content_reports: {
    label:               "Content Reports",
    description:         "Review reported content",
    href:                ROUTES.ADMIN_CONTENT_REPORTS,
    icon:                Flag,
    requiredPermission:  PERMISSIONS.MODERATION.MANAGE,
  },
  org_reports: {
    label:               "Learner Reports",
    description:         "Progress, scores and CSV export",
    href:                ROUTES.ORG_REPORTS,
    icon:                BarChart3,
    requiredPermission:  PERMISSIONS.ADMIN.VIEW_REPORTS,
  },
  org_assignments: {
    label:               "Assignments",
    description:         "Assign courses and paths with due dates",
    href:                ROUTES.ORG_ASSIGNMENTS,
    icon:                ClipboardList,
    requiredPermission:  PERMISSIONS.ADMIN.MANAGE_ASSIGNMENTS,
  },
  org_settings: {
    label:               "Organization Settings",
    description:         "Domains, sign-in and integrations",
    href:                ROUTES.ORG_SETTINGS,
    icon:                Building2,
    requiredPermission:  PERMISSIONS.ADMIN.MANAGE_ORG,
  },

  manage_courses: {
    label:               "Courses",
    description:         "Create and edit your courses",
    href:                ROUTES.COURSE_NEW,
    icon:                GraduationCap,
    feature:             FEATURES.COURSES,
    requiredPermission:  PERMISSIONS.COURSES.CREATE,
    mode:                "badge",
  },
  course_analytics: {
    label:               "Course Analytics",
    description:         "Progress and engagement per course",
    href:                ROUTES.TEACH_ANALYTICS,
    icon:                BarChart3,
    feature:             FEATURES.COURSES,
    requiredPermission:  PERMISSIONS.COURSES.VIEW_ANALYTICS,
    mode:                "badge",
  },

  lab_builder: {
    label:               "Labs",
    description:         "Build, publish and browse labs",
    href:                ROUTES.LAB_BUILDER,
    icon:                Wrench,
    requiredPermission:  PERMISSIONS.LABAUTHOR.COMPOSE,
  },
  library: {
    label:               "Library",
    description:         "Shared labs, quizzes and notes",
    href:                ROUTES.LIBRARY,
    icon:                Library,
    requiredPermission:  PERMISSIONS.COURSES.EDIT,
  },
};

// ─────────────────────────────────────────────
// VISIBLE NAV GROUPS — shared filtering logic.
//
// Used by the desktop sidebar, the mobile drawer/bottom-nav and both hub pages
// so permission filtering lives in exactly one place.
// ─────────────────────────────────────────────

// Nav items whose label carries the word "Group"/"Groups" — the org-flavored
// noun (Class/Cohort/Team depending on org type). A word-boundary replace
// (not a full label swap) so prefixed labels like "My Groups" keep their
// "My " and become "My Classes". Scoped to the groups item only:
// the separate 1:1 mentoring-ticket system (ROUTES.MENTORS directory, and the
// per-ticket chat reached from a mentor's profile) is a distinct support
// feature, not the class-teacher concept, so it keeps its own wording.
const BATCH_LABEL_HREFS = new Set<string>([ROUTES.GROUPS]);

function applyTerminology(label: string, t: Terminology): string {
  return label.replace(/\bGroups\b/g, t.classPlural).replace(/\bGroup\b/g, t.class_);
}

type FeatureFlags = ReturnType<typeof useFeatureFlags>;

// Same outcome as requireAccess on the page: an item stays only if its page opens, or offers an unlock.
function isFeatureListed({ feature, mode }: NavItem, flags: FeatureFlags): boolean {
  if (!feature) return true;
  if (!flags.orgFeatures.has(feature)) return false;
  return flags.entitlements.has(feature) || (mode !== "hide" && Boolean(flags.lockedInfo[feature]));
}

function isListed(item: NavItem, perms: ReadonlySet<string>, flags?: FeatureFlags): boolean {
  return isPermitted(item, perms) && (!flags || isFeatureListed(item, flags));
}

// Pure: permission + feature + hub + terminology filtering, then drops empty groups.
export function filterNavGroups(
  groups: NavGroup[],
  perms: ReadonlySet<string>,
  t: Terminology,
  flags?: FeatureFlags,
): NavGroup[] {
  return groups
    .map((group) => ({
      ...group,
      items: group.items
        .filter((item) => isListed(item, perms, flags) && !(item.coveredBy && isListed(item.coveredBy(), perms, flags)))
        .filter((item) => !item.hub || filterNavGroups(item.hub(), perms, t, flags).length > 0)
        .map((item) =>
          BATCH_LABEL_HREFS.has(item.href) ? { ...item, label: applyTerminology(item.label, t) } : item,
        ),
    }))
    .filter((group) => group.items.length > 0);
}

// Platform groups (owner: all, staff: non-owner-only) sit on a separate axis
// from org RBAC, so they are appended after filtering. Used by the sidebar,
// mobile nav and tests.
export function withPlatformGroups(
  groups: NavGroup[],
  user: { platform_role?: string | null } | null | undefined,
): NavGroup[] {
  return isPlatformStaff(user) && user ? [...groups, ...platformGroupsFor(user)] : groups;
}

export function useVisibleNavGroups(groups: NavGroup[] = MAIN_NAV_GROUPS): NavGroup[] {
  return filterNavGroups(groups, usePermissions(), useTerminology(), useFeatureFlags());
}

// Every nav destination the user can reach (sidebar + both hubs), first label
// per href wins. Used for breadcrumbs and page search so hub-only pages
// (Revision, Journal, Question Bank, ...) resolve like sidebar ones.
const ALL_GROUPS = () => [MAIN_NAV_GROUPS, LEARN_HUB_GROUPS, TEACHING_HUB_GROUPS].flat();

export function useAllVisibleNavItems(): NavItem[] {
  const visible = useVisibleNavGroups(ALL_GROUPS());
  const seen = new Set<string>();
  return visible.flatMap((g) => g.items).filter((i) => !seen.has(i.href) && seen.add(i.href));
}

// ─────────────────────────────────────────────
// LEARN HUB — every content-type destination (courses, assessments, practice,
// wiki, ...) lives behind one sidebar
// entry (ALL_NAV_ITEMS.learn_hub → /learn) instead of each having its own
// permanent slot. Rendered as cards on that page via useVisibleNavGroups
// (frontend/app/(app)/learn/page.tsx), so it's gated exactly like the sidebar.
// ─────────────────────────────────────────────

export const LEARN_HUB_GROUPS: NavGroup[] = [
  {
    label: "Learning",
    items: [
      ALL_NAV_ITEMS.courses,
      ALL_NAV_ITEMS.interview_prep,
      ALL_NAV_ITEMS.labs,
      ALL_NAV_ITEMS.assessments,
    ],
  },
  {
    label: "Library",
    items: [
      ALL_NAV_ITEMS.review,
      ALL_NAV_ITEMS.weekly_recap,
      ALL_NAV_ITEMS.learning,
      ALL_NAV_ITEMS.knowledge,
      ALL_NAV_ITEMS.notebook,
      ALL_NAV_ITEMS.highlights,
      ALL_NAV_ITEMS.paths,
      ALL_NAV_ITEMS.diary,
      ALL_NAV_ITEMS.captures,
      ALL_NAV_ITEMS.wiki,
      ALL_NAV_ITEMS.interview_exp,
      ALL_NAV_ITEMS.algo_visualizer,
      ALL_NAV_ITEMS.workspaces,
    ],
  },
  // "Tools" group (System Design, Interview Board, Load Test) removed: those
  // routes have no page.tsx yet, so the cards 404'd. Re-add once each ships.
];

// ─────────────────────────────────────────────
// TEACH HUB — course/lab/assessment authoring, question bank, mentoring and
// delivery for the /teach page, reached via the "Instructor" sidebar entry
// (ALL_NAV_ITEMS.teach_hub). Groups is also a direct sidebar
// link — a roster tool used constantly. Rendered as cards on /teach via
// useVisibleNavGroups (frontend/app/(app)/teach/page.tsx).
// ─────────────────────────────────────────────

export const TEACHING_HUB_GROUPS: NavGroup[] = [
  {
    label: "Courses",
    items: [
      ALL_NAV_ITEMS.manage_courses,
      ALL_NAV_ITEMS.course_analytics,
      ALL_NAV_ITEMS.lab_builder,
      ALL_NAV_ITEMS.library,
    ],
  },
  {
    label: "Assessments",
    items: [
      ALL_NAV_ITEMS.instructor_assessments,
      ALL_NAV_ITEMS.question_bank,
    ],
  },
  {
    label: "Groups",
    items: [
      ALL_NAV_ITEMS.groups,
    ],
  },
];

export const MAIN_NAV_GROUPS: NavGroup[] = [
  {
    items: [
      ALL_NAV_ITEMS.dashboard,
      ALL_NAV_ITEMS.calendar,
      ALL_NAV_ITEMS.tickets,
    ],
  },
  {
    label: "Learn",
    items: [
      ALL_NAV_ITEMS.learn_hub,
      ALL_NAV_ITEMS.paths,
      ALL_NAV_ITEMS.mentors,
    ],
  },
  {
    label: "Teach",
    items: [
      ALL_NAV_ITEMS.teach_hub,
      ALL_NAV_ITEMS.groups,
    ],
  },
  {
    label: "Administration",
    items: [
      ALL_NAV_ITEMS.admin_rbac,
      ALL_NAV_ITEMS.admin_users,
      ALL_NAV_ITEMS.admin_coupons,
      ALL_NAV_ITEMS.admin_content_reports,
      ALL_NAV_ITEMS.org_reports,
      ALL_NAV_ITEMS.org_assignments,
      ALL_NAV_ITEMS.org_settings,
    ],
  },
];
