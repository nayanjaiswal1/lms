"use client";

import { toast } from "sonner";
import { ClaudeIcon, CodexIcon, CursorIcon, OpenAIIcon } from "@/components/shared/ai-tool-icons";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useBranding } from "@/lib/branding-context";
import { buildSetupPrompt } from "@/lib/settings/mcp-setup-prompt";
import { cn } from "@/lib/utils";

interface McpOnboardButtonProps {
  className?: string;
}

// No client lets a pasted message silently add a connector: granting account
// access stays a manual consent step. So the user pastes one line into their
// AI coding tool, which fetches the full instructions from /agent-setup.md,
// registers the server itself and hands the OAuth approval back to the user.
export function McpOnboardButton({ className }: McpOnboardButtonProps) {
  const brand = useBranding();

  async function copySetupPrompt() {
    await navigator.clipboard.writeText(buildSetupPrompt(window.location.origin, brand.name));
    toast.success("Setup prompt copied. Paste it into your AI tool.");
  }

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Button className={cn("gap-2 rounded-full", className)} size="sm" variant="outline" onClick={copySetupPrompt}>
          Onboard your AI tool to {brand.name}
          <span aria-hidden className="flex items-center gap-1.5">
            <ClaudeIcon className="h-3.5 w-3.5" />
            <OpenAIIcon className="h-3.5 w-3.5" />
            <CodexIcon className="h-3.5 w-3.5" />
            <CursorIcon className="h-3.5 w-3.5" />
          </span>
        </Button>
      </TooltipTrigger>
      <TooltipContent>Copies a setup prompt for your AI coding tool</TooltipContent>
    </Tooltip>
  );
}
