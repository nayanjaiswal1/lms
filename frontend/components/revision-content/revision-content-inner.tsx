"use client";

import { useRef, useState } from "react";
import { useEditor, EditorContent } from "@tiptap/react";
import type { JSONContent } from "@tiptap/react";
import { toast } from "sonner";
import { buildDocumentExtensions } from "@/components/shared/tiptap-extensions";
import { RevisionContentToolbar } from "@/components/revision-content/revision-content-toolbar";
import { saveRevisionContentAction } from "@/lib/revision-content/actions";
import { cn } from "@/lib/utils";
import styles from "@/components/shared/tiptap-editor.module.css";

const AUTOSAVE_DEBOUNCE_MS = 2000;

interface RevisionContentInnerProps {
  courseId: string;
  initialContent: JSONContent | null;
  editable: boolean;
}

type SaveStatus = "idle" | "saving" | "saved" | "error";

const EMPTY_DOC: JSONContent = { type: "doc", content: [] };

export function RevisionContentInner({ courseId, initialContent, editable }: RevisionContentInnerProps) {
  const [status, setStatus] = useState<SaveStatus>("idle");
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  async function save(content: JSONContent) {
    setStatus("saving");
    const result = await saveRevisionContentAction(courseId, content);
    setStatus(result.ok ? "saved" : "error");
    if (!result.ok) toast.error(result.error ?? "Couldn't save your changes.");
  }

  const editor = useEditor({
    editable,
    immediatelyRender: false,
    extensions: buildDocumentExtensions(editable),
    content: initialContent ?? EMPTY_DOC,
    onUpdate: editable
      ? ({ editor: e }) => {
          if (timer.current) clearTimeout(timer.current);
          timer.current = setTimeout(() => void save(e.getJSON()), AUTOSAVE_DEBOUNCE_MS);
        }
      : undefined,
  });

  if (!editor) return <div className="skeleton h-64 w-full" />;

  return (
    <div className="flex flex-col gap-2">
      {editable && (
        <span aria-live="polite" className="self-end text-xs text-muted-foreground">
          {status === "saving" && "Saving…"}
          {status === "saved" && "Saved"}
          {status === "error" && "Save failed"}
        </span>
      )}
      <div className={cn("rounded-lg", editable && "border border-border bg-card")}>
        {editable && <RevisionContentToolbar editor={editor} />}
        <div className={cn("prose-content", editable && "min-h-64 p-4", styles.content)}>
          <EditorContent editor={editor} />
        </div>
      </div>
    </div>
  );
}
