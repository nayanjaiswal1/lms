"use client";

import dynamic from "next/dynamic";
import type { JSONContent } from "@tiptap/react";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

// TipTap is a heavy client-only dependency — dynamically imported per
// frontend/CLAUDE.md's "Heavy Dependencies" rule (same treatment as Monaco).
const PathNoteEditorInner = dynamic(
  () => import("@/components/paths/path-note-editor-inner").then((m) => m.PathNoteEditorInner),
  { ssr: false, loading: () => <Skeleton className="h-16 w-full rounded-md" /> },
);

interface PathNoteEditorProps {
  topicTag: string;
  initialContent: JSONContent;
  editable: boolean;
  bare?: boolean;
  onChange?: (content: JSONContent) => void;
}

export function PathNoteEditor(props: PathNoteEditorProps) {
  return <PathNoteEditorInner {...props} />;
}
