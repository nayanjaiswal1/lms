import { formatDate } from "@/lib/tickets/format";
import { nullIfMissing } from "@/lib/server/api";
import { notFound } from "next/navigation";
import { ClipboardList } from "lucide-react";
import { getOfflineTest } from "@/lib/server/groups";
import { EditableScoreCell } from "@/app/(app)/groups/[groupId]/tests/[testId]/editable-score-cell";
import { TestDetailBreadcrumb } from "@/app/(app)/groups/[groupId]/tests/[testId]/test-detail-breadcrumb";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

interface Props {
  params: Promise<{ groupId: string; testId: string }>;
}

export default async function OfflineTestDetailPage({ params }: Props) {
  const { groupId: id, testId } = await params;
  const test = await getOfflineTest(id, testId).catch(nullIfMissing);
  if (!test) notFound();

  const avg = test.scores.length > 0
    ? test.scores.reduce((sum, s) => sum + s.score, 0) / test.scores.length
    : 0;

  return (
    <section className="flex flex-col gap-6">
      <TestDetailBreadcrumb groupId={id} testTitle={test.test_name} />
      <div className="flex items-center gap-2">
        <ClipboardList aria-hidden className="h-5 w-5 text-muted-foreground" />
        <div>
          <h2 className="section-title">{test.test_name}</h2>
          <p className="text-sm text-muted-foreground">
            {formatDate(test.test_date)} · Max {test.max_score} · Class average {avg.toFixed(1)}
          </p>
        </div>
      </div>

      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
              <th className="pb-2 pe-4 font-medium">Student</th>
              <th className="pb-2 font-medium">Score</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {test.scores.map((s) => (
              <tr className="whitespace-nowrap" key={s.user_id}>
                <td className="py-2.5 pe-4">
                  <div className="flex flex-col">
                    <span className="font-medium">{s.user_name}</span>
                    <span className="text-xs text-muted-foreground">{s.email}</span>
                  </div>
                </td>
                <td className="py-2.5">
                  <EditableScoreCell
                    groupId={id}
                    initialScore={s.score}
                    testId={testId}
                    userId={s.user_id}
                  />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
    </section>
  );
}
