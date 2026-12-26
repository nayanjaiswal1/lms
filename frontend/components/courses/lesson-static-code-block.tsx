"use client";

import type { ReactNode } from "react";
import { Copy } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";

interface LessonStaticCodeBlockProps {
  language: string;
  code: string;
  languageSwitcher?: ReactNode;
}

export function LessonStaticCodeBlock({ language, code, languageSwitcher }: LessonStaticCodeBlockProps) {
  async function copyCode() {
    await navigator.clipboard.writeText(code);
    toast.success("Code copied to clipboard.");
  }

  const copyButton = (
    <Button
      aria-label="Copy code"
      className="touch-target text-code-muted hover:bg-code-foreground/10 hover:text-code-foreground"
      size="icon"
      variant="ghost"
      onClick={copyCode}
    >
      <Copy aria-hidden className="h-3.5 w-3.5" />
    </Button>
  );

  return (
    <div className="overflow-hidden rounded-lg border border-border bg-code text-code-foreground">
      <div className="flex items-center gap-2 border-b border-code-foreground/10 px-3 py-1.5">
        {languageSwitcher ?? <span className="text-xs font-semibold text-code-muted">{language || "Code"}</span>}
        <div className="ms-auto">{copyButton}</div>
      </div>
      <pre className="overflow-x-auto rounded-none bg-transparent p-4 text-sm">
        <code>{code}</code>
      </pre>
    </div>
  );
}
