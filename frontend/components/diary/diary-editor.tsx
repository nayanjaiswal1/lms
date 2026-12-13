"use client";

import { History, NotebookPen, SpellCheck, Sparkles } from "lucide-react";
import { useEffect, useRef, useState, useTransition, type ReactNode } from "react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { cn } from "@/lib/utils";
import { applyAnalysisAction, saveDiaryEntryAction } from "@/app/(app)/diary/actions";
import { HIGHLIGHT_KIND_LABEL } from "@/lib/diary/highlight-labels";
import type { DiaryHighlight } from "@/lib/server/entries";
import {
  DiaryAnalyzeReviewPanel,
  resolveAnalyzeHighlights,
  useAnalyzeReview,
} from "@/components/diary/diary-analyze-review";
import {
  DiaryFixEnglishReviewPanel,
  resolveFixEnglishText,
  useFixEnglishReview,
} from "@/components/diary/diary-fix-english-review";

const SAVE_DEBOUNCE_MS = 1500;

const draftKey = (entryId: string) => `diary-draft-${entryId}`;

function writeDraft(entryId: string, value: string) {
  try {
    localStorage.setItem(draftKey(entryId), value);
  } catch {
  }
}

function clearDraft(entryId: string) {
  try {
    localStorage.removeItem(draftKey(entryId));
  } catch {
  }
}

function renderHighlighted(content: string, highlights: DiaryHighlight[]): ReactNode[] {
  const sorted = [...highlights].sort((a, b) => a.start - b.start);
  const nodes: ReactNode[] = [];
  let cursor = 0;
  for (const h of sorted) {
    const start = Math.max(h.start, cursor);
    const end = Math.min(h.end, content.length);
    if (start >= end) continue;
    if (start > cursor) nodes.push(content.slice(cursor, start));
    nodes.push(
      <mark
        className="diary-highlight"
        key={`${start}-${end}`}
        title={HIGHLIGHT_KIND_LABEL[h.kind]}
      >
        {content.slice(start, end)}
      </mark>,
    );
    cursor = end;
  }
  if (cursor < content.length) nodes.push(content.slice(cursor));
  return nodes;
}

function formatEntryHeadline(date: string): string {
  return new Date(`${date}T00:00:00`).toLocaleDateString(undefined, {
    weekday: "long",
    month: "short",
    day: "numeric",
  });
}

interface DiaryEditorProps {
  entryId: string;
  date: string;
  initialContent: string;
  highlights: DiaryHighlight[];
  historyContent: ReactNode;
}

const SAVE_LABELS = { idle: "", saved: "Saved", failed: "Not saved yet, kept on this device" } as const;

