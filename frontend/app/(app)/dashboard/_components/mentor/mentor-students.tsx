import Link from "next/link";
import { PartyPopper } from "lucide-react";

import { MEMBER_STATUS_BADGE } from "@/components/groups/member-status";
import { Badge } from "@/components/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { formatLastActive } from "@/lib/mentoring/format";
import ROUTES from "@/lib/routes";
import { DashboardEmptyState } from "../empty-state";
import { DashboardSectionHeader } from "../section-header";
import { atRiskStudents, loadGroupPulse } from "./mentor-data";

const STUDENT_LIMIT = 6;

function initials(name: string): string {
  return name.split(" ").filter(Boolean).slice(0, 2).map((w) => w[0].toUpperCase()).join("");
}

// Who to check in with: every not-on-track student, each with the reason and a direct way in.
export async function MentorStudents({ canList }: { canList: boolean }) {
  const pulse = await loadGroupPulse(canList, true);
  const students = atRiskStudents(pulse);
  const more = students.length - STUDENT_LIMIT;

  return (
    <section aria-labelledby="mentor-students" className="scroll-mt-24" id="students">
      <DashboardSectionHeader id="mentor-students" title="Students to check in with" />
      {students.length === 0 ? (
        <DashboardEmptyState
          compact
          icon={PartyPopper}
          message={pulse.length === 0 ? "Student progress shows here once you mentor an active group." : "Everyone is on track. Nice work."}
        />
      ) : (
        <ul className="card-base divide-y divide-border p-0">
          {students.slice(0, STUDENT_LIMIT).map((s) => {
            const badge = MEMBER_STATUS_BADGE[s.status];
            const lastActive = formatLastActive(s.last_active_at);
            return (
              <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center" key={s.user_id}>
                <div className="flex min-w-0 flex-1 items-center gap-3">
                  <span aria-hidden className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-muted text-sm font-semibold">
                    {initials(s.name)}
                  </span>
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <span className="flex min-w-0 items-center gap-2">
                      <span className="truncate font-medium">{s.name}</span>
                      <Badge variant={badge.variant}>{badge.label}</Badge>
                    </span>
                    <span className="truncate text-sm">{s.reason}</span>
                    <span className="truncate text-xs text-muted-foreground">
                      {s.group_name} · {lastActive ? `Last active ${lastActive}` : "Never signed in"}
                    </span>
                  </div>
                </div>
                <div className="flex shrink-0 gap-2">
                  <Button asChild size="sm" variant="outline">
                    <Link href={`${ROUTES.groupTab(s.group_id, "progress")}?q=${encodeURIComponent(s.email)}`}>View progress</Link>
                  </Button>
                  <Button asChild size="sm" variant="ghost">
                    <Link href={ROUTES.groupTab(s.group_id, "chat")}>Group chat</Link>
                  </Button>
                </div>
              </li>
            );
          })}
          {more > 0 && (
            <li className="p-3 text-center text-sm text-muted-foreground">
              {more} more across your groups. Open a group&apos;s Progress tab to see them all.
            </li>
          )}
        </ul>
      )}
    </section>
  );
}
