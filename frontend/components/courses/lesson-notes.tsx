"use client";

import { useState, useTransition } from "react";
import { useQueryState } from "nuqs";
import { toast } from "sonner";
import { NotebookPen, Loader2, CheckCircle2, Trash2 } from "lucide-react";
import { deleteLessonNoteAction, saveLessonNoteAction } from "@/lib/courses/actions";
import { LessonFloatingPanel } from "@/components/shared/lesson-floating-panel";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import { cn } from "@/lib/utils";

interface LessonNotesProps {
  moduleId: string;
  initialContent: string | null;
  className?: string;
}

export function LessonNotes({ moduleId, initialContent, className }: LessonNotesProps) {
  const [content, setContent] = useState(initialContent ?? "");
  const [saved, setSaved] = useState(Boolean(initialContent));
  const [isPending, startTransition] = useTransition();
  const [lessonPanel, setLessonPanel] = useQueryState("lessonPanel");

  function save() {
    const trimmed = content.trim();
    if (!trimmed) {
      toast.error("Write something before saving.");
      return;
    }
    startTransition(async () => {
      const result = await saveLessonNoteAction({ moduleID: moduleId, content: trimmed });
      if (result.ok) {
        setSaved(true);
        toast.success("Note saved.");
      } else {
        toast.error(result.error ?? "Couldn't save your note — try again.");
      }
    });
  }

  function remove() {
    const previous = content.trim();
    startTransition(async () => {
      const result = await deleteLessonNoteAction(moduleId);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't delete your note — try again.");
        return;
      }
      setContent("");
      setSaved(false);
      toast.success("Note deleted.", {
        action: {
          label: "Undo",
          onClick: () =>
            void saveLessonNoteAction({ moduleID: moduleId, content: previous }).then((res) => {
              if (!res.ok) {
                toast.error(res.error ?? "Couldn't restore your note.");
                return;
              }
              setContent(previous);
              setSaved(true);
            }),
        },
      });
    });
  }

  return (
    <>
      <Tooltip>
        <TooltipTrigger asChild>
          <Button
            aria-label="My notes"
            className={cn("touch-target", className)}
            size="icon"
            variant="secondary"
            onClick={() => setLessonPanel("notes")}
          >
            <NotebookPen aria-hidden className="h-4 w-4" />
          </Button>
        </TooltipTrigger>
        <TooltipContent>My notes</TooltipContent>
      </Tooltip>

      {lessonPanel === "notes" && (
        <LessonFloatingPanel
          ariaLabel="My notes"
          icon={<NotebookPen aria-hidden className="size-4 text-muted-foreground" />}
          title="My notes"
          onClose={() => setLessonPanel(null)}
        >
          <div className="min-h-0 flex-1 overflow-y-auto flex flex-col gap-3 p-4">
            <Textarea
              className="min-h-40 flex-1"
              placeholder="Write anything you want to remember about this lesson..."
              value={content}
              onChange={(e) => {
                setContent(e.target.value);
                setSaved(false);
              }}
            />
            <div className="flex items-center justify-end gap-2">
            {(saved || content.trim() !== "") && (
              <Button disabled={isPending} size="sm" variant="ghost" onClick={remove}>
                <Trash2 aria-hidden className="mr-1 h-3.5 w-3.5" />
                Delete note
              </Button>
            )}
            <Button className="w-fit" disabled={isPending || !content.trim()} size="sm" onClick={save}>
              {isPending ? (
                <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" />
              ) : saved ? (
                <>
                  <CheckCircle2 aria-hidden className="mr-1 h-3.5 w-3.5" />
                  Saved — edit anytime
                </>
              ) : (
                "Save note"
              )}
            </Button>
            </div>
          </div>
        </LessonFloatingPanel>
      )}
    </>
  );
}
