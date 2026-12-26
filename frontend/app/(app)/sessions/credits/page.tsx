import type { Metadata } from "next";
import { Coins } from "lucide-react";
import { requireAccess } from "@/lib/server/features";
import { FEATURES } from "@/lib/features";
import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";
import { LEDGER_REASON_LABEL } from "@/lib/sessions/ledger";
import { isTutorOrg } from "@/lib/tutor/server";
import { getBookingConfig, getCredits, listPacks } from "@/lib/server/sessions";
import { CreditPackCard } from "@/components/sessions/credit-pack-card";
import { cn } from "@/lib/utils";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = {
  title: "Session credits",
  description: "Buy session credits and review your credit history.",
};

export default async function SessionCreditsPage() {
  if (await isTutorOrg()) redirect(ROUTES.MY_CLASSES);
  await requireAccess(FEATURES.SESSION_BOOKING);

  const [{ balance, entries }, packs, { config }] = await Promise.all([
    getCredits(),
    listPacks(),
    getBookingConfig(),
  ]);

  return (
    <div className="page-container">
      <PageHeader
        title="Session credits"
        description={<p className="page-description">
            {config.require_credits
              ? "Your organization requires a credit to book a mentor session."
              : "Buy credits to book mentor sessions faster, or track your history below."}
          </p>} />

      <section className="card-raised mb-8 flex items-center gap-4">
        <div className="flex-center h-14 w-14 rounded-full bg-primary/10">
          <Coins aria-hidden className="h-7 w-7 text-primary" />
        </div>
        <div>
          <p className="text-4xl font-bold tracking-tight">{balance}</p>
          <p className="text-sm text-muted-foreground">
            session credit{balance === 1 ? "" : "s"} available
          </p>
        </div>
      </section>

      <section className="mb-8">
        <h2 className="section-title mb-4">Buy more</h2>
        {packs.length === 0 ? (
          <div className="empty-state">
            <p className="text-sm">No credit packs are available right now.</p>
          </div>
        ) : (
          <div className="card-grid">
            {packs.map((pack) => (
              <CreditPackCard key={pack.id} pack={pack} />
            ))}
          </div>
        )}
      </section>

      <section>
        <h2 className="section-title mb-4">History</h2>
        {entries.length === 0 ? (
          <div className="empty-state">
            <p className="text-sm">No credit activity yet.</p>
          </div>
        ) : (
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
                  <th className="pb-2 pe-6 font-medium">Date</th>
                  <th className="pb-2 pe-6 font-medium">Reason</th>
                  <th className="pb-2 pe-6 font-medium">Change</th>
                  <th className="pb-2 font-medium">Note</th>
                </tr>
              </thead>
              <tbody>
                {entries.map((entry) => (
                  <tr className="whitespace-nowrap border-b border-border last:border-0" key={entry.id}>
                    <td className="py-3 pe-6 text-muted-foreground">
                      {new Date(entry.created_at).toLocaleDateString(undefined, {
                        year: "numeric",
                        month: "short",
                        day: "numeric",
                      })}
                    </td>
                    <td className="py-3 pe-6">{LEDGER_REASON_LABEL[entry.reason]}</td>
                    <td className={cn("py-3 pe-6 font-medium", entry.delta >= 0 ? "text-success" : "text-destructive")}>
                      {entry.delta >= 0 ? `+${entry.delta}` : entry.delta}
                    </td>
                    <td className="min-w-0 max-w-64 whitespace-normal py-3 text-muted-foreground">
                      {entry.note ?? "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>
    </div>
  );
}
