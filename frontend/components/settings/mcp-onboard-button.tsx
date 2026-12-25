"use client";

import { toast } from "sonner";
import { ClaudeIcon, CodexIcon, CursorIcon, OpenAIIcon } from "@/components/shared/ai-tool-icons";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import { useBranding } from "@/lib/branding-context";
import { buildSetupPrompt } from "@/lib/settings/mcp-setup-prompt";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

interface McpOnboardButtonProps {
  className?: string;
}

export function McpOnboardButton({ className }: McpOnboardButtonProps) {
  const { t } = useI18n();
  const brand = useBranding();

  async function copySetupPrompt() {
    await navigator.clipboard.writeText(buildSetupPrompt(window.location.origin, brand.name));
    toast.success(t("Setup prompt copied. Paste it into your AI tool."));
  }

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Button className={cn("gap-2 rounded-full", className)} size="sm" variant="outline" onClick={copySetupPrompt}>
          {t("Onboard your AI tool to {name}", { name: brand.name })}
          <span aria-hidden className="flex items-center gap-1.5">
            <ClaudeIcon className="h-3.5 w-3.5" />
            <OpenAIIcon className="h-3.5 w-3.5" />
            <CodexIcon className="h-3.5 w-3.5" />
            <CursorIcon className="h-3.5 w-3.5" />
          </span>
        </Button>
      </TooltipTrigger>
      <TooltipContent>{t("Copies a setup prompt for your AI coding tool")}</TooltipContent>
    </Tooltip>
  );
}
