import type { LanguageId } from "./types";

const INDENT: Record<LanguageId, string> = { python: "    ", javascript: "  " };
const COMMENT: Record<LanguageId, string> = { python: "# ", javascript: "// " };

export interface EditState {
  value: string;
  start: number;
  end: number;
}

export interface EditKey {
  key: string;
  shift: boolean;
  mod: boolean;
}

// Code-editor shortcuts for the textarea: Tab / Shift+Tab (indent / outdent the selected lines),
// Enter (keep indentation, deepen after an opener), Ctrl/Cmd+/ (toggle line comments).
// Returns the new state, or null when the key is not an editor shortcut.
export function applyEditKey(k: EditKey, s: EditState, language: LanguageId): EditState | null {
  const indent = INDENT[language];
  const lineStart = s.value.lastIndexOf("\n", s.start - 1) + 1;
  const nl = s.value.indexOf("\n", s.end);
  const lineEnd = nl === -1 ? s.value.length : nl;
  const block = s.value.slice(lineStart, lineEnd);

  const mapLines = (fn: (line: string) => string): EditState => {
    const rows = block.split("\n");
    const out = rows.map(fn);
    const delta = (i: number) => out[i].length - rows[i].length;
    const first = delta(0);
    const total = out.reduce((n, _, i) => n + delta(i), 0);
    return {
      value: s.value.slice(0, lineStart) + out.join("\n") + s.value.slice(lineEnd),
      start: Math.max(lineStart, s.start + first),
      end: Math.max(lineStart, s.end + total),
    };
  };

  if (k.key === "Tab" && !k.mod) {
    if (k.shift) return mapLines((l) => l.replace(new RegExp(`^( {1,${indent.length}}|\\t)`), ""));
    if (s.start === s.end) {
      return { value: s.value.slice(0, s.start) + indent + s.value.slice(s.end), start: s.start + indent.length, end: s.start + indent.length };
    }
    return mapLines((l) => (l ? indent + l : l));
  }

  if (k.key === "/" && k.mod) {
    const prefix = COMMENT[language];
    const rows = block.split("\n").filter((l) => l.trim());
    const allCommented = rows.length > 0 && rows.every((l) => l.trimStart().startsWith(prefix.trim()));
    return mapLines((l) => {
      if (!l.trim()) return l;
      const pad = l.length - l.trimStart().length;
      if (!allCommented) return l.slice(0, pad) + prefix + l.slice(pad);
      return l.slice(0, pad) + l.slice(pad).replace(new RegExp(`^${prefix.trim().replace(/[/#]/g, "\\$&")} ?`), "");
    });
  }

  if (k.key === "Enter" && !k.shift && !k.mod) {
    const before = s.value.slice(lineStart, s.start);
    const lead = before.match(/^\s*/)?.[0] ?? "";
    const opens = /[:{[(]\s*$/.test(before);
    const insert = `\n${lead}${opens ? indent : ""}`;
    const caret = s.start + insert.length;
    return { value: s.value.slice(0, s.start) + insert + s.value.slice(s.end), start: caret, end: caret };
  }

  return null;
}
