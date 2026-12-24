import type { Metadata } from "next";
import { NavHubGrid } from "@/components/shared/nav-hub-grid";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ACCESS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";

export const metadata: Metadata = { title: "Instructor" };

export default async function TeachHubPage() {
  await requireAnyPermission(ACCESS.TEACH_HUB);
  return (
    <div className="page-container">
      <PageHeader title="Instructor" description="Course authoring, assessments, question bank, and mentoring in one place." />

      <NavHubGrid catalogue="teach" />
    </div>
  );
}
