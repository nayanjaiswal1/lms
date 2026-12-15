import Link from "next/link";
import { Code2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getCurrentUser } from "@/lib/server/auth";
import { getPracticeAccount, getPracticeProblems, practiceLoadMessage } from "@/lib/server/coding-practice";
import { PracticeWorkspace } from "@/components/courses/practice-workspace";
import type { PracticeLessonLinks } from "@/components/courses/practice-nav-tools";
import ROUTES from "@/lib/routes";

interface ModuleCodingPracticeProps extends PracticeLessonLinks {
  account: React.ReactNode;
  menu: React.ReactNode;
}

export async function ModuleCodingPractice(props: ModuleCodingPracticeProps) {
  const [result, user, saved] = await Promise.all([
    getPracticeProblems(props.moduleId),
    getCurrentUser(),
    getPracticeAccount(),
  ]);
  const problems = result.ok ? (result.data ?? []) : null;
  if (!problems?.length || !user) {
    return (
      <div className="empty-state">
        <Code2 aria-hidden className="empty-state-icon" />
        <p className="text-sm">{!user ? "Sign in to practice these problems." : problems ? "No problems here yet." : practiceLoadMessage(result)}</p>
        <Button asChild size="sm" variant="outline">
          <Link href={ROUTES.course(props.courseSlug)}>Back to course</Link>
        </Button>
      </div>
    );
  }
  const { account, menu, ...lesson } = props;
  return (
    <PracticeWorkspace
      account={account}
      lesson={lesson}
      menu={menu}
      problems={problems}
      savedSettings={saved.settings}
      streak={saved.streak}
      userId={user.id}
    />
  );
}
