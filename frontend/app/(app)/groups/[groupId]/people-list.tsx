"use client";

import { formatDate } from "@/lib/tickets/format";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { ManagePeopleDialog } from "@/app/(app)/groups/[groupId]/manage-people-dialog";
import { UserLink } from "@/components/shared/user-link";
import { ListSearch } from "@/components/shared/list-search";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

export interface Person {
  user_id: string;
  name: string;
  email: string;
  added_at: string;
  role: "member" | "mentor";
}

interface Props {
  groupId: string;
  people: Person[];
  canManage: boolean;
  actions?: React.ReactNode;
}

const ROLE_FILTERS = ["all", "member", "mentor"] as const;
const ROLE_FILTER_LABEL: Record<(typeof ROLE_FILTERS)[number], string> = {
  all:    "All roles",
  member: "Members",
  mentor: "Mentors",
};

export function PeopleList({ groupId, people, canManage, actions }: Props) {
  const [role, setRole] = useQueryState("role", parseAsStringLiteral(ROLE_FILTERS).withDefault("all"));

  const [q] = useQueryState("q", parseAsString.withDefault(""));
  const needle = q.trim().toLowerCase();

  const filtered = people.filter(
    (p) =>
      (role === "all" || p.role === role) &&
      (!needle || p.name.toLowerCase().includes(needle) || p.email.toLowerCase().includes(needle)),
  );

  return (
    <div className="flex flex-col gap-4">
      <div className="flex-between gap-4 flex-wrap">
        <div className="flex flex-wrap items-center gap-3">
          <ListSearch label="Search people by name or email" refresh={false} />
          <p className="text-sm text-muted-foreground">
            {filtered.length} {filtered.length === 1 ? "person" : "people"}
          </p>
          <Select value={role} onValueChange={(v) => void setRole(v as (typeof ROLE_FILTERS)[number])}>
            <SelectTrigger aria-label="Filter by role" className="h-8 w-32">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {ROLE_FILTERS.map((f) => (
                <SelectItem key={f} value={f}>{ROLE_FILTER_LABEL[f]}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="flex items-center gap-2">
          <ManagePeopleDialog canManage={canManage} groupId={groupId} people={people} />
          {actions}
        </div>
      </div>

      {filtered.length === 0 ? (
        <p className="text-sm text-muted-foreground py-6 text-center">{needle ? "No one in this group matches the search." : `No ${ROLE_FILTER_LABEL[role].toLowerCase()} in this group.`}</p>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
                <th className="pb-2 font-medium">Name</th>
                <th className="pb-2 font-medium">Email</th>
                <th className="pb-2 font-medium">Role</th>
                <th className="pb-2 font-medium">Joined</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {filtered.map((p) => (
                <tr className="whitespace-nowrap" key={`${p.role}-${p.user_id}`}>
                  <td className="py-2.5 pe-4 font-medium">
                    <UserLink className="hover:underline" userId={p.user_id}>
                      {p.name}
                    </UserLink>
                  </td>
                  <td className="py-2.5 pe-4 text-muted-foreground">{p.email}</td>
                  <td className="py-2.5 pe-4">
                    <Badge variant={p.role === "mentor" ? "default" : "secondary"}>
                      {p.role === "mentor" ? "Mentor" : "Member"}
                    </Badge>
                  </td>
                  <td className="py-2.5 pe-4 text-muted-foreground">
                    {formatDate(p.added_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </div>
  );
}
