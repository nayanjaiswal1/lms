import { PLATFORM_ROLE_LABEL } from "@/lib/platform";
import { getPlatformStaff } from "@/lib/server/change-requests";
import { AddStaffForm } from "./add-staff-form";
import { DemoteStaffButton } from "./demote-staff-button";
import { EmailText } from "@/components/shared/email-text";

interface StaffSectionProps {
  ownerId: string;
}

export async function StaffSection({ ownerId }: StaffSectionProps) {
  const staff = await getPlatformStaff();

  return (
    <section className="mt-10">
      <h2 className="section-title">Platform staff</h2>
      <p className="mt-1 text-sm text-muted-foreground">
        Staff can review change requests, access requests, pricing and features. Only Platform owners manage this list. An owner can remove another owner, but never themselves.
      </p>
      <div className="mt-4">
        <AddStaffForm />
      </div>
      <ul className="list-stack mt-4">
        {staff.map((member) => (
          <li className="card-base flex items-center justify-between gap-3 p-4" key={member.id}>
            <div className="min-w-0">
              <p className="truncate font-medium text-foreground">{member.name}</p>
              <p className="truncate text-sm text-muted-foreground"><EmailText email={member.email} /></p>
            </div>
            <div className="flex shrink-0 items-center gap-3">
              <span className="text-sm text-muted-foreground">{PLATFORM_ROLE_LABEL[member.platform_role]}</span>
              {member.id !== ownerId && (
                <DemoteStaffButton isOwner={member.platform_role === "super_admin"} name={member.name} userId={member.id} />
              )}
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}
