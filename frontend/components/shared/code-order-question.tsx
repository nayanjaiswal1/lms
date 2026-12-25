"use client";

import * as React from "react";
import { ArrowDown, ArrowUp, GripVertical } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PromptRenderer } from "@/components/shared/prompt-renderer";
import { moveBlock, orderedBlocks, type CodeBlock } from "@/lib/assessments/code-order";
import { cn } from "@/lib/utils";

interface CodeOrderQuestionProps {
  prompt: string;
  blocks: CodeBlock[];
  order: string[];
  onChange: (order: string[]) => void;
}

export function CodeOrderQuestion({ prompt, blocks, order, onChange }: CodeOrderQuestionProps) {
  const [dragging, setDragging] = React.useState<number | null>(null);
  const [announcement, setAnnouncement] = React.useState("");
  const rows = orderedBlocks(blocks, order);
  const ids = rows.map((b) => b.id);

  const move = (from: number, to: number) => {
    const next = moveBlock(ids, from, to);
    if (next === ids) return;
    onChange(next);
    setAnnouncement(`Line moved to position ${to + 1} of ${ids.length}.`);
  };

  return (
    <div className="flex flex-col gap-6">
      <PromptRenderer text={prompt} />
      <p className="text-xs text-muted-foreground">Drag the lines into order, or use the arrow buttons.</p>
      <ol className="flex flex-col gap-2">
        {rows.map((block, i) => (
          <li
            className={cn(
              "flex items-center gap-2 rounded-md border border-border bg-card p-2",
              dragging === i && "border-primary opacity-60",
            )}
            draggable
            key={block.id}
            onDragEnd={() => setDragging(null)}
            onDragOver={(e) => e.preventDefault()}
            onDragStart={(e) => {
              e.dataTransfer.effectAllowed = "move";
              e.dataTransfer.setData("text/plain", block.id);
              setDragging(i);
            }}
            onDrop={(e) => {
              e.preventDefault();
              if (dragging !== null) move(dragging, i);
              setDragging(null);
            }}
          >
            <GripVertical aria-hidden className="hidden h-4 w-4 shrink-0 cursor-grab text-muted-foreground sm:block" />
            <pre className="min-w-0 flex-1 overflow-x-auto font-mono text-sm">{block.text}</pre>
            <Button
              aria-label={`Move line ${i + 1} up`}
              disabled={i === 0}
              size="icon"
              type="button"
              variant="ghost"
              onClick={() => move(i, i - 1)}
            >
              <ArrowUp aria-hidden />
            </Button>
            <Button
              aria-label={`Move line ${i + 1} down`}
              disabled={i === rows.length - 1}
              size="icon"
              type="button"
              variant="ghost"
              onClick={() => move(i, i + 1)}
            >
              <ArrowDown aria-hidden />
            </Button>
          </li>
        ))}
      </ol>
      <p aria-live="polite" className="sr-only">{announcement}</p>
    </div>
  );
}
