import { formatDate } from "@/lib/tickets/format";
import Link from "next/link";
import { Users } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import type { Group } from "@/lib/server/groups";
import { GroupAvatar } from "@/components/groups/group-avatar";
import ROUTES from "@/lib/routes";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";

export function MentorGroupList({ groups }: { groups: Group[] }) {
  if (groups.length === 0) {
    return (
      <div className="empty-state py-16">
        <Users aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">You are not assigned to any groups yet.</p>
      </div>
    );
  }

  return (
    <ol aria-label="Groups" className="flex flex-col gap-3">
      {groups.map((group) => (
        <LastOpenedItem as="li" id={group.id} key={group.id} scope={LAST_OPENED_SCOPE.GROUPS}>
          <Link className="card-interactive flex items-center gap-4 p-5" href={ROUTES.group(group.id)}>
            <GroupAvatar groupId={group.id} imageUrl={group.image_url} name={group.name} />
            <div className="flex flex-1 flex-col gap-1">
              <div className="flex items-center gap-2">
                <span className="font-medium">{group.name}</span>
                <Badge variant={group.status === "active" ? "default" : "secondary"}>
                  {group.status}
                </Badge>
              </div>
              {group.description && (
                <p className="line-clamp-1 text-sm text-muted-foreground">{group.description}</p>
              )}
              {group.starts_at && (
                <p className="text-xs text-muted-foreground">
                  {formatDate(group.starts_at)}
                  {group.ends_at && ` – ${formatDate(group.ends_at)}`}
                </p>
              )}
            </div>
          </Link>
        </LastOpenedItem>
      ))}
    </ol>
  );
}