export function DiaryEditor({
  entryId,
  date,
  initialContent,
  highlights,
  historyContent,
}: DiaryEditorProps) {
  const [content, setContent] = useState(initialContent);
  const [showHistory, setShowHistory] = useState(false);
  const [isPending, startTransition] = useTransition();
  const [isApplying, startApplying] = useTransition();
  const [isReviewing, startReviewing] = useTransition();
  const [saveState, setSaveState] = useState<keyof typeof SAVE_LABELS>("idle");
  const saveTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const mirrorRef = useRef<HTMLDivElement>(null);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const analyzeReview = useAnalyzeReview();
  const fixEnglishReview = useFixEnglishReview();

  useEffect(() => {
    try {
      const draft = localStorage.getItem(draftKey(entryId));
      if (draft !== null && draft !== initialContent) setContent(draft);
    } catch {
    }
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [date, entryId]);

  function scheduleSave(value: string) {
    if (saveTimer.current) clearTimeout(saveTimer.current);
    saveTimer.current = setTimeout(() => {
      persist(value);
    }, SAVE_DEBOUNCE_MS);
  }

  function persist(value: string) {
    startTransition(async () => {
      const result = await saveDiaryEntryAction(date, value);
      if (result.ok) clearDraft(entryId);
      setSaveState(result.ok ? "saved" : "failed");
    });
  }

  function handleChange(value: string) {
    setContent(value);
    setSaveState("idle");
    writeDraft(entryId, value);
    scheduleSave(value);
  }

  function saveContent(next: string) {
    setContent(next);
    writeDraft(entryId, next);
    if (saveTimer.current) clearTimeout(saveTimer.current);
    persist(next);
  }

  function handleFixEnglish() {
    startReviewing(async () => {
      await fixEnglishReview.open(date, content);
    });
  }

  function handleFixEnglishConfirm() {
    const resolved = resolveFixEnglishText(
      fixEnglishReview.state.segments,
      fixEnglishReview.state.decisions,
    );
    saveContent(resolved);
    fixEnglishReview.close();
  }

  function handleAIReview() {
    startReviewing(async () => {
      await analyzeReview.open(date, content);
    });
  }

  function handleAnalyzeApply() {
    const editedHighlights = resolveAnalyzeHighlights(analyzeReview.state.items);
    if (saveTimer.current) clearTimeout(saveTimer.current);
    startApplying(async () => {
      const saveResult = await saveDiaryEntryAction(date, content);
      if (saveResult.ok) clearDraft(entryId);
      setSaveState(saveResult.ok ? "saved" : "failed");
      await applyAnalysisAction(date, editedHighlights);
      analyzeReview.close();
    });
  }

  const saveLabel = isReviewing ? "Reviewing…" : isApplying ? "Applying…" : isPending ? "Saving…" : SAVE_LABELS[saveState];

  function syncMirrorScroll() {
    if (mirrorRef.current && textareaRef.current) {
      mirrorRef.current.scrollTop = textareaRef.current.scrollTop;
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-border pb-2">
        <h2 className="diary-paper-headline text-2xl font-bold text-foreground sm:text-3xl">
          {showHistory ? "History" : formatEntryHeadline(date)}
        </h2>
        <div className="flex items-center gap-3">
          {!showHistory && (
            <span
              aria-live="polite"
              className={cn(
                "text-xs",
                saveState === "failed" && !isPending ? "text-destructive" : "text-muted-foreground",
                !saveLabel && "invisible",
              )}
            >
              {saveLabel || "Saving…"}
            </span>
          )}
          <Button
            aria-label={showHistory ? "Back to today" : "Show history"}
            aria-pressed={showHistory}
            className={cn("touch-target", showHistory && "bg-accent")}
            size="icon"
            type="button"
            variant="outline"
            onClick={() => setShowHistory((v) => !v)}
          >
            {showHistory ? (
              <NotebookPen aria-hidden className="size-4" />
            ) : (
              <History aria-hidden className="size-4" />
            )}
          </Button>
          {!showHistory && (
            <>
              <Button
                className="gap-2"
                disabled={
                  analyzeReview.state.status !== "closed" ||
                  fixEnglishReview.state.status !== "closed" ||
                  isReviewing ||
                  content.trim() === ""
                }
                type="button"
                variant="outline"
                onClick={handleFixEnglish}
              >
                <SpellCheck aria-hidden className="size-4" />
                Fix English
              </Button>
              <Button
                className="gap-2"
                disabled={
                  analyzeReview.state.status !== "closed" ||
                  fixEnglishReview.state.status !== "closed" ||
                  isReviewing ||
                  content.trim() === ""
                }
                type="button"
                variant="outline"
                onClick={handleAIReview}
              >
                <Sparkles aria-hidden className="size-4" />
                AI
              </Button>
            </>
          )}
        </div>
      </div>

      {showHistory ? (
        historyContent
      ) : fixEnglishReview.state.status !== "closed" ? (
        <DiaryFixEnglishReviewPanel
          state={fixEnglishReview.state}
          onCancel={fixEnglishReview.close}
          onConfirm={handleFixEnglishConfirm}
          onSetAll={fixEnglishReview.setAll}
          onToggle={fixEnglishReview.toggle}
        />
      ) : analyzeReview.state.status !== "closed" ? (
        <DiaryAnalyzeReviewPanel
          state={analyzeReview.state}
          onCancel={analyzeReview.close}
          onConfirm={handleAnalyzeApply}
          onEditMetadata={analyzeReview.editMetadata}
          onEditText={analyzeReview.editText}
          onToggle={analyzeReview.toggle}
        />
      ) : (
        <div className="diary-lined relative min-h-[400px]">
          <div
            aria-hidden
            className="pointer-events-none absolute inset-0 overflow-hidden whitespace-pre-wrap break-words text-base leading-8 text-foreground"
            ref={mirrorRef}
          >
            {renderHighlighted(content, highlights)}
            {content.endsWith("\n") ? " " : null}
          </div>
          <Textarea
            className="diary-write-area relative h-full min-h-[400px] resize-none border-none bg-transparent p-0 text-base leading-8 text-transparent caret-foreground shadow-none focus-visible:ring-0"
            placeholder="Write today's entry…"
            ref={textareaRef}
            value={content}
            onChange={(e) => handleChange(e.target.value)}
            onScroll={syncMirrorScroll}
          />
        </div>
      )}
    </div>
  );
}
