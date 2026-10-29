import type { Metadata } from "next";

import { PageHeader } from "@/components/shared/page-header";
import { PLATFORM_ROLE_LABEL } from "@/lib/platform";
import { requirePlatformOwner } from "@/lib/server/auth";
import { getPlatformStaff } from "@/lib/server/change-requests";
import { AddStaffForm } from "./add-staff-form";
import { DemoteStaffButton } from "./demote-staff-button";

export const metadata: Metadata = { title: "Platform staff" };
export const dynamic = "force-dynamic";

export default async function PlatformStaffPage() {
  const owner = await requirePlatformOwner();
  const staff = await getPlatformStaff();

  return (
    <div className="page-container">
      <PageHeader
        description="Staff can review change requests, access requests, pricing and features. Only the Platform owner manages this list."
        title="Platform staff"
      />

      <div className="mt-6">
        <AddStaffForm />
      </div>

      <ul className="stack-sm mt-6">
        {staff.map((member) => (
          <li className="card-base flex items-center justify-between gap-3 p-4" key={member.id}>
            <div className="min-w-0">
              <p className="truncate font-medium text-foreground">{member.name}</p>
              <p className="truncate text-sm text-muted-foreground">{member.email}</p>
            </div>
            <div className="flex shrink-0 items-center gap-3">
              <span className="text-sm text-muted-foreground">{PLATFORM_ROLE_LABEL[member.platform_role]}</span>
              {member.platform_role === "platform_admin" && member.id !== owner.id && (
                <DemoteStaffButton name={member.name} userId={member.id} />
              )}
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}
