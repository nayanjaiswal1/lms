import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { ProgressRing } from "@/components/shared/progress-ring";
import ROUTES from "@/lib/routes";
import { formatDuration } from "@/lib/paths/duration";
import { percentOf } from "@/lib/paths/guest-progress";
import { PathIcon } from "@/lib/paths/icons";
import type { UserPathSummary } from "@/lib/server/paths";

interface PathsSheetProps {
  paths: UserPathSummary[];
}

/** One row per tracked path, spreadsheet style. */
export function PathsSheet({ paths }: PathsSheetProps) {
  return (
    <div className="table-responsive">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b text-left text-xs text-muted-foreground">
            <th className="px-3 py-2 font-medium">Name</th>
            <th className="px-3 py-2 font-medium">Kind</th>
            <th className="px-3 py-2 font-medium">Category</th>
            <th className="px-3 py-2 font-medium">Duration</th>
            <th className="px-3 py-2 font-medium">Status</th>
            <th className="px-3 py-2 text-right font-medium">Items</th>
            <th className="px-3 py-2 text-right font-medium">Progress</th>
          </tr>
        </thead>
        <tbody>
          {paths.map((path) => {
            const isRoadmap = path.kind === "roadmap";
            const pct = percentOf(path.solved_count, path.item_count);
            const status = isRoadmap && path.is_behind && path.status === "active" ? "behind plan" : path.status;
            return (
              <tr className="whitespace-nowrap border-b odd:bg-muted/40" key={path.id}>
                <td className="max-w-80 px-3 py-2">
                  <Link className="flex items-center gap-2 font-medium text-foreground hover:text-primary" href={ROUTES.learningPath(path.slug)}>
                    <PathIcon className="h-4 w-4 shrink-0 text-primary" kind={path.kind} name={path.icon} />
                    <span className="truncate">{path.name}</span>
                  </Link>
                </td>
                <td className="px-3 py-2 text-muted-foreground">{isRoadmap ? "Roadmap" : "List"}</td>
                <td className="px-3 py-2 text-muted-foreground">{path.category ?? ""}</td>
                <td className="px-3 py-2 text-muted-foreground">{path.duration_days ? formatDuration(path.duration_days) : ""}</td>
                <td className="px-3 py-2">{status && <Badge variant="outline">{status}</Badge>}</td>
                <td className="px-3 py-2 text-right tabular-nums">
                  {path.solved_count}/{path.item_count}
                </td>
                <td className="px-3 py-2">
                  <div className="flex items-center justify-end gap-2">
                    <ProgressRing className="stroke-primary" pct={pct} size={18} />
                    <span className="w-9 text-right tabular-nums text-muted-foreground">{pct}%</span>
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
