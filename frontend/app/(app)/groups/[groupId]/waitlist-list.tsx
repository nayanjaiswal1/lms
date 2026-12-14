import { formatDate } from "@/lib/tickets/format";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { UserLink } from "@/components/shared/user-link";
import { RemoveMemberButton } from "@/app/(app)/groups/[groupId]/remove-member-button";
import type { WaitlistEntry } from "@/lib/server/groups";

interface WaitlistListProps {
  groupId: string;
  capacity: number | null;
  entries: WaitlistEntry[];
}

export function WaitlistList({ groupId, capacity, entries }: WaitlistListProps) {
  if (entries.length === 0) return null;
  return (
    <section aria-labelledby="waitlist-heading" className="card-base flex flex-col gap-3 p-5">
      <div className="flex flex-col gap-1">
        <h2 className="section-title" id="waitlist-heading">Waitlist ({entries.length})</h2>
        <p className="text-sm text-muted-foreground">
          {capacity ? `All ${capacity} student seats are taken. ` : ""}The first person here gets the next free seat.
        </p>
      </div>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-left text-xs text-muted-foreground">
              <th className="pb-2 font-medium">#</th>
              <th className="pb-2 font-medium">Name</th>
              <th className="pb-2 font-medium">Email</th>
              <th className="pb-2 font-medium">Waiting since</th>
              <th className="pb-2 font-medium"><span className="sr-only">Actions</span></th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {entries.map((e) => (
              <tr className="whitespace-nowrap" key={e.user_id}>
                <td className="py-2.5 pr-4 tabular-nums text-muted-foreground">{e.position}</td>
                <td className="py-2.5 pr-4 font-medium">
                  <UserLink className="hover:underline" userId={e.user_id}>{e.name}</UserLink>
                </td>
                <td className="py-2.5 pr-4 text-muted-foreground">{e.email}</td>
                <td className="py-2.5 pr-4 text-muted-foreground">{formatDate(e.added_at)}</td>
                <td className="py-2.5 text-right">
                  <RemoveMemberButton groupId={groupId} userId={e.user_id} userName={e.name} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
    </section>
  );
}
