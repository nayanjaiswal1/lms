"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Bot, MoreVertical, History } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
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
import { revokeMcpConnectionAction } from "@/app/(app)/settings/integrations/actions";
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
  const [revokeTarget, setRevokeTarget] = useState<McpConnection | null>(null);

  async function handleRevoke() {
    if (!revokeTarget) return;
    const target = revokeTarget;
    setRevokeTarget(null);
    const result = await revokeMcpConnectionAction(target.id);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success(`Disconnected from ${target.client_name}.`);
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
        <ul className="divide-y divide-border">
          {connections.map((conn) => (
            <li className="flex-between gap-4 py-3" key={conn.id}>
              <div className="min-w-0 flex items-start gap-3">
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
                    onSelect={() => setRevokeTarget(conn)}
                  >
                    Disconnect
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </li>
          ))}
        </ul>
      )}

      <AlertDialog open={revokeTarget !== null} onOpenChange={(open) => !open && setRevokeTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Disconnect {revokeTarget?.client_name}?</AlertDialogTitle>
            <AlertDialogDescription>
              It will immediately lose access to your courses and notes. You can reconnect it later from its own connector settings.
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
