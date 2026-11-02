import type { Metadata } from "next";

const SUMMARY_MAX = 160;

/** First sentence-ish chunk of a markdown body as plain text, for a meta description. */
export function plainSummary(markdown: string | null | undefined, max = SUMMARY_MAX): string {
  const text = (markdown ?? "")
    .replace(/```[\s\S]*?```/g, " ")
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/^#{1,6}\s+.*$/gm, " ")
    .replace(/[`*_>#|~-]+/g, " ")
    .replace(/\s+/g, " ")
    .trim();
  if (text.length <= max) return text;
  return `${text.slice(0, max - 1).replace(/\s+\S*$/, "")}…`;
}

/** Title and description for the page and for its link preview (a page-level openGraph replaces the layout's, so both are set together). */
export function pageMeta(title: string, description: string): Metadata {
  return { title, description, openGraph: { title, description } };
}
