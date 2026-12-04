"use client";

import { ArrowDown, ArrowUp, Trash2 } from "lucide-react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { MAX_BODY, MAX_TITLE, SECTION_KINDS, type NotebookView, type SectionFields } from "@/lib/learning/notebook";
import type { SectionView } from "@/lib/server/concepts";

interface SectionBlockProps {
  section: SectionView;
  view: NotebookView;
  first: boolean;
  last: boolean;
  onField: (field: keyof SectionFields, value: string) => void;
  onMove: (by: -1 | 1) => void;
  onDelete: () => void;
}

const kindLabel = (kind: string) => SECTION_KINDS.find((k) => k.value === kind)?.label ?? kind;

/** One block of the concept page: read as text, or edited in place. */
export function SectionBlock({ section, view, first, last, onField, onMove, onDelete }: SectionBlockProps) {
  if (view === "read") {
    return (
      <article className="flex flex-col gap-1.5">
        <div className="flex items-center gap-2">
          <Badge variant="outline">{kindLabel(section.kind)}</Badge>
          <h3 className="min-w-0 truncate font-semibold">{section.title}</h3>
        </div>
        <p className="prose-content whitespace-pre-wrap break-words">{section.body}</p>
      </article>
    );
  }
  // The server needs both title and text, so an emptied box is not sent.
  const text = (field: "title" | "body", value: string) => {
    if (value.trim()) onField(field, value.trim());
  };
  return (
    <article className="card-base flex flex-col gap-2 p-4">
      <div className="flex flex-wrap items-center gap-2">
        <Select onValueChange={(v) => onField("kind", v)} value={section.kind}>
          <SelectTrigger aria-label="Kind" className="w-36">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {SECTION_KINDS.map((k) => (
              <SelectItem key={k.value} value={k.value}>
                {k.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Input aria-label="Title" className="min-w-0 flex-1" defaultValue={section.title} maxLength={MAX_TITLE} onChange={(e) => text("title", e.target.value)} />
        <Button aria-label="Move up" disabled={first} onClick={() => onMove(-1)} size="icon" variant="ghost">
          <ArrowUp aria-hidden />
        </Button>
        <Button aria-label="Move down" disabled={last} onClick={() => onMove(1)} size="icon" variant="ghost">
          <ArrowDown aria-hidden />
        </Button>
        <AlertDialog>
          <AlertDialogTrigger asChild>
            <Button aria-label="Delete block" size="icon" variant="ghost">
              <Trash2 aria-hidden />
            </Button>
          </AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogTitle>Delete this block?</AlertDialogTitle>
            <AlertDialogDescription>&ldquo;{section.title}&rdquo; is removed from this concept.</AlertDialogDescription>
            <AlertDialogFooter>
              <AlertDialogCancel>Keep it</AlertDialogCancel>
              <AlertDialogAction onClick={onDelete}>Delete block</AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </div>
      <Textarea aria-label="Text" defaultValue={section.body} maxLength={MAX_BODY} onChange={(e) => text("body", e.target.value)} rows={5} />
    </article>
  );
}
