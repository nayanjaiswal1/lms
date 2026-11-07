import type { LanguageId } from "./types";

export interface CommentBlock {
  start: number; // 1-based, inclusive
  end: number;
}

const LINE_COMMENT: Record<LanguageId, string> = { python: "#", javascript: "//" };

// Runs of whole-line comments, plus Python docstrings / JS block comments, as 1-based line ranges.
export function commentBlocks(lines: string[], language: LanguageId): CommentBlock[] {
  const blocks: CommentBlock[] = [];
  let openAt = 0;
  const push = (start: number, end: number) => {
    const last = blocks.at(-1);
    if (last && last.end === start - 1) last.end = end;
    else blocks.push({ start, end });
  };
  const py = language === "python";
  for (let i = 0; i < lines.length; i++) {
    const t = lines[i].trim();
    const no = i + 1;
    if (openAt) {
      if (py ? /("""|''')/.test(t) : t.includes("*/")) {
        push(openAt, no);
        openAt = 0;
      }
      continue;
    }
    const quote = py ? /^("""|''')/.exec(t)?.[1] : t.startsWith("/*") ? "*/" : undefined;
    if (quote) {
      if (t.indexOf(quote, py ? 3 : 2) !== -1) push(no, no);
      else openAt = no;
    } else if (t.startsWith(LINE_COMMENT[language])) push(no, no);
  }
  return blocks;
}
