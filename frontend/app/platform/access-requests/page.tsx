import type { Metadata } from "next";

import { isCurrentUserPlatformOwner } from "@/lib/server/auth";
import { PageHeader } from "@/components/shared/page-header";
import { getAccessRequestNotify, getPendingAccessRequests, getSignupMode } from "@/lib/server/signup";
import { AccessSettingsPanel } from "./access-settings";
import { RequestList } from "./request-list";

export const metadata: Metadata = { title: "Access requests" };
// Reads the signed-in admin's queue and the live sign-up mode; the image build has no backend to prerender against.
export const dynamic = "force-dynamic";

export default async function PlatformAccessRequestsPage() {
  const [requestPage, mode, notify, isOwner] = await Promise.all([
    getPendingAccessRequests(),
    getSignupMode(),
    getAccessRequestNotify(),
    isCurrentUserPlatformOwner(),
  ]);

  return (
    <div className="page-container">
      <PageHeader
        description={
          isOwner
            ? "Approving a request emails an invite to join as a learner."
            : "Platform admins can review and decline requests; only the platform owner can approve them."
        }
        title="Access requests"
      />

      {isOwner && (
        <div className="mt-6">
          <AccessSettingsPanel initial={{ mode, notify }} />
        </div>
      )}

      {requestPage.items.length === 0 ? (
        <p className="empty-state mt-6">No pending requests.</p>
      ) : (
        <RequestList canApprove={isOwner} page={requestPage} />
      )}
    </div>
  );
}
