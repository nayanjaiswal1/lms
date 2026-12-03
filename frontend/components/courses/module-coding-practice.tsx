import Link from "next/link";
import { Code2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getCurrentUser } from "@/lib/server/auth";
import { getPracticeAccount, getPracticeProblems } from "@/lib/server/coding-practice";
import { PracticeWorkspace } from "@/components/courses/practice-workspace";
import type { PracticeLessonLinks } from "@/components/courses/practice-nav-tools";
import ROUTES from "@/lib/routes";

interface ModuleCodingPracticeProps extends PracticeLessonLinks {
  /** The account menu: it belongs to the app layout, so the page passes it in. */
  account: React.ReactNode;
  /** The course outline button: the page holds the course tree. */
  menu: React.ReactNode;
}

export async function ModuleCodingPractice(props: ModuleCodingPracticeProps) {
  const [problems, user, saved] = await Promise.all([
    getPracticeProblems(props.moduleId).catch(() => null),
    getCurrentUser(),
    getPracticeAccount(),
  ]);
  if (!problems?.length || !user) {
    return (
      <div className="empty-state">
        <Code2 aria-hidden className="empty-state-icon" />
        <p className="text-sm">{problems && user ? "No problems here yet." : "Couldn't load the problems. Reload the page to try again."}</p>
        <Button asChild size="sm" variant="outline">
          <Link href={ROUTES.course(props.courseSlug)}>Back to course</Link>
        </Button>
      </div>
    );
  }
  return <PracticeWorkspace {...props} problems={problems} savedSettings={saved.settings} streak={saved.streak} userId={user.id} />;
}
