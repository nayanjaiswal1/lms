import type { Metadata } from "next";

import { PageHeader } from "@/components/shared/page-header";
import { getAccessRequestNotify, getPendingAccessRequests, getSignupMode } from "@/lib/server/signup";
import { AccessSettingsPanel } from "./access-settings";
import { RequestRow } from "./request-row";

export const metadata: Metadata = { title: "Access requests" };
// Reads the backend per request (apiGetPublic runs before any cookie access), so it must never be prerendered at build time.
export const dynamic = "force-dynamic";

export default async function PlatformAccessRequestsPage() {
  const [requests, mode, notify] = await Promise.all([
    getPendingAccessRequests(),
    getSignupMode(),
    getAccessRequestNotify(),
  ]);

  return (
    <div className="page-container">
      <PageHeader
        description="Approving a request emails an invite to join as a learner."
        title="Access requests"
      />

      <div className="mt-6">
        <AccessSettingsPanel initial={{ mode, notify }} />
      </div>

      {requests.length === 0 ? (
        <p className="empty-state mt-6">No pending requests.</p>
      ) : (
        <div className="stack-md mt-6">
          {requests.map((request) => (
            <RequestRow key={request.id} request={request} />
          ))}
        </div>
      )}
    </div>
  );
}
