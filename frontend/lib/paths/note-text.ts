import type { JSONContent } from "@tiptap/react";

export function noteText(node: JSONContent | undefined): string {
  if (!node) return "";
  if (node.text) return node.text;
  return (node.content ?? []).map(noteText).filter(Boolean).join(" ");
}
