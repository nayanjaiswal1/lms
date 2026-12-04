import type { Metadata } from "next";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { requirePlatformOwner } from "@/lib/server/auth";
import { getAdminSiteStatus } from "@/lib/server/site-status";
import { BannerForm } from "./banner-form";
import { MaintenanceCard } from "./maintenance-card";

export const metadata: Metadata = { title: "Site status — Platform Console" };
export const dynamic = "force-dynamic";

export default async function PlatformSiteStatusPage() {
  await requirePlatformOwner();
  const status = await getAdminSiteStatus();

  return (
    <div className="page-container">
      <PageHeader
        description="Tell every visitor about an incident or planned downtime, or pause all writes while you work."
        title="Site status"
      />
      <div className="mt-6 stack-md">
        <BannerForm banner={status.banner} />
        <MaintenanceCard maintenance={status.maintenance} />
      </div>
    </div>
  );
}
