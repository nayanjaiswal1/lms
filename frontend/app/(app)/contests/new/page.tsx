import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ContestFormLoader } from "@/components/contests/contest-form-loader";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";

export const metadata = { title: "New contest" };

export default async function NewContestPage() {
  await requireAnyPermission([PERMISSIONS.CONTESTS.MANAGE]);
  return (
    <div className="page-container-sm space-y-6">
      <PageHeader description="Pick coding problems from your organisation's courses. It stays a draft until you publish it." title="New contest" />
      <ContestFormLoader contest={null} />
    </div>
  );
}
