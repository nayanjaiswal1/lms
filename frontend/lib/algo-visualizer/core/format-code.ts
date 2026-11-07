import type { LanguageId } from "./types";

const INDENT: Record<LanguageId, string> = { python: "    ", javascript: "  " };
const OPENERS = "{[(";
const CLOSERS = "}])";
const TRIPLE_QUOTE = /"""|'''/g;

// Brackets on a line, ignoring strings and // comments: how many closers lead it, and the net depth change.
function braceDelta(line: string): { lead: number; net: number } {
  let lead = 0;
  let net = 0;
  let quote = "";
  let leading = true;
  for (let i = 0; i < line.length; i++) {
    const ch = line[i];
    if (quote) {
      if (ch === "\\") i++;
      else if (ch === quote) quote = "";
      continue;
    }
    if (ch === "/" && line[i + 1] === "/") break;
    if (ch === '"' || ch === "'" || ch === "`") quote = ch;
    else if (OPENERS.includes(ch)) net++;
    else if (CLOSERS.includes(ch)) {
      net--;
      if (leading) lead++;
    }
    if (!CLOSERS.includes(ch) && ch !== " ") leading = false;
  }
  return { lead, net };
}

const leadingSpaces = (row: string) => row.length - row.trimStart().length;

// Python keeps its structure but is rescaled to 4-space steps (2-space or 8-space input becomes 4).
// Rows inside a triple-quoted string are string content and are left untouched.
function rescalePython(rows: string[], verbatim: boolean[]): string[] {
  const steps = rows.filter((_, i) => !verbatim[i]).map(leadingSpaces).filter((n) => n > 0);
  const step = steps.length ? Math.min(...steps) : 4;
  return rows.map((row, i) => (verbatim[i] ? row : " ".repeat(Math.round(leadingSpaces(row) / step) * 4) + row.trimStart()));
}

// JS is re-indented by bracket depth.
function indentJs(rows: string[]): string[] {
  let depth = 0;
  return rows.map((row) => {
    const text = row.trim();
    const { lead, net } = braceDelta(text);
    const out = INDENT.javascript.repeat(Math.max(0, depth - lead)) + text;
    depth = Math.max(0, depth + net);
    return out;
  });
}

// How many blank rows may sit between two code rows: none right after an opener or before a closer,
// one elsewhere, two in Python where a top-level statement follows an indented block (PEP 8).
function allowedBlanks(language: LanguageId, prev: string, next: string): number {
  const last = prev.trimEnd().slice(-1);
  if (OPENERS.includes(last) || (language === "python" && last === ":")) return 0;
  if (language === "javascript" && CLOSERS.includes(next.trimStart()[0])) return 0;
  return language === "python" && leadingSpaces(next) === 0 && leadingSpaces(prev) > 0 ? 2 : 1;
}

// Whitespace-only formatter: trims, rescales/re-indents, and removes surplus blank lines.
export function formatCode(code: string, language: LanguageId): string {
  const kept: string[] = [];
  const verbatim: boolean[] = [];
  const blanksBefore: number[] = [];
  let inTriple = false;
  let blanks = 0;
  for (const raw of code.replace(/\r\n/g, "\n").split("\n")) {
    const isString = language === "python" && inTriple;
    if (language === "python" && (raw.match(TRIPLE_QUOTE)?.length ?? 0) % 2 === 1) inTriple = !inTriple;
    const row = isString ? raw : raw.replace(/\t/g, INDENT.python).trimEnd();
    if (row === "" && !isString) {
      blanks++;
      continue;
    }
    blanksBefore.push(kept.length === 0 || isString ? 0 : blanks);
    kept.push(row);
    verbatim.push(isString);
    blanks = 0;
  }
  const lines = language === "python" ? rescalePython(kept, verbatim) : indentJs(kept);
  const out: string[] = [];
  lines.forEach((line, i) => {
    if (i > 0) out.push(...Array<string>(Math.min(blanksBefore[i], allowedBlanks(language, lines[i - 1], line))).fill(""));
    out.push(line);
  });
  return out.length ? `${out.join("\n")}\n` : "";
}
