import Link from "next/link";
import { ArrowRight, Flame, Settings } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PracticeLayoutMenu, type PracticeLayoutMenuProps } from "@/components/courses/practice-layout-menu";
import { NotificationBell } from "@/components/shared/notification-bell";
import { LessonMoreMenu } from "@/components/courses/lesson-more-menu";
import ROUTES from "@/lib/routes";

export interface PracticeLessonLinks {
  moduleId: string;
  courseSlug: string;
  nextModuleId: string | null;
}

interface PracticeNavToolsProps extends PracticeLessonLinks {
  /** null when the streak could not be loaded. */
  streak: number | null;
  /** The account menu, supplied by the page. */
  account: React.ReactNode;
  timer: React.ReactNode;
  layoutMenu: PracticeLayoutMenuProps;
  onOpenSettings: () => void;
}

export function PracticeNavTools(props: PracticeNavToolsProps) {
  const { streak, account, timer, layoutMenu, onOpenSettings, moduleId, courseSlug, nextModuleId } = props;
  return (
    <>
      {nextModuleId && (
        <Button asChild className="hidden gap-1.5 xl:inline-flex" size="sm" variant="ghost">
          <Link href={ROUTES.courseLearnModule(courseSlug, nextModuleId)}>
            Next lesson<ArrowRight aria-hidden className="h-4 w-4" />
          </Link>
        </Button>
      )}
      <PracticeLayoutMenu {...layoutMenu} />
      <Button aria-label="Settings" size="sm" title="Settings" type="button" variant="ghost" onClick={onOpenSettings}>
        <Settings aria-hidden className="h-4 w-4" />
      </Button>
      <div className="hidden md:block"><NotificationBell /></div>
      {streak !== null && (
        <span className="hidden items-center gap-1 px-1.5 text-sm tabular-nums text-muted-foreground md:flex" title="Daily streak">
          <Flame aria-hidden className={streak > 0 ? "h-4 w-4 text-warning" : "h-4 w-4"} />
          <span className="sr-only">Daily streak: </span>{streak}
        </span>
      )}
      {timer}
      <LessonMoreMenu hasKnowledgeChecks={false} moduleId={moduleId} />
      <div className="hidden md:block">{account}</div>
    </>
  );
}
