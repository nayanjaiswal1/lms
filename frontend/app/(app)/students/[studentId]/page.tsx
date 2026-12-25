import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { CalendarCheck, NotebookPen, UserX, Wallet } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { StatCard } from "@nayanjaiswal1/kit/ui/stat-card";
import { BookSessionDialog } from "@/components/sessions/book-session-dialog";
import { SessionStatusBadge } from "@/components/sessions/session-status-badge";
import { CreditHistory } from "@/components/tutor/credit-history";
import { PaymentDialog } from "@/components/tutor/payment-dialog";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { nullIfMissing } from "@/lib/server/api";
import { getCurrentUser, viewerTimeZone } from "@/lib/server/auth";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getBookingConfig, listPacks } from "@/lib/server/sessions";
import { formatDate, formatDateTime } from "@/lib/tickets/format";
import { getTutorClass, getTutorStudent, requireTutorOrg } from "@/lib/tutor/server";
import type { TutorStudentHomework } from "@/lib/tutor/types";

export const metadata: Metadata = { title: "Student" };

interface Props {
  params: Promise<{ studentId: string }>;
}

function homeworkStatus(h: TutorStudentHomework): string {
  if (h.score !== null) return `Score ${h.score} / ${h.max_points}`;
  if (h.submitted_at) return "To check";
  if (h.opened_at) return "Opened";
  return "Not opened";
}

export default async function StudentPage({ params }: Props) {
  await requireTutorOrg();
  await requireAnyPermission([PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING]);
  const { studentId } = await params;
  const [detail, { config }, packs, { teachers }, user, timeZone] = await Promise.all([
    getTutorStudent(studentId).catch(nullIfMissing),
    getBookingConfig(),
    listPacks(),
    getTutorClass(),
    getCurrentUser(),
    viewerTimeZone(),
  ]);
  if (!detail) notFound();
  const { student, classes, homework, ledger } = detail;
  const canHost = config.enabled && teachers.some((t) => t.id === user?.id);

  return (
    <div className="page-container space-y-8">
      <PageHeader description={`${student.email} · joined ${formatDate(student.joined_at, undefined, timeZone)}`} title={student.name}>
        <div className="flex flex-wrap gap-2">
          <PaymentDialog packs={packs} studentId={student.id} studentName={student.name} />
          {canHost && user && (
            <BookSessionDialog
              balance={student.credits}
              defaultDurationMinutes={config.default_duration_minutes}
              mentorId={user.id}
              mentorName={student.name}
              requireCredits={false}
              studentId={student.id}
              triggerLabel="Book a class"
            />
          )}
        </div>
      </PageHeader>

      <div className="grid-stats">
        <StatCard icon={CalendarCheck} label="Classes done" unit="all time" value={String(student.classes_done)} />
        <StatCard icon={UserX} label="Missed" unit="classes" value={String(student.classes_missed)} />
        <StatCard icon={Wallet} label="Paid classes left" unit="classes" value={String(student.credits)} />
        <StatCard icon={NotebookPen} label="Homework done" unit={`of ${student.homework_given}`} value={String(student.homework_done)} />
      </div>

      <section className="flex flex-col gap-3">
        <h2 className="section-title">Classes</h2>
        {classes.length === 0 ? (
          <p className="text-sm text-muted-foreground">No classes yet.</p>
        ) : (
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="whitespace-nowrap border-b border-border text-muted-foreground">
                  <th className="pb-2 pe-6 text-start font-medium">When</th>
                  <th className="pb-2 pe-6 text-start font-medium">Class</th>
                  <th className="pb-2 text-start font-medium">Status</th>
                </tr>
              </thead>
              <tbody>
                {classes.map((c) => (
                  <tr className="border-b border-border last:border-0" key={c.id}>
                    <td className="whitespace-nowrap py-3 pe-6">{formatDateTime(c.starts_at, undefined, timeZone)}</td>
                    <td className="py-3 pe-6"><Link className="font-medium hover:underline" href={ROUTES.session(c.id)}>{c.title}</Link></td>
                    <td className="py-3"><SessionStatusBadge status={c.status} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>

      <section className="flex flex-col gap-3">
        <h2 className="section-title">Homework</h2>
        {homework.length === 0 ? (
          <p className="text-sm text-muted-foreground">No homework yet. <Link className="text-primary underline underline-offset-4" href={ROUTES.HOMEWORK}>Give some</Link></p>
        ) : (
          <ul className="flex flex-col divide-y divide-border">
            {homework.map((h) => (
              <li className="flex flex-wrap items-center justify-between gap-3 py-3" key={h.id}>
                <div className="min-w-0">
                  <Link className="font-medium hover:underline" href={ROUTES.homework(h.id)}>{h.title}</Link>
                  <p className="text-sm text-muted-foreground">{h.kind === "material" ? "Read or watch by" : "Due"} {formatDate(h.due_at, undefined, timeZone)}</p>
                </div>
                <Badge variant={h.submitted_at || h.opened_at ? "secondary" : "outline"}>{homeworkStatus(h)}</Badge>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="flex flex-col gap-3">
        <h2 className="section-title">Payments and classes used</h2>
        <CreditHistory entries={ledger} timeZone={timeZone} undoFor={student.id} />
      </section>
    </div>
  );
}
