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
  Trophy,
  ScanSearch,
  Globe,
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
  NotebookPen,
  Flame,
  Eye,
  type LucideIcon,
  Sparkles,
} from "lucide-react";
import ROUTES from "@/lib/routes";
import { FEATURES, type Feature } from "@/lib/features";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { usePermissions } from "@/lib/auth/permissions";
import { isPermitted } from "@/lib/auth/permission-filter";
import { platformGroupsFor } from "@/lib/platform-nav";
import { visibleOrgSettingsNav } from "@/lib/org-settings-nav";
import { isPlatformStaff } from "@/lib/platform";
import { useIsTutorOrg, useTerminology } from "@/lib/terminology-context";
import { useFeatureFlags } from "@/lib/feature-context";
import { resolveTerminology, type Terminology } from "@/lib/terminology";

interface NavItem {
  label:               string;
  description?:        string;
  href:                string;
  icon:                LucideIcon;
  feature?:            Feature;
  alsoRequires?:       Feature[];
  requiredPermission?: string | string[];
  hideForPermission?:  string | string[];
  hub?:                () => NavGroup[];
  coveredBy?:          () => NavItem;
  mode?:               "badge" | "hide";
  exact?:              boolean;
  hideFromBottomNav?:  boolean;
  publicReason?:       string;
}

export interface NavGroup {
  label?: string;
  items:  NavItem[];
}

export const SETTINGS_NAV: NavGroup[] = [
  {
    label: "Account",
    items: [
      { label: "Profile",      href: ROUTES.SETTINGS_PROFILE,      icon: User },
      { label: "Preferences",  href: ROUTES.SETTINGS_PREFERENCES,  icon: SlidersHorizontal, exact: true },
      { label: "Security",     href: ROUTES.SETTINGS_SECURITY,     icon: Shield, exact: true },
      { label: "Privacy",      href: ROUTES.SETTINGS_PRIVACY,      icon: Lock,   exact: true },
      { label: "Integrations", href: ROUTES.SETTINGS_INTEGRATIONS, icon: Bot,    exact: true },
    ],
  },
  {
    label: "Payments",
    items: [
      { label: "Billing",      href: ROUTES.BILLING,               icon: CreditCard, exact: true, publicReason: "every signed-in user sees their own plan, entitlements and usage" },
      { label: "Invoices",     href: ROUTES.INVOICES,              icon: FileText, publicReason: "every signed-in user sees only their own invoices, gifts and billing address" },
      { label: "Earnings",     href: ROUTES.EARNINGS,              icon: TicketPercent, exact: true, publicReason: "every signed-in user sees only their own referral and course earnings" },
    ],
  },
];

