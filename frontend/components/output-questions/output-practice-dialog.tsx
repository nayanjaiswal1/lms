"use client";

import { Terminal } from "lucide-react";
import { parseAsBoolean, useQueryState } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { OutputQuestionsBoard } from "@/components/output-questions/output-questions-board";
import type { OutputQuestion } from "@/lib/output-questions/grade";

interface OutputPracticeDialogProps {
  courseTitle: string;
  courseSlug: string;
  questions: OutputQuestion[];
}

export function OutputPracticeDialog({ courseTitle, courseSlug, questions }: OutputPracticeDialogProps) {
  const [open, setOpen] = useQueryState("practice", parseAsBoolean.withDefault(false));

  return (
    <div className="card-base mb-4 flex flex-wrap items-center justify-between gap-3 p-5">
      <div className="space-y-1">
        <h2 className="section-title">Predict the output</h2>
        <p className="font-mono text-xs text-muted-foreground">{questions.length} snippets · type what it prints, check all at once</p>
      </div>
      <Dialog open={open} onOpenChange={(next) => void setOpen(next || null)}>
        <DialogTrigger asChild>
          <Button size="sm">
            <Terminal aria-hidden className="h-4 w-4" />
            Practice
          </Button>
        </DialogTrigger>
        <DialogContent className="modal-responsive flex flex-col gap-0 p-0 sm:max-w-3xl">
          <DialogHeader className="border-b border-border px-5 py-4">
            <DialogTitle>Predict the output</DialogTitle>
            <DialogDescription>{courseTitle}: read each snippet, type exactly what it prints, then check.</DialogDescription>
          </DialogHeader>
          <div className="focus-inset min-h-0 flex-1 overflow-y-auto px-5 pb-5">
            <OutputQuestionsBoard courseSlug={courseSlug} courseTitle={courseTitle} questions={questions} />
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
