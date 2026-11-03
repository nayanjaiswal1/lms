import type { Metadata } from "next";

import { isCurrentUserPlatformOwner } from "@/lib/server/auth";
import { NextPageLink } from "@/components/shared/next-page-link";
import { PageHeader } from "@/components/shared/page-header";
import { getAccessRequestNotify, getPendingAccessRequests, getSignupMode } from "@/lib/server/signup";
import { AccessSettingsPanel } from "./access-settings";
import { RequestRow } from "./request-row";

export const metadata: Metadata = { title: "Access requests" };
// Reads the signed-in admin's queue and the live sign-up mode; the image build has no backend to prerender against.
export const dynamic = "force-dynamic";

export default async function PlatformAccessRequestsPage({ searchParams }: { searchParams: Promise<{ cursor?: string }> }) {
  const { cursor } = await searchParams;
  const [{ items: requests, next_cursor }, mode, notify, isOwner] = await Promise.all([
    getPendingAccessRequests(cursor),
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

      {requests.length === 0 ? (
        <p className="empty-state mt-6">No pending requests.</p>
      ) : (
        <div className="stack-md mt-6">
          {requests.map((request) => (
            <RequestRow canApprove={isOwner} key={request.id} request={request} />
          ))}
        </div>
      )}
      <NextPageLink nextCursor={next_cursor} />
    </div>
  );
}
