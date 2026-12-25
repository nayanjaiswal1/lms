import type { Metadata } from "next";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { GradingForm } from "@/components/cohort/grading-form";
import { UserLink } from "@/components/shared/user-link";
import { getGradebook } from "@/lib/cohort/server";
import type { RiskFlag, StudentGrade } from "@/lib/cohort/types";
import { canManageGroup } from "@/lib/groups/group-tabs";
import { getGroup } from "@/lib/server/groups";

export const metadata: Metadata = { title: "Grades" };

const RISK_LABELS: Record<RiskFlag, string> = {
  low_grade: "Below the pass mark",
  low_attendance: "Low attendance",
  behind: "Behind on courses",
  inactive: "Inactive for 2 weeks",
};

const PARTS = [
  { key: "assignments", label: "Assignments" },
  { key: "quizzes", label: "Tests" },
  { key: "attendance", label: "Attendance" },
  { key: "projects", label: "Projects" },
] as const;

interface Props {
  params: Promise<{ groupId: string }>;
}

const percent = (v: number | null) => (v === null ? "–" : `${Math.round(v)}%`);

function pace(s: StudentGrade): string {
  if (s.progress === null) return "–";
  return s.expected === null ? percent(s.progress) : `${percent(s.progress)} of ${percent(s.expected)} expected`;
}

export default async function GroupGradesPage({ params }: Props) {
  const { groupId } = await params;
  const [group, { grading, items, is_staff }] = await Promise.all([getGroup(groupId), getGradebook(groupId)]);
  const atRisk = items.filter((s) => s.risks.length > 0).length;

  return (
    <section className="flex flex-col gap-6">
      <p className="text-sm text-muted-foreground">
        Final grade: {PARTS.map((p) => `${p.label.toLowerCase()} ${grading[p.key]}%`).join(", ")}. Pass mark {grading.pass_mark}%. A part with nothing to grade yet doesn&apos;t count.
        {is_staff && atRisk > 0 && ` ${atRisk} ${atRisk === 1 ? "student needs" : "students need"} attention.`}
      </p>
      {canManageGroup(group.access) && <GradingForm grading={grading} groupId={groupId} />}
      {items.length === 0 ? (
        <p className="text-sm text-muted-foreground">No grades yet.</p>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
                <th className="pb-2 pe-4 font-medium" scope="col">Name</th>
                {PARTS.map((p) => <th className="pb-2 pe-4 font-medium" key={p.key} scope="col">{p.label}</th>)}
                <th className="pb-2 pe-4 font-medium" scope="col">Final</th>
                <th className="pb-2 pe-4 font-medium" scope="col">Course progress</th>
                {is_staff && <th className="pb-2 font-medium" scope="col">Needs attention</th>}
              </tr>
            </thead>
            <tbody>
              {items.map((s) => (
                <tr className="border-b border-border last:border-0" key={s.user_id}>
                  <td className="py-3 pe-4 font-medium">{is_staff ? <UserLink userId={s.user_id}>{s.name}</UserLink> : s.name}</td>
                  {PARTS.map((p) => <td className="py-3 pe-4 tabular-nums" key={p.key}>{percent(s[p.key])}</td>)}
                  <td className="py-3 pe-4 tabular-nums">
                    {s.final === null ? "–" : <Badge variant={s.passed ? "default" : "destructive"}>{s.final}%</Badge>}
                  </td>
                  <td className="py-3 pe-4 tabular-nums">{pace(s)}</td>
                  {is_staff && (
                    <td className="py-3">
                      <div className="flex flex-wrap gap-1">
                        {s.risks.map((r) => <Badge key={r} variant="outline">{RISK_LABELS[r]}</Badge>)}
                      </div>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </section>
  );
}