export const ALL_NAV_ITEMS: Record<string, NavItem> = {
  dashboard: {
    label: "Dashboard",
    href:  ROUTES.DASHBOARD,
    icon:  LayoutDashboard,
    exact: true,
    publicReason: "every signed-in user lands here; it only shows what they can access",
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
    feature:             FEATURES.INTERVIEW_PREP,
    alsoRequires:        [FEATURES.PRACTICE_AI],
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
  contests: {
    label:               "Contests",
    description:         "Timed, ranked coding contests",
    href:                ROUTES.CONTESTS,
    icon:                Trophy,
    requiredPermission:  [...ACCESS.CONTESTS],
  },
  assessments: {
    label:               "Assessments",
    description:         "Tests you can take, and your results",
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
    hideForPermission:  [
      PERMISSIONS.MENTORING.VIEW_TICKETS,
      PERMISSIONS.MENTORING.MANAGE_BATCHES,
      PERMISSIONS.ADMIN.MANAGE_ROLES,
    ],
  },
  support: {
    label:  "Help & support",
    href:   ROUTES.SUPPORT,
    icon:   LifeBuoy,
    hideFromBottomNav: true,
    exact: true,
    publicReason: "every signed-in user can raise a ticket",
  },
  learn_hub: {
    label: "Learn",
    href:  ROUTES.LEARN,
    icon:  BookOpen,
    hub:   () => LEARN_HUB_GROUPS,
  },
  teach_hub: {
    label:              "Teaching home",
    href:               ROUTES.TEACH,
    icon:               Presentation,
    requiredPermission: [...ACCESS.TEACH_HUB],
  },
  learner_labs: {
    label:              "Learner labs",
    description:        "Watch a learner's lab with their permission, and replay recordings",
    href:               ROUTES.MENTOR_LABS,
    icon:               Eye,
    requiredPermission: PERMISSIONS.LABS.ATTACH,
  },
  mentor_availability: {
    label:              "My availability",
    description:         "Hours learners can book with you",
    href:               ROUTES.SESSION_AVAILABILITY,
    icon:               Calendar,
    feature:            FEATURES.SESSION_BOOKING,
    requiredPermission: PERMISSIONS.MENTORING.VIEW_STUDENTS,
  },
  session_booking_settings: {
    label:              "Session booking",
    description:         "Booking policy, credit packs and grants",
    href:               ROUTES.SESSION_BOOKING_SETTINGS,
    icon:               Calendar,
    requiredPermission: PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING,
  },
  calendar: {
    label:              "Calendar",
    description:         "Sessions, deadlines and events",
    href:               ROUTES.CALENDAR,
    icon:               Calendar,
    requiredPermission: [...ACCESS.CALENDAR],
  },
  highlights: {
    label:              "Saved highlights",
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
    description:         "Your questions, mistakes, revision and notes",
    href:               ROUTES.LEARNING,
    icon:               Target,
    requiredPermission: [...ACCESS.PRACTICE],
  },
  notebook: {
    label:              "Notebook",
    description:         "One page per concept: notes, revision, mistakes and attempts",
    href:               ROUTES.LEARNING_SUBJECTS,
    icon:               NotebookPen,
    requiredPermission: [...ACCESS.PRACTICE],
    feature:            FEATURES.KNOWLEDGE_MEMORY,
  },
  habits: {
    label:              "Habits",
    description:         "Daily, weekly and monthly habit tracker",
    href:               ROUTES.HABITS,
    icon:               Flame,
    requiredPermission: [...ACCESS.PRACTICE],
  },
  leaderboard: {
    label:              "Leaderboard",
    description:         "How you rank against your peers",
    href:               ROUTES.LEADERBOARD,
    icon:               Trophy,
    requiredPermission: [...ACCESS.PRACTICE],
  },
  algo_visualizer: {
    label:              "Algorithm visualizer",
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
  journal: {
    label:               "Journal",
    description:         "Daily notes and learning journal",
    href:                ROUTES.JOURNAL,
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
    label:               "Interview experiences",
    description:         "Real interview stories from learners",
    href:                ROUTES.INTERVIEW_EXP,
    icon:                MessageSquare,
    feature:             FEATURES.INTERVIEW_EXP,
    requiredPermission:  PERMISSIONS.CONTENT.INTERVIEW_EXP,
    coveredBy:           () => ALL_NAV_ITEMS.interview_prep,
    mode:                "badge",
  },
  instructor_assessments: {
    label:               "Assessments",
    description:         "Author and grade assessments",
    href:                ROUTES.ASSESSMENTS,
    icon:                ClipboardCheck,
    feature:             FEATURES.ASSESSMENTS,
    requiredPermission:  PERMISSIONS.ASSESSMENTS.CREATE,
    mode:                "badge",
  },
  code_similarity: {
    label:               "Code similarity",
    description:         "Review answers that closely match another learner's",
    href:                ROUTES.CODE_SIMILARITY,
    icon:                ScanSearch,
    requiredPermission:  PERMISSIONS.INTEGRITY.REVIEW,
  },
  question_bank: {
    label:               "Question bank",
    description:         "Reusable questions for tests",
    href:                ROUTES.QUESTION_BANK,
    icon:                FileQuestion,
    feature:             FEATURES.ASSESSMENTS,
    requiredPermission:  PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS,
    mode:                "badge",
  },
  groups: {
    label:               "Groups",
    description:         "Rosters, courses and projects",
    href:                ROUTES.GROUPS,
    icon:                FolderTree,
    requiredPermission:  [PERMISSIONS.GROUPS.MANAGE, PERMISSIONS.MENTORING.MANAGE_BATCHES],
  },
  workspaces: {
    label:              "Workspaces",
    description:         "Team projects: briefs, boards and deadlines",
    href:               ROUTES.WORKSPACES,
    icon:               Briefcase,
    requiredPermission: PERMISSIONS.PROJECTS.VIEW,
  },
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
    label:               "Roles & permissions",
    description:         "Who can do what",
    href:                ROUTES.ADMIN_RBAC_ROLES,
    icon:                Shield,
    requiredPermission:  PERMISSIONS.ADMIN.MANAGE_ROLES,
  },
  admin_users: {
    label:               "Users",
    description:         "People in your organization",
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
  admin_regional_pricing: {
    label:               "Regional pricing",
    description:         "Prices by country",
    href:                ROUTES.ADMIN_REGIONAL_PRICING,
    icon:                Globe,
    requiredPermission:  PERMISSIONS.PAYMENTS.MANAGE_REGIONAL_PRICING,
  },
  admin_content_reports: {
    label:               "Content reports",
    description:         "Review reported content",
    href:                ROUTES.ADMIN_CONTENT_REPORTS,
    icon:                Flag,
    requiredPermission:  PERMISSIONS.MODERATION.MANAGE,
  },
  org_reports: {
    label:               "Learner reports",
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
    label:               "Organization settings",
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
    label:               "Course analytics",
    description:         "Progress and engagement per course",
    href:                ROUTES.TEACH_ANALYTICS,
    icon:                BarChart3,
    feature:             FEATURES.COURSES,
    requiredPermission:  PERMISSIONS.COURSES.VIEW_ANALYTICS,
    mode:                "badge",
  },

  ai_drafts: {
    label:               "AI drafts",
    description:         "First versions of questions, outlines and labs to review",
    href:                ROUTES.AI_DRAFTS,
    icon:                Sparkles,
    requiredPermission:  [...ACCESS.AI_DRAFTS],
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

const BATCH_LABEL_HREFS = new Set<string>([ROUTES.GROUPS]);

function applyTerminology(label: string, t: Terminology): string {
  return label.replace(/\bGroups\b/g, t.classPlural).replace(/\bGroup\b/g, t.class_);
}

type FeatureFlags = ReturnType<typeof useFeatureFlags>;

function isFeatureListed({ feature, alsoRequires = [], mode }: NavItem, flags: FeatureFlags): boolean {
  if (!alsoRequires.every((f) => flags.orgFeatures.has(f) && flags.entitlements.has(f))) return false;
  if (!feature) return true;
  if (!flags.orgFeatures.has(feature)) return false;
  return flags.entitlements.has(feature) || (mode !== "hide" && Boolean(flags.lockedInfo[feature]));
}

function isListed(item: NavItem, perms: ReadonlySet<string>, flags?: FeatureFlags): boolean {
  return isPermitted(item, perms) && (!flags || isFeatureListed(item, flags));
}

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

export function drawerGroups(main: NavGroup[], learn: NavGroup[]): NavGroup[] {
  const seen = new Set<string>(learn.length > 0 ? [ROUTES.LEARN] : []);
  return [...main.slice(0, 1), ...learn, ...main.slice(1)]
    .map((g) => ({ ...g, items: g.items.filter((i) => !seen.has(i.href) && seen.add(i.href)) }))
    .filter((g) => g.items.length > 0);
}

export function withPlatformGroups(
  groups: NavGroup[],
  user: { platform_role?: string | null } | null | undefined,
): NavGroup[] {
  return isPlatformStaff(user) && user ? [...groups, ...platformGroupsFor(user)] : groups;
}

export function useVisibleNavGroups(groups: NavGroup[] = MAIN_NAV_GROUPS): NavGroup[] {
  const shown = useIsTutorOrg() ? (groups === MAIN_NAV_GROUPS ? TUTOR_NAV_GROUPS : []) : groups;
  return filterNavGroups(shown, usePermissions(), useTerminology(), useFeatureFlags());
}

const ALL_GROUPS = () => [MAIN_NAV_GROUPS, LEARN_HUB_GROUPS, TEACHING_HUB_GROUPS].flat();

export function useAllVisibleNavItems(): NavItem[] {
  const visible = useVisibleNavGroups(useIsTutorOrg() ? MAIN_NAV_GROUPS : ALL_GROUPS());
  const seen = new Set<string>();
  return visible.flatMap((g) => g.items).filter((i) => !seen.has(i.href) && seen.add(i.href));
}

type PageUser = { platform_role?: string | null } | null | undefined;

export function searchablePages(visible: NavItem[], perms: ReadonlySet<string>, user: PageUser): NavItem[] {
  const tagged = (description: string) => (i: NavItem): NavItem => ({ ...i, description: i.description ?? description });
  const pages = [
    ...visible,
    ...(isPermitted(ALL_NAV_ITEMS.support, perms) ? [ALL_NAV_ITEMS.support] : []),
    ...filterNavGroups(SETTINGS_NAV, perms, resolveTerminology(null)).flatMap((g) => g.items.map(tagged("Your account settings"))),
    ...visibleOrgSettingsNav(perms).map(tagged("Organization settings")),
    ...(isPlatformStaff(user) && user ? platformGroupsFor(user).flatMap((g) => g.items.map(tagged(`Platform · ${g.label}`))) : []),
  ];
  return pages.filter((p, i) => pages.findIndex((o) => o.href === p.href) === i);
}

export function useSearchablePages(user: PageUser): NavItem[] {
  return searchablePages(useAllVisibleNavItems(), usePermissions(), user);
}

export const LEARN_HUB_GROUPS: NavGroup[] = [
  {
    label: "Learning",
    items: [
      ALL_NAV_ITEMS.courses,
      ALL_NAV_ITEMS.interview_prep,
      ALL_NAV_ITEMS.labs,
      ALL_NAV_ITEMS.contests,
      ALL_NAV_ITEMS.assessments,
    ],
  },
  {
    label: "Library",
    items: [
      ALL_NAV_ITEMS.learning,
      ALL_NAV_ITEMS.paths,
      ALL_NAV_ITEMS.captures,
      ALL_NAV_ITEMS.wiki,
      ALL_NAV_ITEMS.interview_exp,
      ALL_NAV_ITEMS.algo_visualizer,
      ALL_NAV_ITEMS.habits,
      ALL_NAV_ITEMS.leaderboard,
      ALL_NAV_ITEMS.workspaces,
    ],
  },
];

export const TEACHING_HUB_GROUPS: NavGroup[] = [
  {
    label: "Courses",
    items: [
      ALL_NAV_ITEMS.manage_courses,
      ALL_NAV_ITEMS.course_analytics,
      ALL_NAV_ITEMS.lab_builder,
      ALL_NAV_ITEMS.ai_drafts,
      ALL_NAV_ITEMS.library,
    ],
  },
  {
    label: "Assessments",
    items: [
      ALL_NAV_ITEMS.instructor_assessments,
      ALL_NAV_ITEMS.question_bank,
      ALL_NAV_ITEMS.code_similarity,
    ],
  },
  {
    label: "Groups",
    items: [
      ALL_NAV_ITEMS.groups,
    ],
  },
];

const TEACHES_PRIVATELY = PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING;

export const TUTOR_NAV_GROUPS: NavGroup[] = [
  {
    items: [
      { label: "My classes", description: "Book, move or cancel a class", href: ROUTES.MY_CLASSES, icon: CalendarRange, hideForPermission: TEACHES_PRIVATELY, publicReason: "every student of a private teacher sees only their own classes and payments" },
      { label: "Students", description: "Classes, homework and payments for each student", href: ROUTES.STUDENTS, icon: Users, requiredPermission: TEACHES_PRIVATELY },
      { label: "Homework", description: "Homework and shared links", href: ROUTES.HOMEWORK, icon: NotebookPen, publicReason: "a student sees only the homework given to them, the teacher sees all of it" },
      { label: "Classes", description: "Booked and past classes", href: ROUTES.CALENDAR_SESSIONS, icon: CalendarRange, requiredPermission: TEACHES_PRIVATELY },
    ],
  },
  {
    label: "Setup",
    items: [
      { ...ALL_NAV_ITEMS.mentor_availability, label: "My times", description: "Days and hours students can book" },
      { ...ALL_NAV_ITEMS.session_booking_settings, label: "Rates and booking", description: "Class rates, how to pay and booking rules" },
      ALL_NAV_ITEMS.org_settings,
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
    ],
  },
  {
    label: "Teach",
    items: [
      ALL_NAV_ITEMS.teach_hub,
      ALL_NAV_ITEMS.groups,
      ALL_NAV_ITEMS.learner_labs,
      ALL_NAV_ITEMS.mentor_availability,
      ALL_NAV_ITEMS.session_booking_settings,
    ],
  },
  {
    label: "Administration",
    items: [
      ALL_NAV_ITEMS.admin_rbac,
      ALL_NAV_ITEMS.admin_users,
      ALL_NAV_ITEMS.admin_coupons,
      ALL_NAV_ITEMS.admin_regional_pricing,
      ALL_NAV_ITEMS.admin_content_reports,
      ALL_NAV_ITEMS.org_reports,
      ALL_NAV_ITEMS.org_assignments,
      ALL_NAV_ITEMS.org_settings,
    ],
  },
];
