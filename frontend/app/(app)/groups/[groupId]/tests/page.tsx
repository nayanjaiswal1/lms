import { formatDate } from "@/lib/tickets/format";
import Link from "next/link";
import { ClipboardList, Plus } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { listOfflineTests } from "@/lib/server/groups";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { resolveTerminology } from "@/lib/terminology";
import ROUTES from "@/lib/routes";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

interface Props {
  params: Promise<{ groupId: string }>;
}

export default async function OfflineTestsPage({ params }: Props) {
  const { groupId: id } = await params;
  const [tests, orgType] = await Promise.all([
    listOfflineTests(id).catch(() => []),
    getCurrentOrgType(),
  ]);
  const t = resolveTerminology(orgType);

  return (
    <section className="flex flex-col gap-6">
      <div className="flex-between">
        <div className="flex items-center gap-2">
          <ClipboardList aria-hidden className="h-5 w-5 text-muted-foreground" />
          <h2 className="section-title">{t.class_} Test Results</h2>
        </div>
        <Button asChild size="sm">
          <Link href={ROUTES.groupTab(id, "tests/new")}>
            <Plus aria-hidden className="me-1.5 h-4 w-4" />
            Enter Scores
          </Link>
        </Button>
      </div>

      {tests.length === 0 ? (
        <div className="empty-state py-10">
          <ClipboardList aria-hidden className="h-8 w-8 text-muted-foreground" />
          <p className="mt-2 text-sm text-muted-foreground">No test results entered yet.</p>
        </div>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
                <th className="pb-2 pe-4 font-medium">Test</th>
                <th className="pb-2 pe-4 font-medium">Date</th>
                <th className="pb-2 pe-4 font-medium">Max score</th>
                <th className="pb-2 pe-4 font-medium">{t.studentPlural} entered</th>
                <th className="pb-2 font-medium">Class average</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {tests.map((test) => (
                <tr className="whitespace-nowrap" key={test.test_id}>
                  <td className="py-2.5 pe-4">
                    <Link
                      className="font-medium text-primary hover:underline"
                      href={ROUTES.groupTab(id, `tests/${test.test_id}`)}
                    >
                      {test.test_name}
                    </Link>
                  </td>
                  <td className="py-2.5 pe-4 text-muted-foreground">
                    {formatDate(test.test_date)}
                  </td>
                  <td className="py-2.5 pe-4 tabular-nums">{test.max_score}</td>
                  <td className="py-2.5 pe-4 tabular-nums">{test.student_count}</td>
                  <td className="py-2.5 tabular-nums font-medium">{test.avg_score.toFixed(1)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}
    </section>
  );
}
