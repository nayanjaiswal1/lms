import { Trophy } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { UserLink } from "@/components/shared/user-link";
import type { LeaderboardRow } from "@/lib/workspace/project-types";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

interface AssignmentLeaderboardProps {
  leaderboard: LeaderboardRow[];
}

export function AssignmentLeaderboard({ leaderboard }: AssignmentLeaderboardProps) {
  if (leaderboard.length === 0) {
    return (
      <div className="empty-state py-10">
        <Trophy aria-hidden className="empty-state-icon" />
        <p className="text-sm text-muted-foreground">No students assigned to any team yet.</p>
      </div>
    );
  }

  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
            <th scope="col" className="py-2 pe-2 font-medium">#</th>
            <th scope="col" className="py-2 pe-2 font-medium">Student</th>
            <th scope="col" className="py-2 pe-2 font-medium">Team</th>
            <th scope="col" className="py-2 pe-2 text-end font-medium">Commits</th>
            <th scope="col" className="py-2 pe-2 text-end font-medium">+/-</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {leaderboard.map((row) => (
            <tr className="whitespace-nowrap" key={row.user_id}>
              <td className="py-2 pe-2 tabular-nums text-muted-foreground">{row.rank}</td>
              <td className="py-2 pe-2">
                <div className="flex items-center gap-2">
                  <UserLink className="font-medium hover:underline" userId={row.user_id}>
                    {row.name}
                  </UserLink>
                  {row.commit_count === 0 && (
                    <Badge className="badge-muted h-5 px-1.5 text-xs" variant="outline">
                      No commits
                    </Badge>
                  )}
                </div>
                <p className="text-xs text-muted-foreground">{row.email}</p>
              </td>
              <td className="py-2 pe-2 text-muted-foreground">{row.team_name}</td>
              <td className="py-2 pe-2 text-end tabular-nums font-medium">{row.commit_count}</td>
              <td className="py-2 pe-2 text-end tabular-nums text-xs">
                <span className="text-success">+{row.additions}</span>{" "}
                <span className="text-destructive">-{row.deletions}</span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </ResponsiveTable>
  );
}
