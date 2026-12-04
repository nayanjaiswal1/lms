"use client";

import dynamic from "next/dynamic";
import type { JSONContent } from "@tiptap/react";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

const WikiEditorInner = dynamic(
  () => import("@/components/wiki/wiki-editor-inner").then((m) => m.WikiEditorInner),
  { ssr: false, loading: () => <Skeleton className="h-64 w-full rounded-lg" /> },
);

interface WikiEditorProps {
  pageId: string;
  initialTitle: string;
  initialContent: JSONContent;
  editable: boolean;
}

export function WikiEditor(props: WikiEditorProps) {
  return <WikiEditorInner {...props} />;
}
