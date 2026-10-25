"use client";

import type { ReactNode } from "react";
import { NotebookPen, Star } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { RevisionChip } from "@/components/paths/revision-chip";
import { PathNoteEditor } from "@/components/paths/path-note-editor";
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { cn } from "@/lib/utils";
import type { PathItem } from "@/lib/server/paths";

const EMPTY_DOC = { type: "doc", content: [{ type: "paragraph" }] };

/**
 * Wraps one roadmap module's content with its progress checkbox and star / notes / revision controls: the same save
 * queue and panels the path rows use.
 */
export function RoadmapModuleControls({ item, children }: { item: PathItem; children: ReactNode }) {
  const queue = useProgressQueue();
  const done = item.status === "done";
  const hasNotes = Array.isArray(item.notes?.content) && item.notes.content.length > 0;

  return (
    <>
      <Checkbox
        aria-label={done ? `Mark "${item.title}" incomplete` : `Mark "${item.title}" complete`}
        checked={done}
        className="touch-target"
        onCheckedChange={(checked) =>
          queue.enqueue(item.topic_tag, { type: "status", status: checked === true ? "done" : "todo" })
        }
      />
      {children}
      <div className="ml-auto flex shrink-0 items-center gap-1">
        <RevisionChip item={item} />
        <Button
          aria-label={item.is_starred ? "Unstar" : "Star"}
          aria-pressed={item.is_starred}
          className={cn("touch-target text-muted-foreground hover:text-primary", item.is_starred && "text-primary")}
          type="button"
          variant="unstyled"
          onClick={() => queue.enqueue(item.topic_tag, { type: "starred", starred: !item.is_starred })}
        >
          <Star aria-hidden className={cn("h-4 w-4", item.is_starred && "fill-current")} />
        </Button>
        <Popover>
          <PopoverTrigger asChild>
            <Button
              aria-label={`Notes for ${item.title}`}
              className={cn("touch-target text-muted-foreground hover:text-foreground", hasNotes && "text-primary")}
              type="button"
              variant="unstyled"
            >
              <NotebookPen aria-hidden className="h-4 w-4" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" className="w-80">
            <PathNoteEditor editable initialContent={hasNotes ? item.notes : EMPTY_DOC} topicTag={item.topic_tag} />
          </PopoverContent>
        </Popover>
      </div>
    </>
  );
}
