"use client";

import { AlignLeft, ChevronDown, ChevronRight } from "lucide-react";
import {
  Fragment,
  useEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { commentBlocks } from "@/lib/algo-visualizer/core/comment-blocks";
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
  /** While true (a finished run, code unedited) comment blocks fold into accordion rows. */
  foldComments?: boolean;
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
  foldComments = false,
  currentLine,
  visitedLines,
  language,
  onChange,
}: CodeViewProps) {
  const lines = code.split("\n");
  const activeRef = useRef<HTMLDivElement>(null);
  const [editing, setEditing] = useState(false);
  const [opened, setOpened] = useState<ReadonlySet<number>>(new Set());
  const folded = foldComments && !editing;
  const blocks = folded ? commentBlocks(lines, language) : [];

  // A new run folds everything again. Adjusted during render, so no frame shows the stale state.
  const [wasFolding, setWasFolding] = useState(foldComments);
  if (wasFolding !== foldComments) {
    setWasFolding(foldComments);
    if (foldComments) {
      setEditing(false);
      setOpened(new Set());
    }
  }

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
        <div className="relative min-h-full w-max min-w-full">
          {lines.map((line, i) => {
            const lineNo = i + 1;
            const block = blocks.find(
              (bl) => lineNo >= bl.start && lineNo <= bl.end,
            );
            const isOpen = block ? opened.has(block.start) : false;
            if (block && !isOpen && lineNo > block.start) return null;
            const isCurrent = lineNo === currentLine;
            const isVisited = !isCurrent && visitedLines.has(lineNo);
            const tokens = tokenizeLine(line, language);
            const count = block ? block.end - block.start + 1 : 0;
            return (
              <Fragment key={lineNo}>
                {block && lineNo === block.start && (
                  <button
                    aria-expanded={isOpen}
                    className="flex w-full cursor-pointer items-center gap-3 border-l-2 border-transparent px-3 py-0.5 text-left text-muted-foreground hover:bg-muted/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    type="button"
                    onClick={() =>
                      setOpened((prev) => {
                        const next = new Set(prev);
                        if (!next.delete(block.start)) next.add(block.start);
                        return next;
                      })
                    }
                  >
                    <span className="w-8 shrink-0 text-right text-muted-foreground/60">
                      {lineNo}
                    </span>
                    {isOpen ? (
                      <ChevronDown aria-hidden className="h-3.5 w-3.5" />
                    ) : (
                      <ChevronRight aria-hidden className="h-3.5 w-3.5" />
                    )}
                    <span className="text-xs italic">
                      {count} comment {count === 1 ? "line" : "lines"}
                    </span>
                  </button>
                )}
                {(!block || isOpen) && (
                  <div
                    className={cn(
                      "flex gap-3 whitespace-pre border-l-2 border-transparent px-3 py-0.5",
                      isCurrent && "border-l-primary bg-primary/10",
                      isVisited && "opacity-60",
                    )}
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
                )}
              </Fragment>
            );
          })}
          {folded ? (
            <button
              aria-label={`Edit ${FILE_NAME[language]}`}
              className="absolute inset-0 cursor-text opacity-0"
              type="button"
              onClick={() => setEditing(true)}
            />
          ) : (
            <div className="absolute inset-0 flex gap-3 border-l-2 border-transparent px-3">
              <span aria-hidden className="w-8 shrink-0" />
              <Textarea
                aria-label={`Edit ${FILE_NAME[language]}`}
                autoCapitalize="off"
                autoCorrect="off"
                className="editor-surface h-full min-h-0 flex-1 resize-none overflow-hidden whitespace-pre rounded-none border-0 bg-transparent p-0 font-mono text-sm leading-6 text-transparent caret-foreground focus-visible:ring-0"
                spellCheck={false}
                value={code}
                wrap="off"
                onChange={(e) => onChange(e.target.value)}
                onKeyDown={handleKeyDown}
              />
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
