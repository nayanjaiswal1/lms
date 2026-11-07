"use client";

import { AlignLeft } from "lucide-react";
import { useEffect, useRef, type KeyboardEvent, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { applyEditKey } from "@/lib/algo-visualizer/core/editor-keys";
import { formatCode } from "@/lib/algo-visualizer/core/format-code";
import { tokenizeLine, type TokenClass } from "@/lib/algo-visualizer/highlight";
import type { LanguageId } from "@/lib/algo-visualizer/core/types";
import { cn } from "@/lib/utils";

interface CodeViewProps {
  code: string;
  currentLine: number | null;
  visitedLines: Set<number>;
  language: LanguageId;
  onChange: (code: string) => void;
  toolbar?: ReactNode;
}

const FILE_NAME: Record<LanguageId, string> = {
  python: "main.py",
  javascript: "main.js",
};

const TOKEN_CLASS: Record<TokenClass, string> = {
  keyword: "text-habit-violet",
  string: "text-habit-green",
  number: "text-habit-orange",
  comment: "italic text-muted-foreground",
  call: "text-habit-blue",
  plain: "text-foreground",
};

// Highlighted rows are the visible code; a transparent textarea laid exactly over them takes the typing.
export function CodeView({
  code,
  toolbar,
  currentLine,
  visitedLines,
  language,
  onChange,
}: CodeViewProps) {
  const lines = code.split("\n");
  const activeRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    activeRef.current?.scrollIntoView({ block: "nearest" });
  }, [currentLine]);

  // Editor shortcuts (Tab / Shift+Tab / Enter / Ctrl+/) stay inside the block instead of moving focus.
  function handleKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    const field = e.currentTarget;
    const next = applyEditKey(
      { key: e.key, shift: e.shiftKey, mod: e.ctrlKey || e.metaKey },
      {
        value: field.value,
        start: field.selectionStart,
        end: field.selectionEnd,
      },
      language,
    );
    if (!next) return;
    e.preventDefault();
    onChange(next.value);
    requestAnimationFrame(() => field.setSelectionRange(next.start, next.end));
  }

  return (
    <div className="flex h-full flex-col overflow-hidden rounded-lg border border-border bg-card font-mono text-sm">
      <div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-border bg-muted/40 px-3 py-2">
        <span aria-hidden className="h-2.5 w-2.5 rounded-full bg-destructive" />
        <span aria-hidden className="h-2.5 w-2.5 rounded-full bg-warning" />
        <span aria-hidden className="h-2.5 w-2.5 rounded-full bg-success" />
        <span className="ml-2 truncate text-xs text-muted-foreground">
          {FILE_NAME[language]}
        </span>
        <div className="ml-auto flex flex-wrap items-center gap-2">
          {toolbar}
          <Button
            className="h-7 px-2 text-xs"
            size="sm"
            variant="ghost"
            onClick={() => onChange(formatCode(code, language))}
          >
            <AlignLeft aria-hidden className="h-3.5 w-3.5" /> Format
          </Button>
        </div>
      </div>
      <div className="flex-1 overflow-auto">
        <div className="relative min-w-max">
          {lines.map((line, i) => {
            const lineNo = i + 1;
            const isCurrent = lineNo === currentLine;
            const isVisited = !isCurrent && visitedLines.has(lineNo);
            const tokens = tokenizeLine(line, language);
            return (
              <div
                className={cn(
                  "flex gap-3 whitespace-pre border-l-2 border-transparent px-3 py-0.5",
                  isCurrent && "border-l-primary bg-primary/10",
                  isVisited && "opacity-60",
                )}
                key={lineNo}
                ref={isCurrent ? activeRef : undefined}
              >
                <span className="w-8 shrink-0 select-none text-right text-muted-foreground/60">
                  {lineNo}
                </span>
                <span>
                  {line
                    ? tokens.map((tok, ti) => (
                        <span className={TOKEN_CLASS[tok.cls]} key={ti}>
                          {tok.text}
                        </span>
                      ))
                    : " "}
                </span>
              </div>
            );
          })}
          <div className="absolute inset-0 flex gap-3 border-l-2 border-transparent px-3">
            <span aria-hidden className="w-8 shrink-0" />
            <Textarea
              aria-label={`Edit ${FILE_NAME[language]}`}
              autoCapitalize="off"
              autoCorrect="off"
              className="h-full min-h-0 flex-1 resize-none overflow-hidden whitespace-pre rounded-none border-0 bg-transparent p-0 font-mono text-sm leading-6 text-transparent caret-foreground focus-visible:ring-0"
              spellCheck={false}
              value={code}
              wrap="off"
              onChange={(e) => onChange(e.target.value)}
              onKeyDown={handleKeyDown}
            />
          </div>
        </div>
      </div>
    </div>
  );
}
