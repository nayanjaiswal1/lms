"use client";

import { useActionState } from "react";
import { toast } from "sonner";
import { Download } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { RefreshPoller } from "@nayanjaiswal1/kit/ui/refresh-poller";
import { formatBytes } from "@/lib/utils";
import type { OrgDataExport } from "@/lib/orgs/types";
import { requestOrgExportAction } from "@/app/(app)/org/settings/data/actions";

interface ExportPanelProps {
  exports: OrgDataExport[];
}

const STATUS_LABEL: Record<OrgDataExport["status"], string> = {
  queued: "Waiting to start",
  running: "Preparing",
  ready: "Ready",
  failed: "Failed",
  expired: "Expired",
};

const utc = new Intl.DateTimeFormat("en", { dateStyle: "medium", timeStyle: "short", timeZone: "UTC" });
const when = (iso: string | null) => (iso ? `${utc.format(new Date(iso))} UTC` : "—");

export function ExportPanel({ exports }: ExportPanelProps) {
  const inFlight = exports.some((e) => e.status === "queued" || e.status === "running");
  const [, request, pending] = useActionState(async () => {
    const res = await requestOrgExportAction();
    if (res.ok) toast.success("Export started. It appears below when it is ready.");
    else toast.error(res.error ?? "Could not start the export.");
    return res;
  }, null);

  return (
    <div className="flex flex-col gap-4">
      <RefreshPoller active={inFlight} />
      <form action={request} className="flex justify-end">
        <Button disabled={pending || inFlight} type="submit">
          {pending || inFlight ? "Preparing export…" : "Request export"}
        </Button>
      </form>
      {exports.length === 0 ? (
        <p className="text-sm text-muted-foreground">No exports yet.</p>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap text-start text-muted-foreground">
                <th className="py-2 pe-4 font-medium">Requested</th>
                <th className="py-2 pe-4 font-medium">By</th>
                <th className="py-2 pe-4 font-medium">Status</th>
                <th className="py-2 pe-4 font-medium">Size</th>
                <th className="py-2 pe-4 font-medium">Link expires</th>
                <th className="py-2 font-medium">
                  <span className="sr-only">Download</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {exports.map((e) => (
                <tr className="whitespace-nowrap border-t border-border" key={e.id}>
                  <td className="py-2 pe-4">{when(e.created_at)}</td>
                  <td className="py-2 pe-4 whitespace-normal">{e.requested_by_name || "Removed user"}</td>
                  <td className="py-2 pe-4">
                    <Badge variant={e.status === "failed" ? "destructive" : "secondary"}>{STATUS_LABEL[e.status]}</Badge>
                  </td>
                  <td className="py-2 pe-4">{e.size_bytes === null ? "—" : formatBytes(e.size_bytes)}</td>
                  <td className="py-2 pe-4">{e.status === "ready" || e.status === "expired" ? when(e.expires_at) : "—"}</td>
                  <td className="py-2">
                    {e.downloadable && (
                      <Button asChild size="sm" variant="outline">
                        <a href={`/api/org-data/exports/${e.id}/download`}>
                          <Download aria-hidden className="size-4" /> Download
                        </a>
                      </Button>
                    )}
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
