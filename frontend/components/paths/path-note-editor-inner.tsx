"use client";

import { useRef, useState } from "react";
import { useEditor, EditorContent } from "@tiptap/react";
import type { JSONContent } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import Placeholder from "@tiptap/extension-placeholder";
import { toast } from "sonner";
import { updateProgressNotesAction } from "@/lib/paths/actions";
import { cn } from "@/lib/utils";
import styles from "@/components/shared/tiptap-editor.module.css";

const AUTOSAVE_DEBOUNCE_MS = 2000;

interface PathNoteEditorInnerProps {
  topicTag: string;
  initialContent: JSONContent;
  editable: boolean;
  /** Sits in a card that already pads and tints it: no band of its own while editing. */
  bare?: boolean;
  /** Called on every edit, before the debounced save, so a caller can show the latest text. */
  onChange?: (content: JSONContent) => void;
}

type SaveStatus = "idle" | "saving" | "saved" | "error";

export function PathNoteEditorInner({ topicTag, initialContent, editable, bare, onChange }: PathNoteEditorInnerProps) {
  const [status, setStatus] = useState<SaveStatus>("idle");
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  async function save(content: JSONContent) {
    setStatus("saving");
    const result = await updateProgressNotesAction(topicTag, content);
    setStatus(result.ok ? "saved" : "error");
    if (!result.ok) toast.error(result.error ?? "Couldn't save your note.");
  }

  function scheduleSave(content: JSONContent) {
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => void save(content), AUTOSAVE_DEBOUNCE_MS);
  }

  // TipTap's useEditor keeps the editor's own editable state when options change, so the prop alone never
  // switches it: the panel-wide edit button flips `editable` and it is applied from the ref below (commit phase), on the same editor
  // instance (no remount, so unsaved typing survives). No update event: nothing changed in the note.
  const editor = useEditor({
    editable,
    immediatelyRender: false,
    extensions: [StarterKit, Placeholder.configure({ placeholder: "Write a note…" })],
    content: initialContent,
    editorProps: { attributes: { class: "editor-surface" } },
    onUpdate: ({ editor: e }) => {
      onChange?.(e.getJSON());
      scheduleSave(e.getJSON());
    },
  });

  if (!editor) {
    return <div className="skeleton h-16 w-full rounded-md" />;
  }

  if (!editable && editor.isEmpty) {
    return <p className="text-xs text-muted-foreground">No notes yet.</p>;
  }

  return (
    <div
      className="flex flex-col gap-1"
      ref={() => {
        if (editor.isEditable !== editable) editor.setEditable(editable, false);
      }}
    >
      <div className={cn(editable && !bare && "-mx-6 bg-background px-6 py-3")}>
        <div className={cn("prose-content", styles.content)}>
          <EditorContent editor={editor} />
        </div>
      </div>
      {editable && (
        <span aria-live="polite" className="h-4 text-xs text-muted-foreground">
          {status === "saving" && "Saving…"}
          {status === "saved" && "Saved"}
          {status === "error" && "Save failed"}
        </span>
      )}
    </div>
  );
}
