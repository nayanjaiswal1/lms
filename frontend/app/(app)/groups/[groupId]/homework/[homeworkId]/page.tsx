import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { HomeworkForm } from "@/components/cohort/homework-form";
import { HomeworkStaffActions } from "@/components/cohort/homework-staff-actions";
import { PeerReviewForm } from "@/components/cohort/peer-review-form";
import { ReceivedReviews } from "@/components/cohort/received-reviews";
import { SubmissionGrader } from "@/components/cohort/submission-grader";
import { SubmissionPanel } from "@/components/cohort/submission-panel";
import { getHomeworkDetail, getSubmissions } from "@/lib/cohort/server";
import { nullIfMissing } from "@/lib/server/api";
import { getGroup, isGroupStaff } from "@/lib/server/groups";
import { formatDate } from "@/lib/tickets/format";

export const metadata: Metadata = { title: "Homework" };

interface Props {
  params: Promise<{ groupId: string; homeworkId: string }>;
}

export default async function HomeworkPage({ params }: Props) {
  const { groupId, homeworkId } = await params;
  const [group, detail] = await Promise.all([getGroup(groupId), getHomeworkDetail(groupId, homeworkId).catch(nullIfMissing)]);
  if (!detail) notFound();
  const { homework, submission, to_review, received } = detail;
  const staff = isGroupStaff(group.access);
  const submissions = staff ? await getSubmissions(groupId, homeworkId) : [];

  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <h2 className="section-title">{homework.title}</h2>
        <div className="flex flex-wrap gap-2">
          <Badge variant="secondary">{homework.kind === "project" ? "Project" : "Assignment"}</Badge>
          <Badge variant="outline">Due {formatDate(homework.due_at)}</Badge>
          <Badge variant="outline">{homework.max_points} points</Badge>
          {homework.allow_late && <Badge variant="outline">Late work loses {homework.late_penalty_percent}%</Badge>}
        </div>
        {homework.instructions && <p className="whitespace-pre-wrap break-words">{homework.instructions}</p>}
      </header>

      {staff ? (
        <>
          <div className="flex flex-wrap items-start gap-2">
            <HomeworkForm groupId={groupId} homework={homework} key={homework.title + homework.due_at} />
            <HomeworkStaffActions groupId={groupId} homework={homework} />
          </div>
          <section className="flex flex-col gap-3">
            <h3 className="subsection-title">Handed in ({submissions.length})</h3>
            {submissions.length === 0 && <p className="text-sm text-muted-foreground">Nobody handed in work yet.</p>}
            {submissions.map((s) => <SubmissionGrader groupId={groupId} homework={homework} key={s.id} submission={s} />)}
          </section>
        </>
      ) : (
        <SubmissionPanel groupId={groupId} homework={homework} submission={submission} />
      )}

      {to_review.length > 0 && (
        <section className="flex flex-col gap-3">
          <h3 className="subsection-title">Review your classmates&apos; work</h3>
          {to_review.map((task, i) => <PeerReviewForm groupId={groupId} homeworkId={homework.id} index={i + 1} key={task.id} task={task} />)}
        </section>
      )}
      {received.length > 0 && <ReceivedReviews groupId={groupId} homeworkId={homework.id} reviews={received} />}
    </article>
  );
}
