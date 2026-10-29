import { ChangeRequestHistory } from "@/components/change-requests/change-request-history";
import { PendingApprovalBanner } from "@/components/change-requests/pending-approval-banner";
import type { ChangeRequestKind } from "@/lib/change-requests";
import { getOrgChangeRequests } from "@/lib/server/change-requests";

const RECENT_DECISIONS = 5;

interface OrgChangeRequestsProps {
  orgId: string;
  /** Only requests of these kinds (the page's own settings). */
  kinds: ChangeRequestKind[];
}

/** Pending approvals plus recent decisions for one settings page. */
export async function OrgChangeRequests({ orgId, kinds }: OrgChangeRequestsProps) {
  const all = (await getOrgChangeRequests(orgId)).filter((r) => kinds.includes(r.kind));
  const pending = all.filter((r) => r.status === "pending");
  const decided = all.filter((r) => r.status !== "pending").slice(0, RECENT_DECISIONS);
  return (
    <>
      <PendingApprovalBanner orgId={orgId} requests={pending} />
      <ChangeRequestHistory requests={decided} />
    </>
  );
}
