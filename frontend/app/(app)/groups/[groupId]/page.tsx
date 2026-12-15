import { redirect } from "next/navigation";
import { Users } from "lucide-react";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { getGroupInvitations, type GroupInvitation, getGroupRoster, getGroupWaitlist, getOrgMembersAll } from "@/lib/server/groups";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getCourses } from "@/lib/server/courses";
import { getImportJobStatusAction } from "@/app/(app)/groups/actions";
import { AddPeoplePanel } from "@/app/(app)/groups/[groupId]/add-people-panel";
import { BulkImportPanel } from "@/app/(app)/groups/[groupId]/bulk-import-panel";
import { PeopleList, type Person } from "@/app/(app)/groups/[groupId]/people-list";
import { WaitlistList } from "@/app/(app)/groups/[groupId]/waitlist-list";
import ROUTES from "@/lib/routes";
import { canManageGroup } from "@/lib/groups/group-tabs";

interface Props {
  params: Promise<{ groupId: string }>;
  searchParams: Promise<{ job?: string }>;
}

export default async function GroupPeoplePage({ params, searchParams }: Props) {
  const { groupId: id } = await params;
  const { job: jobId } = await searchParams;
  const orgId = await getCurrentOrgId();

  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const [roster, orgMembers, invitationsPage, courses, jobStatusResult, waitlist] = await Promise.all([
    getGroupRoster(id).catch(() => ({ group: null, members: [], mentors: [] })),
    getOrgMembersAll(orgId).catch(() => []),
    getGroupInvitations(id).catch((): Page<GroupInvitation> => ({ items: [] })),
    getCourses().catch(() => []),
    jobId ? getImportJobStatusAction(id, jobId) : Promise.resolve(null),
    getGroupWaitlist(id).catch(() => []),
  ]);
  const { members, mentors } = roster;
  const initialJobStatus = jobStatusResult?.data ?? null;

  const people: Person[] = [
    ...members.map((m) => ({ ...m, role: "member" as const })),
    ...mentors.map((m) => ({ ...m, role: "mentor" as const })),
  ].sort((a, b) => a.name.localeCompare(b.name));

  const currentMemberIds = members.map((m) => m.user_id);
  const currentMentorIds = mentors.map((m) => m.user_id);

  const addPeoplePanel = (
    <AddPeoplePanel
      groupId={id}
      currentMemberIds={currentMemberIds}
      currentMentorIds={currentMentorIds}
      invitationsPage={invitationsPage}
      orgMembers={orgMembers}
    />
  );

  return (
    <section className="flex flex-col gap-6">
      {people.length === 0 ? (
        <div className="empty-state py-12">
          <Users aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No people yet</p>
          <p className="text-sm text-muted-foreground">
            Add students or mentors to get started.
          </p>
          {addPeoplePanel}
        </div>
      ) : (
        <PeopleList actions={addPeoplePanel} canManage={canManageGroup(roster.group?.access ?? "none")} groupId={id} people={people} />
      )}
      <WaitlistList capacity={roster.group?.max_members ?? null} entries={waitlist} groupId={id} />
      <BulkImportPanel groupId={id} courses={courses} initialJobStatus={initialJobStatus} orgMembers={orgMembers} />
    </section>
  );
}
