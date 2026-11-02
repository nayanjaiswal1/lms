import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { LifeBuoy, MessageCircleQuestion } from "lucide-react";

import { MentorTicketQueue } from "@/components/mentoring/mentor-ticket-queue";
import { SupportQueue } from "@/components/tickets/support-queue";
import { PageHeader } from "@/components/shared/page-header";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Tickets",
  description: "Mentorship questions and support tickets in one inbox.",
};

interface TicketsPageProps {
  searchParams: Promise<{ kind?: string; ticket?: string; status?: string; cursor?: string }>;
}

const KIND = { MENTORSHIP: "mentorship", SUPPORT: "support" } as const;

export default async function TicketsPage({ searchParams }: TicketsPageProps) {
  const [params, perms] = await Promise.all([searchParams, getMyPermissions()]);
  const has = (code: string) => perms.includes(code);

  const kinds = [
    has(PERMISSIONS.MENTORING.VIEW_TICKETS)
      ? { key: KIND.MENTORSHIP, label: "Mentor questions", Icon: MessageCircleQuestion, href: ROUTES.MENTORING_TICKETS }
      : null,
    has(PERMISSIONS.SUPPORT.MANAGE)
      ? { key: KIND.SUPPORT, label: "Support", Icon: LifeBuoy, href: ROUTES.SUPPORT_QUEUE }
      : null,
  ].filter((k) => k !== null);
  if (kinds.length === 0) notFound();

  const active = kinds.find((k) => k.key === params.kind) ?? kinds[0];

  return (
    <main className="page-container">
      <PageHeader
        description={active.key === KIND.SUPPORT ? "Every support ticket raised across the org." : "Claim open tickets or manage the ones assigned to you."}
        title="Tickets"
      >
        {kinds.length > 1 && (
          <nav aria-label="Ticket type" className="flex w-full rounded-lg bg-muted p-1 sm:w-auto">
            {kinds.map((k) => (
              <Link
                aria-current={k.key === active.key ? "page" : undefined}
                className={cn(
                  "touch-target-dense flex flex-1 items-center justify-center gap-1.5 whitespace-nowrap rounded-md px-4 text-sm font-medium transition-colors duration-fast ease-smooth lg:h-8",
                  k.key === active.key ? "bg-background text-foreground shadow-raised" : "text-muted-foreground hover:text-foreground",
                )}
                href={k.href}
                key={k.key}
              >
                <k.Icon aria-hidden className="h-4 w-4" />
                {k.label}
              </Link>
            ))}
          </nav>
        )}
      </PageHeader>

      {active.key === KIND.SUPPORT ? (
        <SupportQueue cursor={params.cursor} searchParams={params} status={params.status} ticketId={params.ticket} />
      ) : (
        <MentorTicketQueue />
      )}
    </main>
  );
}
