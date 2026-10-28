"use client";

import { useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Bot, ClipboardList, Code, Copy, MoreVertical, History, Sparkles, Terminal } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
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
import { AGENT_SETUP_PATH, SETUP_PROMPT_PREFIX, SETUP_PROMPT_SUFFIX } from "@/lib/settings/mcp-setup-prompt";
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
  connectorUrl: string;
}

export function McpConnectionsManager({ connections, connectorUrl }: McpConnectionsManagerProps) {
  const [revokeTarget, setRevokeTarget] = useState<McpConnection | null>(null);

  async function copyConnectorUrl() {
    await navigator.clipboard.writeText(connectorUrl);
    toast.success("Connector URL copied.");
  }

  // No client lets a pasted message silently add a connector: granting account
  // access stays a manual consent step. So the user pastes one line into their
  // AI coding tool, which fetches the full instructions from /agent-setup.md,
  // registers the server itself and hands the OAuth approval back to the user.
  async function copySetupPrompt() {
    await navigator.clipboard.writeText(`${SETUP_PROMPT_PREFIX} ${window.location.origin}${AGENT_SETUP_PATH} ${SETUP_PROMPT_SUFFIX}`);
    toast.success("Setup prompt copied. Paste it into your AI tool.");
  }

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
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-lg font-semibold text-foreground" id="mcp-connections-heading">
            Connect your own Claude or ChatGPT
          </h2>
          <p className="mt-1 text-sm text-muted-foreground">
            Add MindForge as a connector in your own Claude or ChatGPT account. It can read your
            enrolled courses and lesson content, save notes and log what you understood, and — if
            you allow it — view, create, update, and delete events on your calendar, all with your
            approval below.
          </p>
        </div>
        <Button asChild size="sm" variant="outline">
          <Link href={ROUTES.SETTINGS_INTEGRATIONS_ACTIVITY}>
            <History aria-hidden className="mr-1.5 h-3.5 w-3.5" />
            Activity log
          </Link>
        </Button>
      </div>

      <div className="ai-surface rounded-lg p-4 space-y-2">
        <p className="text-xs font-semibold text-ai">Connector URL</p>
        <div className="flex items-center gap-2">
          <code className="flex-1 truncate rounded-md bg-background px-3 py-2 text-xs">{connectorUrl}</code>
          <Button aria-label="Copy connector URL" className="touch-target" size="icon" variant="outline" onClick={copyConnectorUrl}>
            <Copy aria-hidden className="h-4 w-4" />
          </Button>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Tooltip>
            <TooltipTrigger asChild>
              <Button className="w-full gap-2 rounded-full sm:w-auto" size="sm" variant="outline" onClick={copySetupPrompt}>
                Onboard your AI tool to MindForge
                <span aria-hidden className="flex items-center gap-1.5 text-ai">
                  <Sparkles className="h-3.5 w-3.5" />
                  <Terminal className="h-3.5 w-3.5" />
                  <Code className="h-3.5 w-3.5" />
                </span>
              </Button>
            </TooltipTrigger>
            <TooltipContent>Copies a setup prompt for your AI coding tool</TooltipContent>
          </Tooltip>
          <Popover>
            <PopoverTrigger asChild>
              <Button className="w-full sm:w-auto" size="sm" variant="ghost">
                <ClipboardList aria-hidden className="mr-2 h-3.5 w-3.5" />
                Manual steps
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-80 text-xs text-muted-foreground">
              Paste the connector URL into your client&apos;s connector settings (e.g. Claude.ai → Settings → Connectors → Add custom connector). You&apos;ll be asked to sign in and approve access here before it can connect.
            </PopoverContent>
          </Popover>
        </div>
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
