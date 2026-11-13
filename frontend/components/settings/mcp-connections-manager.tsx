"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Bot, MoreVertical, History } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Checkbox } from "@/components/ui/checkbox";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { revokeMcpConnectionsAction } from "@/app/(app)/settings/integrations/actions";
import { formatOptionalDate } from "@/components/settings/format-optional-date";
import { McpOnboardButton } from "@/components/settings/mcp-onboard-button";
import { useBranding } from "@/lib/branding-context";
import ROUTES from "@/lib/routes";

export interface McpConnection {
  id: string;
  client_id: string;
  client_name: string;
  scopes: string[];
  status: string;
  last_used_at: string | null;
  created_at: string;
}

interface McpConnectionsManagerProps {
  connections: McpConnection[];
}

export function McpConnectionsManager({ connections }: McpConnectionsManagerProps) {
  const brand = useBranding();
  // Connections queued for the confirm dialog: one (row menu) or the checked set (bulk bar).
  const [revokeTargets, setRevokeTargets] = useState<McpConnection[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());

  // Drop ids that no longer exist (revoked, or the list refreshed) so the count never goes stale.
  const liveSelected = connections.filter((c) => selected.has(c.id));
  const allSelected = connections.length > 0 && liveSelected.length === connections.length;

  function toggle(id: string, on: boolean) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });
  }

  async function handleRevoke() {
    const targets = revokeTargets;
    if (targets.length === 0) return;
    setRevokeTargets([]);
    const result = await revokeMcpConnectionsAction(targets.map((c) => c.id));
    if (result.error) {
      toast.error(result.error);
      return;
    }
    setSelected(new Set());
    toast.success(
      targets.length === 1 ? `Disconnected from ${targets[0].client_name}.` : `Disconnected ${targets.length} connections.`,
    );
  }

  return (
    <section aria-labelledby="mcp-connections-heading" className="card-base p-6 space-y-5">
      <div>
        <h2 className="text-lg font-semibold text-foreground" id="mcp-connections-heading">
          Connect your own Claude or ChatGPT
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Add {brand.name} as a connector in your own Claude or ChatGPT account. It can read your
          enrolled courses and lesson content, save notes and log what you understood, and — if
          you allow it — view, create, update, and delete events on your calendar, all with your
          approval below.
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <McpOnboardButton className="w-full sm:w-auto" />
        <Button asChild className="sm:ml-auto" size="sm" variant="outline">
          <Link href={ROUTES.SETTINGS_INTEGRATIONS_ACTIVITY}>
            <History aria-hidden className="mr-1.5 h-3.5 w-3.5" />
            Activity log
          </Link>
        </Button>
      </div>

      {connections.length === 0 ? (
        <p className="text-sm text-muted-foreground empty-state py-6">
          No connections yet.
        </p>
      ) : (
        <div className="space-y-2">
        <div className="flex flex-wrap items-center gap-3 text-sm">
          <label className="flex items-center gap-2 text-muted-foreground">
            <Checkbox
              aria-label="Select all connections"
              checked={allSelected}
              onCheckedChange={(on) => setSelected(on === true ? new Set(connections.map((c) => c.id)) : new Set())}
            />
            Select all
          </label>
          {liveSelected.length > 0 && (
            <Button
              className="ml-auto"
              onClick={() => setRevokeTargets(liveSelected)}
              size="sm"
              variant="destructive"
            >
              Disconnect {liveSelected.length} selected
            </Button>
          )}
        </div>
        <ul className="divide-y divide-border">
          {connections.map((conn) => (
            <li className="flex-between gap-4 py-3" key={conn.id}>
              <div className="min-w-0 flex items-start gap-3">
                <Checkbox
                  aria-label={`Select ${conn.client_name}`}
                  checked={selected.has(conn.id)}
                  className="mt-2"
                  onCheckedChange={(on) => toggle(conn.id, on === true)}
                />
                <Bot aria-hidden className="mt-1 h-8 w-8 flex-shrink-0 text-ai" />
                <div className="min-w-0">
                  <p className="text-sm font-medium text-foreground truncate">{conn.client_name}</p>
                  <p className="text-xs text-muted-foreground">
                    Connected {formatOptionalDate(conn.created_at)} · Last used {formatOptionalDate(conn.last_used_at)}
                  </p>
                  <div className="mt-1 flex flex-wrap gap-1">
                    {conn.scopes.map((scope) => (
                      <Badge key={scope} variant="secondary">{scope}</Badge>
                    ))}
                  </div>
                </div>
              </div>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button aria-label={`Manage ${conn.client_name}`} className="touch-target" size="icon" variant="ghost">
                    <MoreVertical aria-hidden className="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    className="text-destructive focus:text-destructive"
                    onSelect={() => setRevokeTargets([conn])}
                  >
                    Disconnect
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </li>
          ))}
        </ul>
        </div>
      )}

      <AlertDialog open={revokeTargets.length > 0} onOpenChange={(open) => !open && setRevokeTargets([])}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {revokeTargets.length === 1 ? `Disconnect ${revokeTargets[0].client_name}?` : `Disconnect ${revokeTargets.length} connections?`}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {revokeTargets.length === 1 ? "It" : "They"} will immediately lose access to your courses and notes. You can reconnect later from the connector settings.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={handleRevoke}
            >
              Disconnect
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  );
}
