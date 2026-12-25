import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { reportQuery, type SkillFilters, type SkillPage } from "@/lib/orgs/reports";

const monthLabel = new Intl.DateTimeFormat("en", { month: "short", year: "2-digit", timeZone: "UTC" });

function changeLabel(change: number | null): string {
  if (change === null) return "Not enough answers";
  if (change === 0) return "No change";
  return `${change > 0 ? "Up" : "Down"} ${Math.abs(change)} points`;
}

interface SkillProgressReportProps {
  page: SkillPage;
  filters: SkillFilters;
  href: string;
  showLearners?: boolean;
}

export function SkillProgressReport({ page, filters, href, showLearners = false }: SkillProgressReportProps) {
  const [first] = page.items;
  return (
    <>
      {first ? (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <caption className="sr-only">Share of correct answers for each skill, by month</caption>
            <thead>
              <tr className="text-start text-muted-foreground">
                <th className="py-2 pe-4 font-medium" scope="col">Skill</th>
                {showLearners && <th className="py-2 pe-4 font-medium" scope="col">Learners</th>}
                {first.points.map((p) => (
                  <th className="py-2 pe-4 font-medium" key={p.month} scope="col">{monthLabel.format(new Date(p.month))}</th>
                ))}
                <th className="py-2 font-medium" scope="col">Change</th>
              </tr>
            </thead>
            <tbody>
              {page.items.map((s) => (
                <tr className="border-t border-border tabular-nums" key={s.skill}>
                  <th className="py-2 pe-4 text-start font-medium" scope="row">{s.skill}</th>
                  {showLearners && <td className="py-2 pe-4">{s.learners}</td>}
                  {s.points.map((p) => (
                    <td className="py-2 pe-4" key={p.month}>
                      {p.answers === 0 ? "—" : (
                        <>
                          {Math.round((p.correct / p.answers) * 100)}%
                          <div className="text-xs text-muted-foreground">{p.correct} of {p.answers}</div>
                        </>
                      )}
                    </td>
                  ))}
                  <td className="py-2">{changeLabel(s.change_points)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      ) : (
        <div className="empty-state py-12">
          <p className="text-sm text-muted-foreground">No marked answers on tagged questions in this period.</p>
        </div>
      )}
      {page.next_cursor && (
        <Button asChild className="self-start" variant="outline">
          <Link href={`${href}${reportQuery({ ...filters, cursor: page.next_cursor })}`}>Next page</Link>
        </Button>
      )}
    </>
  );
}
