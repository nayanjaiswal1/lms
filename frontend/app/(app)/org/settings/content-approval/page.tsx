import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { BadgeCheck } from "lucide-react";
import { SectionHeader } from "@nayanjaiswal1/kit/ui/section-header";
import { ApprovalModeForm } from "@/app/(app)/org/settings/content-approval/approval-mode-form";
import { PendingApprovals } from "@/app/(app)/org/settings/content-approval/pending-approvals";
import { apiGet, apiGetPage } from "@/lib/server/api";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { getCurrentOrgId } from "@/lib/server/claims";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import type { ContentApprovalMode, PendingApproval } from "@/lib/content-approval";

export const metadata: Metadata = {
  title: "Content approval · Organization settings",
};

export default async function ContentApprovalPage() {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.CONTENT.APPROVE)) permissionDenied();

  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const canConfigure = myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG) && myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY);
  const [pending, setting] = await Promise.all([
    apiGetPage<PendingApproval>(`/api/orgs/${orgId}/content/approvals/pending`),
    canConfigure
      ? apiGet<{ content_approval: ContentApprovalMode }>(`/api/orgs/${orgId}/content-approval`)
      : Promise.resolve(null),
  ]);

  return (
    <div className="flex flex-col gap-6">
      {setting && (
        <div className="card-base">
          <SectionHeader
            description="Decide whether imported courses go live on their own or wait for an admin."
            icon={BadgeCheck}
            title="Content approval"
          />
          <ApprovalModeForm mode={setting.content_approval} />
        </div>
      )}
      <div className="flex flex-col gap-4">
        <h2 className="section-title">Waiting for approval</h2>
        <PendingApprovals page={pending} />
      </div>
    </div>
  );
}
