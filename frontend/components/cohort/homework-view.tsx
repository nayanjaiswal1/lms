import { notFound } from "next/navigation";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { HomeworkForm } from "@/components/cohort/homework-form";
import { HomeworkStaffActions } from "@/components/cohort/homework-staff-actions";
import { PeerReviewForm } from "@/components/cohort/peer-review-form";
import { ReceivedReviews } from "@/components/cohort/received-reviews";
import { SubmissionGrader } from "@/components/cohort/submission-grader";
import { SubmissionPanel } from "@/components/cohort/submission-panel";
import { LinkedText } from "@/components/shared/linked-text";
import { getHomeworkDetail, getRecipients, getSubmissions } from "@/lib/cohort/server";
import { HOMEWORK_KIND_LABEL, type Recipient } from "@/lib/cohort/types";
import { nullIfMissing } from "@/lib/server/api";
import { viewerTimeZone } from "@/lib/server/auth";
import { formatDate } from "@/lib/tickets/format";

interface HomeworkViewProps {
  groupId: string;
  homeworkId: string;
  staff: boolean;
  students?: { id: string; name: string }[];
}

function recipientStatus(r: Recipient): string {
  if (r.graded_at) return "Checked";
  if (r.submitted_at) return "Handed in";
  return r.opened_at ? "Opened" : "Not opened";
}

export async function HomeworkView({ groupId, homeworkId, staff, students }: HomeworkViewProps) {
  const [detail, timeZone] = await Promise.all([getHomeworkDetail(groupId, homeworkId).catch(nullIfMissing), viewerTimeZone()]);
  if (!detail) notFound();
  const { homework, submission, to_review, received } = detail;
  const material = homework.kind === "material";
  const [submissions, recipients] = staff
    ? await Promise.all([material ? [] : getSubmissions(groupId, homeworkId), getRecipients(groupId, homeworkId)])
    : [[], []];

  return (
    <article className="flex flex-col gap-6">
      <header className="flex flex-col gap-2">
        <h2 className="section-title">{homework.title}</h2>
        <div className="flex flex-wrap gap-2">
          <Badge variant="secondary">{HOMEWORK_KIND_LABEL[homework.kind]}</Badge>
          <Badge variant="outline">{material ? "Read or watch by" : "Due"} {formatDate(homework.due_at, undefined, timeZone)}</Badge>
          {!material && <Badge variant="outline">{homework.max_points} points</Badge>}
          {!material && homework.allow_late && <Badge variant="outline">Late work loses {homework.late_penalty_percent}%</Badge>}
        </div>
        {homework.instructions && <p className="whitespace-pre-wrap break-words"><LinkedText text={homework.instructions} /></p>}
      </header>

      {staff && (
        <>
          <div className="flex flex-wrap items-start gap-2">
            <HomeworkForm groupId={groupId} homework={homework} key={homework.title + homework.due_at} students={students} />
            <HomeworkStaffActions groupId={groupId} homework={homework} />
          </div>
          <section className="flex flex-col gap-3">
            <h3 className="subsection-title">Students ({recipients.length})</h3>
            {recipients.length === 0 && <p className="text-sm text-muted-foreground">There are no students yet.</p>}
            <ul className="flex flex-col divide-y divide-border">
              {recipients.map((r) => (
                <li className="flex items-center justify-between gap-3 py-2 text-sm" key={r.user_id}>
                  <span className="min-w-0 truncate">{r.name}</span>
                  <Badge variant={r.submitted_at || r.opened_at ? "secondary" : "outline"}>{recipientStatus(r)}</Badge>
                </li>
              ))}
            </ul>
          </section>
          {!material && (
            <section className="flex flex-col gap-3">
              <h3 className="subsection-title">Handed in ({submissions.length})</h3>
              {submissions.length === 0 && <p className="text-sm text-muted-foreground">Nobody handed in work yet.</p>}
              {submissions.map((s) => <SubmissionGrader groupId={groupId} homework={homework} key={s.id} submission={s} />)}
            </section>
          )}
        </>
      )}
      {!staff && !material && <SubmissionPanel groupId={groupId} homework={homework} submission={submission} />}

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
