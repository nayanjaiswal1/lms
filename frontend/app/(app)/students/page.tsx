import type { Metadata } from "next";
import Link from "next/link";
import { Users } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { AddStudentDialog } from "@/components/tutor/add-student-dialog";
import { CopyLinkButton } from "@/components/tutor/copy-link-button";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { viewerTimeZone } from "@/lib/server/auth";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getBookingConfig, listPacks } from "@/lib/server/sessions";
import { formatDate, formatDateTime } from "@/lib/tickets/format";
import { getTutorClass, getTutorStudents, requireTutorOrg } from "@/lib/tutor/server";

export const metadata: Metadata = { title: "Students" };

interface Props {
  searchParams: Promise<{ q?: string; page?: string }>;
}

export default async function StudentsPage({ searchParams }: Props) {
  await requireTutorOrg();
  await requireAnyPermission([PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING]);
  const { q = "", page: rawPage } = await searchParams;
  const page = Math.max(1, Number.parseInt(rawPage ?? "1", 10) || 1);
  const [{ items, total, page_size }, { teachers }, { config }, packs, timeZone] = await Promise.all([
    getTutorStudents(q, page),
    getTutorClass(),
    getBookingConfig(),
    listPacks(),
    viewerTimeZone(),
  ]);
  const pages = Math.max(1, Math.ceil(total / page_size));
  const pageHref = (n: number) => `${ROUTES.STUDENTS}?${new URLSearchParams({ ...(q && { q }), page: String(n) })}`;
  const setup = [
    { done: teachers.length > 0, label: "Set the days and times students can book", href: ROUTES.SESSION_AVAILABILITY },
    { done: config.enabled && config.meeting_url !== "", label: "Turn on booking and add your meeting link", href: ROUTES.SESSION_BOOKING_SETTINGS },
    { done: packs.length > 0, label: "Add your class rates and how to pay you", href: ROUTES.SESSION_BOOKING_SETTINGS },
  ].filter((s) => !s.done);

  return (
    <div className="page-container space-y-6">
      <PageHeader description="Classes, homework and payments for each student." title="Students">
        <div className="flex flex-wrap gap-2">
          <CopyLinkButton label="Copy booking link" path={ROUTES.MY_CLASSES} />
          <AddStudentDialog />
        </div>
      </PageHeader>

      {setup.length > 0 && (
        <section className="card-base flex flex-col gap-2 p-5">
          <h2 className="subsection-title">Before students can book</h2>
          <ul className="flex flex-col gap-1">
            {setup.map((s) => (
              <li key={s.label}><Link className="touch-target inline-flex items-center text-primary underline underline-offset-4" href={s.href}>{s.label}</Link></li>
            ))}
          </ul>
        </section>
      )}

      <search><form className="flex max-w-md gap-2">
        <Input aria-label="Search students" defaultValue={q} name="q" placeholder="Name or email" type="search" />
        <Button type="submit" variant="outline">Search</Button>
      </form></search>

      {items.length === 0 ? (
        <EmptyState icon={<Users />} title={q ? "No student matches" : "No students yet"}>
          {q ? "Try another name or email." : "Add your first student. They show up here once they join."}
        </EmptyState>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap border-b border-border text-muted-foreground">
                {["Student", "Classes done", "Last class", "Next class", "Paid classes left", "Homework"].map((h) => (
                  <th className="pb-2 pe-6 text-start font-medium" key={h}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {items.map((s) => (
                <tr className="border-b border-border last:border-0" key={s.id}>
                  <td className="py-3 pe-6">
                    <Link className="font-medium hover:underline" href={ROUTES.student(s.id)}>{s.name}</Link>
                    <p className="text-xs text-muted-foreground">{s.email}</p>
                  </td>
                  <td className="py-3 pe-6 tabular-nums">{s.classes_done}</td>
                  <td className="whitespace-nowrap py-3 pe-6">{s.last_class_at ? formatDate(s.last_class_at, undefined, timeZone) : "—"}</td>
                  <td className="whitespace-nowrap py-3 pe-6">{s.next_class_at ? formatDateTime(s.next_class_at, undefined, timeZone) : "—"}</td>
                  <td className="py-3 pe-6 tabular-nums">{s.credits}</td>
                  <td className="py-3 pe-6">
                    <span className="flex flex-wrap items-center gap-2 whitespace-nowrap">
                      {s.homework_done} of {s.homework_given} done
                      {s.homework_to_check > 0 && <Badge>{s.homework_to_check} to check</Badge>}
                      {s.homework_late > 0 && <Badge variant="outline">{s.homework_late} late</Badge>}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}

      {pages > 1 && (
        <nav aria-label="Pages" className="flex items-center justify-between gap-3 text-sm">
          {page > 1 ? <Button asChild size="sm" variant="outline"><Link href={pageHref(page - 1)}>Previous</Link></Button> : <span />}
          <span className="text-muted-foreground">Page {page} of {pages}</span>
          {page < pages ? <Button asChild size="sm" variant="outline"><Link href={pageHref(page + 1)}>Next</Link></Button> : <span />}
        </nav>
      )}
    </div>
  );
}
