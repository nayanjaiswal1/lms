import type { LanguageId } from "./types";

const INDENT: Record<LanguageId, string> = { python: "    ", javascript: "  " };
const MAX_BLANK_LINES = 2;
const OPENERS = "{[(";
const CLOSERS = "}])";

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

// Whitespace-only formatter: Python keeps its own (meaningful) indentation, JS is re-indented by bracket depth.
export function formatCode(code: string, language: LanguageId): string {
  const unit = INDENT[language];
  const rows = code.replace(/\r\n/g, "\n").replace(/\t/g, unit).split("\n").map((l) => l.trimEnd());
  let depth = 0;
  let blanks = 0;
  const out: string[] = [];
  for (const row of rows) {
    if (row.trim() === "") {
      if (out.length > 0 && ++blanks <= MAX_BLANK_LINES) out.push("");
      continue;
    }
    blanks = 0;
    if (language === "javascript") {
      const text = row.trim();
      const { lead, net } = braceDelta(text);
      out.push(unit.repeat(Math.max(0, depth - lead)) + text);
      depth = Math.max(0, depth + net);
    } else {
      out.push(row);
    }
  }
  while (out.length > 0 && out[out.length - 1] === "") out.pop();
  return out.length ? `${out.join("\n")}\n` : "";
}
