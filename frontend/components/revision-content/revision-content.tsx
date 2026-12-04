"use client";

import dynamic from "next/dynamic";
import type { JSONContent } from "@tiptap/react";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

// TipTap is heavy and client-only, so it loads on demand like the wiki editor.
const RevisionContentInner = dynamic(
  () => import("@/components/revision-content/revision-content-inner").then((m) => m.RevisionContentInner),
  { ssr: false, loading: () => <Skeleton className="h-64 w-full rounded-lg" /> },
);

interface RevisionContentProps {
  courseId: string;
  initialContent: JSONContent | null;
  editable: boolean;
}

export function RevisionContent(props: RevisionContentProps) {
  return <RevisionContentInner {...props} />;
}
