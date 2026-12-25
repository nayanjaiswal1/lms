import type { Metadata } from "next";
import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ActionButton } from "@/components/cohort/action-button";
import { withdrawApplicationAction } from "@/lib/cohort/actions";
import { APPLICATION_LABELS } from "@/lib/cohort/labels";
import { getOpenAdmissions } from "@/lib/cohort/server";
import ROUTES from "@/lib/routes";
import { formatDate } from "@/lib/tickets/format";

export const metadata: Metadata = { title: "Apply to a group" };

export default async function AdmissionsPage() {
  const items = await getOpenAdmissions();
  return (
    <div className="page-container">
      <h1 className="page-title mb-6">Apply to a group</h1>
      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground">No group takes applications right now.</p>
      ) : (
        <ul className="flex flex-col gap-4">
          {items.map((g) => (
            <li className="card-base flex flex-col gap-3 p-5" key={g.group_id}>
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="font-medium">{g.name}</h2>
                {g.my_status && <Badge variant="secondary">{APPLICATION_LABELS[g.my_status]}</Badge>}
              </div>
              {(g.intro || g.description) && <p className="whitespace-pre-wrap text-sm">{g.intro || g.description}</p>}
              <p className="text-xs text-muted-foreground">
                {g.starts_at && `Starts ${formatDate(g.starts_at)}. `}{g.closes_at && `Apply before ${formatDate(g.closes_at)}.`}
              </p>
              {g.my_note && <p className="whitespace-pre-wrap text-sm text-muted-foreground">{g.my_note}</p>}
              {!g.my_status && g.is_open && <Button asChild className="w-fit" size="sm"><Link href={ROUTES.admission(g.group_id)}>Apply</Link></Button>}
              {(g.my_status === "pending" || g.my_status === "waitlisted") && (
                <ActionButton className="w-fit" run={withdrawApplicationAction.bind(null, g.group_id)} size="sm" success="Application withdrawn." variant="outline">
                  Withdraw application
                </ActionButton>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
