import type { JSONContent } from "@tiptap/react";

/** A note's plain text, blocks joined by spaces; "" for a note with nothing typed in it (an empty paragraph counts as none). */
export function noteText(node: JSONContent | undefined): string {
  if (!node) return "";
  if (node.text) return node.text;
  return (node.content ?? []).map(noteText).filter(Boolean).join(" ");
}
