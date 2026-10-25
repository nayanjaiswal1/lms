"use client";

import { toast } from "sonner";
import { Copy, Download } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { buildSkillMarkdown } from "@/lib/paths/skill-template";

interface UseWithAiProps {
  name: string;
  slug: string;
  kind: "list" | "roadmap";
  /** Site origin, e.g. https://mindforge.example. */
  origin: string;
}

/** Collapsed block: the sign-in-free MCP URL to paste into an AI assistant, and a downloadable SKILL.md. */
export function UseWithAi({ name, slug, kind, origin }: UseWithAiProps) {
  const publicMcpUrl = `${origin}/mcp/public`;

  async function copyUrl() {
    await navigator.clipboard.writeText(publicMcpUrl);
    toast.success("MCP URL copied.");
  }

  function exportSkill() {
    const md = buildSkillMarkdown({ name, slug, kind, pageUrl: `${origin}/paths/${slug}`, publicMcpUrl, mcpUrl: `${origin}/mcp` });
    const url = URL.createObjectURL(new Blob([md], { type: "text/markdown" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = "SKILL.md";
    a.click();
    URL.revokeObjectURL(url);
  }

  return (
    <details className="text-sm">
      <summary className="cursor-pointer font-medium">Use with your AI</summary>
      <div className="mt-2 flex flex-col gap-3">
        <p className="text-muted-foreground">
          Add this as an MCP server in your AI assistant. No sign-in is needed; it can read this path and its stats.
        </p>
        <div className="flex gap-2">
          <Input readOnly aria-label="Public MCP URL" className="font-mono text-xs" value={publicMcpUrl} />
          <Button aria-label="Copy MCP URL" size="icon" type="button" variant="outline" onClick={copyUrl}>
            <Copy aria-hidden className="h-4 w-4" />
          </Button>
        </div>
        <div>
          <Button size="sm" type="button" variant="outline" onClick={exportSkill}>
            <Download aria-hidden className="h-4 w-4" />
            Export skill
          </Button>
        </div>
      </div>
    </details>
  );
}
