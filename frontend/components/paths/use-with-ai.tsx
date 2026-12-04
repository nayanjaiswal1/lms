"use client";

import { toast } from "sonner";
import { Copy, Download, Sparkles } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { buildSkillMarkdown } from "@/lib/paths/skill-template";

interface UseWithAiProps {
  name: string;
  slug: string;
  generated: boolean;
  /** Site origin, e.g. https://mindforge.example. */
  origin: string;
}

/** Popover button: the sign-in-free MCP URL to paste into an AI assistant, and a downloadable SKILL.md. */
export function UseWithAi({ name, slug, generated, origin }: UseWithAiProps) {
  const publicMcpUrl = `${origin}/mcp/public`;

  async function copyUrl() {
    await navigator.clipboard.writeText(publicMcpUrl);
    toast.success("MCP URL copied.");
  }

  function exportSkill() {
    const md = buildSkillMarkdown({ name, slug, generated, pageUrl: `${origin}/paths/${slug}`, publicMcpUrl, mcpUrl: `${origin}/mcp` });
    const url = URL.createObjectURL(new Blob([md], { type: "text/markdown" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = "SKILL.md";
    a.click();
    URL.revokeObjectURL(url);
  }

  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button size="sm" type="button" variant="outline">
          <Sparkles aria-hidden className="h-4 w-4 text-ai" />
          Use with your AI
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" onOpenAutoFocus={(e) => e.preventDefault()} className="flex w-80 flex-col gap-4 p-5 text-sm">
        <p className="text-muted-foreground">
          Add this as an MCP server in your AI assistant. No sign-in is needed; it can read this path and its stats.
        </p>
        <Input readOnly aria-label="Public MCP URL" className="font-mono text-xs" value={publicMcpUrl} />
        <div className="flex flex-wrap gap-2">
          <Button size="sm" type="button" variant="outline" onClick={copyUrl}>
            <Copy aria-hidden className="h-4 w-4" />
            Copy URL
          </Button>
          <Button size="sm" type="button" variant="outline" onClick={exportSkill}>
            <Download aria-hidden className="h-4 w-4" />
            Export skill
          </Button>
        </div>
      </PopoverContent>
    </Popover>
  );
}
