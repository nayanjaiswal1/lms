"use client";

import { useState } from "react";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { toast } from "sonner";
import { Undo2 } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import { stateChanges } from "@/lib/settings/action-log-changes";
import { loadMoreMcpActionsAction, revertMcpActionAction } from "@/app/(app)/settings/integrations/activity/actions";
import { humanizeKey } from "@/lib/humanize";

export interface McpActionLogEntry {
  id: string;
  tool_name: string;
  args: unknown;
  target_type?: string;
  target_id?: string;
  before_state?: unknown;
  after_state?: unknown;
  revertible: boolean;
  reverted_at?: string | null;
  created_at: string;
}

function toolLabel(toolName: string): string {
  return humanizeKey(toolName);
}

function toolBadgeVariant(toolName: string): "default" | "secondary" | "destructive" | "outline" {
  if (toolName.startsWith("create") || toolName.startsWith("add")) return "default";
  if (toolName.startsWith("delete")) return "destructive";
  if (toolName.startsWith("update") || toolName.startsWith("save") || toolName.startsWith("log")) return "secondary";
  return "outline";
}

function formatRelativeTime(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const seconds = Math.floor(diff / 1000);
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days}d ago`;
  return new Date(iso).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
}

function summarizeArgs(args: unknown): string {
  if (!args || typeof args !== "object") return "";
  return Object.entries(args as Record<string, unknown>)
    .map(([key, value]) => {
      const str = typeof value === "string" ? value : JSON.stringify(value);
      const truncated = str.length > 60 ? `${str.slice(0, 60)}…` : str;
      return `${key}: ${truncated}`;
    })
    .join("  ·  ");
}

export function McpActionLog({ page }: { page: Page<McpActionLogEntry> }) {
  const { items: entries, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreMcpActionsAction);
  const [revertTarget, setRevertTarget] = useState<McpActionLogEntry | null>(null);

  async function handleRevert() {
    if (!revertTarget) return;
    const target = revertTarget;
    setRevertTarget(null);
    const result = await revertMcpActionAction(target.id);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`Reverted "${toolLabel(target.tool_name)}".`);
  }

  return (
    <section aria-labelledby="mcp-activity-heading" className="card-base p-6">
      <div className="mb-6">
        <h2 className="text-lg font-semibold text-foreground" id="mcp-activity-heading">
          Activity Log
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Every action your connected AI has taken on your account. Revert anything you didn&apos;t mean to happen.
        </p>
      </div>

      {entries.length === 0 ? (
        <div className="empty-state py-12">
          <p className="text-sm text-muted-foreground">No AI activity recorded yet.</p>
        </div>
      ) : (
        <div>
          {entries.map((entry) => {
            const canRevert = entry.revertible && !entry.reverted_at;
            const argsSummary = summarizeArgs(entry.args);
            const changes = stateChanges(entry.before_state, entry.after_state);

            return (
              <div className="flex flex-col gap-3 border-b border-border py-4 last:border-0" key={entry.id}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={toolBadgeVariant(entry.tool_name)}>{toolLabel(entry.tool_name)}</Badge>
                    {entry.target_type && (
                      <span className="text-xs text-muted-foreground">
                        {entry.target_type}
                        {entry.target_id && (
                          <span className="ms-1 font-mono text-foreground">#{entry.target_id.slice(0, 8)}</span>
                        )}
                      </span>
                    )}
                    <span className="text-xs text-muted-foreground">{formatRelativeTime(entry.created_at)}</span>
                    {entry.reverted_at && <Badge variant="outline">Reverted</Badge>}
                  </div>

                  {canRevert && (
                    <Button size="sm" variant="outline" onClick={() => setRevertTarget(entry)}>
                      <Undo2 aria-hidden className="me-1.5 h-3.5 w-3.5" />
                      Revert
                    </Button>
                  )}
                </div>

                {argsSummary && <p className="truncate text-xs text-muted-foreground">{argsSummary}</p>}

                {changes.length > 0 && (
                  <ResponsiveTable>
                    <table className="w-full text-xs">
                      <thead>
                        <tr className="border-b border-border text-start text-muted-foreground">
                          <th className="py-1.5 pe-4 font-medium">Field</th>
                          <th className="py-1.5 pe-4 font-medium">Before</th>
                          <th className="py-1.5 font-medium">After</th>
                        </tr>
                      </thead>
                      <tbody>
                        {changes.map((c) => (
                          <tr className="border-b border-border/60 align-top last:border-0" key={c.field}>
                            <th className="py-1.5 pe-4 text-start font-medium text-muted-foreground" scope="row">{c.field}</th>
                            <td className="break-words py-1.5 pe-4 text-muted-foreground">{c.before}</td>
                            <td className="break-words py-1.5 text-foreground">{c.after}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </ResponsiveTable>
                )}
              </div>
            );
          })}

          <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
        </div>
      )}

      <AlertDialog open={revertTarget !== null} onOpenChange={(open) => !open && setRevertTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Revert &quot;{revertTarget && toolLabel(revertTarget.tool_name)}&quot;?</AlertDialogTitle>
            <AlertDialogDescription>
              This restores what existed before your AI made this change. It can&apos;t be undone from here.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={handleRevert}>Revert</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  );
}
