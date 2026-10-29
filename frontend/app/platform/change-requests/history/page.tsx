import type { Metadata } from "next";

import { ChangeRequestHistory } from "@/components/change-requests/change-request-history";
import { getAdminChangeRequests } from "@/lib/server/change-requests";

export const metadata: Metadata = { title: "Change request history" };
export const dynamic = "force-dynamic";

export default async function ChangeRequestHistoryPage() {
  const all = await getAdminChangeRequests("all");
  const decided = all.filter((r) => r.status !== "pending");
  if (decided.length === 0) return <p className="empty-state">No decisions yet.</p>;
  return <ChangeRequestHistory heading={null} requests={decided} showOrg />;
}
