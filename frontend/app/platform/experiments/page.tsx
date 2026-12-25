import type { Metadata } from "next";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { getExperiments } from "@/lib/experiments";
import { ExperimentToggle } from "./experiment-toggle";

export const metadata: Metadata = { title: "Experiments · Platform" };

const STATUS_LABELS = { not_started: "Not started", running: "Running", stopped: "Stopped" } as const;

export default async function ExperimentsPage() {
  const experiments = await getExperiments();
  return (
    <div className="page-container">
      <PageHeader description="Each person always sees the same version. Results count people who enrolled in a course after they saw it." title="Experiments" />
      <ul className="list-stack mt-6">
        {experiments.map((e) => (
          <li className="card-base flex flex-col gap-4 p-5" key={e.key}>
            <div className="flex-between gap-4">
              <div>
                <h2 className="subsection-title">{e.name}</h2>
                <p className="text-sm text-muted-foreground">{e.description}</p>
              </div>
              <div className="flex items-center gap-3">
                <Badge variant="secondary">{STATUS_LABELS[e.status]}</Badge>
                <ExperimentToggle experimentKey={e.key} running={e.status === "running"} />
              </div>
            </div>
            <table className="w-full text-sm tabular-nums">
              <thead>
                <tr className="border-b border-border text-left">
                  <th className="py-2" scope="col">Version</th>
                  <th className="py-2 text-right" scope="col">People</th>
                  <th className="py-2 text-right" scope="col">Enrolled</th>
                  <th className="py-2 text-right" scope="col">Rate</th>
                </tr>
              </thead>
              <tbody>
                {e.results.map((r) => (
                  <tr key={r.variant}>
                    <th className="py-2 text-left font-normal" scope="row">{r.variant}</th>
                    <td className="py-2 text-right">{r.users}</td>
                    <td className="py-2 text-right">{r.converted}</td>
                    <td className="py-2 text-right">{r.users > 0 ? `${((r.converted / r.users) * 100).toFixed(1)}%` : "0%"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </li>
        ))}
      </ul>
    </div>
  );
}
