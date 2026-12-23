import type { Metadata } from "next";

const SUMMARY_MAX = 160;

export function plainSummary(markdown: string | null | undefined, max = SUMMARY_MAX): string {
  const text = (markdown ?? "")
    .replace(/```[\s\S]*?```/g, " ")
    .replace(/!?\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/^#{1,6}\s+.*$/gm, " ")
    .replace(/[`*>#|~]+/g, " ")
    .replace(/(?<!\w)[_-]+|[_-]+(?!\w)/g, " ")
    .replace(/\s+/g, " ")
    .trim();
  if (text.length <= max) return text;
  return `${text.slice(0, max - 1).replace(/\s+\S*$/, "")}…`;
}

export function pageMeta(title: string, description: string): Metadata {
  return { title, description, openGraph: { title, description } };
}
