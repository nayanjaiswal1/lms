import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { CalendarClock } from "lucide-react";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { BookSessionDialog } from "@/components/sessions/book-session-dialog";
import { SessionCard } from "@/components/sessions/session-card";
import { LinkedText } from "@/components/shared/linked-text";
import { CreditHistory } from "@/components/tutor/credit-history";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { viewerTimeZone } from "@/lib/server/auth";
import { getMyPermissions } from "@/lib/server/permissions";
import { getBookingConfig, getCredits, listPacks, listSessions } from "@/lib/server/sessions";
import { getTutorClass, requireTutorOrg } from "@/lib/tutor/server";

export const metadata: Metadata = { title: "My classes" };

const plural = (n: number) => `${n} ${n === 1 ? "class" : "classes"}`;

export default async function MyClassesPage() {
  await requireTutorOrg();
  if ((await getMyPermissions()).includes(PERMISSIONS.MENTORING.MANAGE_SESSION_BOOKING)) redirect(ROUTES.STUDENTS);
  const [{ config }, { teachers }, upcoming, past, credits, packs, timeZone] = await Promise.all([
    getBookingConfig(),
    getTutorClass(),
    listSessions("upcoming"),
    listSessions("past"),
    getCredits(),
    listPacks(),
    viewerTimeZone(),
  ]);
  const open = config.enabled && teachers.length > 0;
  const mustPay = config.require_credits && credits.balance < 1;

  return (
    <div className="page-container space-y-8">
      <PageHeader description={`${plural(credits.balance)} paid and not used yet.`} title="My classes">
        {open && !mustPay && (
          <BookSessionDialog
            balance={credits.balance}
            defaultDurationMinutes={config.default_duration_minutes}
            mentorId={teachers.length === 1 ? teachers[0].id : undefined}
            mentorName={teachers[0].name}
            mentors={teachers.length > 1 ? teachers.map((t) => ({ value: t.id, label: t.name })) : undefined}
            requireCredits={config.require_credits}
            triggerLabel="Book a class"
          />
        )}
      </PageHeader>
      {!open && <p className="card-base p-4 text-sm text-muted-foreground">Booking is not open yet. Please ask your teacher.</p>}
      {open && mustPay && <p className="card-base p-4 text-sm">You have no paid classes left. Pay your teacher first; once they record it, you can book.</p>}

      <section className="flex flex-col gap-3">
        <h2 className="section-title">Coming up</h2>
        {upcoming.length === 0 ? (
          <EmptyState icon={<CalendarClock />} title="No class booked" />
        ) : (
          upcoming.map((s) => <SessionCard key={s.id} session={s} viewerIsMentor={false} />)
        )}
      </section>

      {(packs.length > 0 || config.payment_note) && (
        <section className="flex flex-col gap-3">
          <h2 className="section-title">Rates</h2>
          {packs.length > 0 && (
            <ul className="card-base divide-y divide-border">
              {packs.map((p) => (
                <li className="flex items-center justify-between gap-3 p-4" key={p.id}>
                  <div className="min-w-0">
                    <p className="font-medium">{p.name}</p>
                    <p className="text-sm text-muted-foreground">{plural(p.sessions)}{p.description ? ` · ${p.description}` : ""}</p>
                  </div>
                  <p className="shrink-0 font-medium tabular-nums">{formatMoney(p.price_cents, p.currency)}</p>
                </li>
              ))}
            </ul>
          )}
          {config.payment_note && (
            <div className="card-base p-4">
              <h3 className="subsection-title">How to pay</h3>
              <p className="mt-1 whitespace-pre-wrap break-words text-sm"><LinkedText text={config.payment_note} /></p>
            </div>
          )}
        </section>
      )}

      <section className="flex flex-col gap-3">
        <h2 className="section-title">Past classes</h2>
        {past.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nothing here yet.</p>
        ) : (
          past.map((s) => <SessionCard key={s.id} session={s} viewerIsMentor={false} />)
        )}
      </section>

      <section className="flex flex-col gap-3">
        <h2 className="section-title">Payments and classes used</h2>
        <CreditHistory entries={credits.entries} timeZone={timeZone} />
      </section>
    </div>
  );
}
