import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Database, History } from "lucide-react";
import { SectionHeader } from "@nayanjaiswal1/kit/ui/section-header";
import { getOrgDataExports, getOrgRetention } from "@/lib/orgs/server";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { ExportPanel } from "@/app/(app)/org/settings/data/export-panel";
import { RetentionForm } from "@/app/(app)/org/settings/data/retention-form";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Data & retention · Organization Settings",
};

export default async function OrgDataPage() {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY)) notFound();

  const [exports, retention] = await Promise.all([getOrgDataExports(), getOrgRetention()]);

  return (
    <div className="space-y-6">
      <div className="card-base p-6">
        <SectionHeader
          description="Download your organization's members, groups, enrolments and progress, assessment results and authored content as a zip of CSV and JSON files. Each export is recorded in the audit log, and its download link expires after 3 days."
          icon={Database}
          title="Export your data"
        />
        <div className="mt-6">
          <ExportPanel exports={exports} />
        </div>
      </div>

      <div className="card-base p-6">
        <SectionHeader
          description="Choose how long activity and attempt-event history is kept. By default everything is kept."
          icon={History}
          title="Retention"
        />
        <div className="mt-6">
          <RetentionForm retention={retention} />
        </div>
      </div>
    </div>
  );
}
