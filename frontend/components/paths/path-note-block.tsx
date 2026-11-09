import type { ReactNode } from "react";
import type { JSONContent } from "@tiptap/react";
import { PathNoteEditor } from "@/components/paths/path-note-editor";
import type { PathItem } from "@/lib/server/paths";
import { cn } from "@/lib/utils";

const EMPTY_DOC: JSONContent = { type: "doc", content: [{ type: "paragraph" }] };

export function noteBlockId(itemId: string): string {
  return `path-note-${itemId}`;
}

function hasContent(notes: JSONContent): boolean {
  return Array.isArray(notes.content) && notes.content.length > 0;
}

interface PathNoteBlockProps {
  item: PathItem;
  isActive: boolean;
  isMounted: boolean;
  editable: boolean;
  /** The notes-only view: the problem's details as a header band above the note, in a card of their own. */
  header?: ReactNode;
}

export function PathNoteBlock({ item, isActive, isMounted, editable, header }: PathNoteBlockProps) {
  const isEmpty = !hasContent(item.notes);
  if (header) {
    return (
      <article className="defer-render scroll-mt-20 overflow-hidden rounded-lg border border-border bg-card shadow-card" id={noteBlockId(item.id)}>
        <header className="border-b border-border bg-muted/50 px-5 py-3">{header}</header>
        <div className="px-5 py-4">
          {isMounted ? (
            <PathNoteEditor bare editable={editable} initialContent={hasContent(item.notes) ? item.notes : EMPTY_DOC} topicTag={item.topic_tag} />
          ) : (
            <div className="skeleton h-16 w-full rounded-md" />
          )}
        </div>
      </article>
    );
  }
  return (
    <section
      className={cn(
        "defer-render scroll-mt-20 rounded-md transition-colors duration-normal",
        isEmpty && !editable ? "px-6 py-3" : "p-6",
        isActive && "ring-1 ring-inset ring-primary bg-primary/5",
      )}
      id={noteBlockId(item.id)}
    >
      {isMounted ? (
        <PathNoteEditor
          editable={editable}
          initialContent={hasContent(item.notes) ? item.notes : EMPTY_DOC}
          topicTag={item.topic_tag}
        />
      ) : (
        // Matches the eventual real height for the common empty case so
        // lazy-mounting the editor doesn't reflow content out from under an
        // in-progress scroll — a skeleton taller than its real content shrinks
        // on mount and shifts every block below it.
        <div className={cn("skeleton w-full rounded-md", isEmpty && !editable ? "h-4" : "h-16")} />
      )}
    </section>
  );
}
