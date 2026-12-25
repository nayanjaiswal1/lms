import type { Metadata } from "next";

import { getAdminChangeRequests } from "@/lib/server/change-requests";
import { ChangeRequestRow } from "./change-request-row";

export const metadata: Metadata = { title: "Change requests" };
export const dynamic = "force-dynamic";

export default async function PendingChangeRequestsPage() {
  const requests = await getAdminChangeRequests("pending");
  if (requests.length === 0) return <p className="empty-state">Nothing waiting for review.</p>;
  return (
    <div className="space-y-4">
      {requests.map((r) => (
        <ChangeRequestRow key={r.id} request={r} />
      ))}
    </div>
  );
}
