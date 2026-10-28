import type { Metadata } from "next";

import { PageHeader } from "@/components/shared/page-header";
import { getPendingAccessRequests, isSignupClosed } from "@/lib/server/signup";
import { RequestRow } from "./request-row";

export const metadata: Metadata = { title: "Access requests" };

export default async function PlatformAccessRequestsPage() {
  const requests = await getPendingAccessRequests();

  return (
    <div className="page-container">
      <PageHeader
        description={
          isSignupClosed()
            ? "Sign-ups are closed (SIGNUP_MODE=closed). Approving a request emails an invite to join as a learner."
            : "Sign-ups are open (SIGNUP_MODE=open), so new requests only arrive from links shared while they were closed."
        }
        title="Access requests"
      />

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
