import Link from "next/link";
import type { LucideIcon } from "lucide-react";
import { BookOpen, ClipboardList, FlaskConical, HelpCircle, Library, Users } from "lucide-react";
import { Suspense } from "react";

import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { getOrgAnalytics } from "@/lib/assessments/server";
import ROUTES from "@/lib/routes";
import { getOrgCourseSummaries } from "@/lib/server/course-analytics";

interface CardAction {
  label: string;
  href: string;
  /** Hidden unless the viewer holds this permission. */
  permission?: string;
}

interface BuildCardData {
  label: string;
  /** What you create here, shown under the label. */
  blurb: string;
  icon: LucideIcon;
  /** First action is the primary button; the rest are outlined. */
  actions: CardAction[];
  /** Count of what you already own; omitted when the API has none. */
  count?: number;
  allowed: boolean;
}

function BuildCard({ label, blurb, icon: Icon, actions, count }: Omit<BuildCardData, "allowed">) {
  return (
    <div className="card-base flex min-w-0 flex-col overflow-hidden">
      {/* Illustration: a large icon over soft rings, tinted by the primary token. */}
      <div aria-hidden className="relative flex h-28 items-center justify-center bg-primary/5">
        <span className="absolute h-24 w-24 rounded-full border border-primary/10" />
        <span className="absolute h-16 w-16 rounded-full border border-primary/20" />
        <span className="relative flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <Icon className="h-6 w-6" />
        </span>
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-3 p-4 sm:p-5">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex items-baseline justify-between gap-3">
            <span className="truncate font-medium">{label}</span>
            {count !== undefined && <span className="text-2xl font-bold tabular-nums tracking-tight">{count}</span>}
          </div>
          <span className="truncate text-xs text-muted-foreground">{blurb}</span>
        </div>
        <div className="mt-auto flex flex-wrap gap-2">
          {actions.map((a, i) => (
            <Button asChild key={a.label} size="sm" variant={i === 0 ? "default" : "outline"}>
              <Link href={a.href}>{a.label}</Link>
            </Button>
          ))}
        </div>
      </div>
    </div>
  );
}

async function BuildCards({ perms }: { perms: readonly string[] }) {
  const can = (code: string) => perms.includes(code);
  const [courses, stats] = await Promise.all([
    getOrgCourseSummaries(1, true).catch(() => null),
    can(PERMISSIONS.ASSESSMENTS.VIEW_RESULTS) ? getOrgAnalytics().catch(() => null) : null,
  ]);
  const cards: BuildCardData[] = [
    {
      label: "Courses", blurb: "Create a course", icon: BookOpen, count: courses?.total ?? 0, allowed: can(PERMISSIONS.COURSES.CREATE),
      actions: [
        { label: "Create", href: ROUTES.COURSE_NEW },
        { label: "View", href: ROUTES.COURSES },
        { label: "Analyse", href: ROUTES.TEACH_ANALYTICS, permission: PERMISSIONS.COURSES.VIEW_ANALYTICS },
      ],
    },
    {
      label: "Assessments", blurb: "Create a quiz or test", icon: ClipboardList, count: stats?.total_assessments, allowed: can(PERMISSIONS.ASSESSMENTS.CREATE),
      actions: [{ label: "Create", href: ROUTES.ASSESSMENT_NEW }, { label: "View", href: ROUTES.ASSESSMENTS }],
    },
    {
      label: "Question bank", blurb: "Add reusable questions", icon: HelpCircle, count: stats?.total_questions, allowed: can(PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS),
      actions: [{ label: "Create", href: ROUTES.QUESTION_BANK }],
    },
    {
      label: "Labs", blurb: "Build a hands-on lab", icon: FlaskConical, allowed: ACCESS.LABS.some(can),
      actions: [{ label: "Create", href: ROUTES.LAB_BUILDER_NEW }, { label: "View", href: ROUTES.LAB_BUILDER }],
    },
    {
      label: "Library", blurb: "Labs, quizzes and notes", icon: Library, allowed: can(PERMISSIONS.COURSES.EDIT),
      actions: [{ label: "View", href: ROUTES.LIBRARY }],
    },
    {
      label: "Groups", blurb: "Set up a group of learners", icon: Users, allowed: can(PERMISSIONS.GROUPS.MANAGE),
      actions: [{ label: "View", href: ROUTES.GROUPS }],
    },
  ];
  return (
    <div className="grid-responsive">
      {cards.filter((c) => c.allowed).map(({ allowed: _allowed, actions, ...card }) => (
        <BuildCard actions={actions.filter((a) => !a.permission || can(a.permission))} key={card.label} {...card} />
      ))}
    </div>
  );
}

/** Build mode body: one illustrated card per thing you can author, each opening the page where you create it. */
export function BuildSections({ perms }: { perms: readonly string[] }) {
  return (
    <Suspense fallback={<div className="grid-responsive">{[0, 1, 2].map((i) => <Skeleton className="h-52" key={i} />)}</div>}>
      <BuildCards perms={perms} />
    </Suspense>
  );
}
