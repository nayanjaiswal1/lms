/**
 * Whitespace-only formatting for languages the editor has no formatter for (Python): tabs in the
 * indentation become spaces, trailing spaces go and the file ends in one newline. Returns null
 * for code with multi-line strings, where any of that would change what the program says.
 */
export function tidyCode(code: string, tabSize: number): string | null {
  if (/'''|"""|`/.test(code)) return null;
  return code
    .split("\n")
    .map((line) => line.replace(/^[ \t]+/, (indent) => indent.replaceAll("\t", " ".repeat(tabSize))).replace(/[ \t\r]+$/, ""))
    .join("\n")
    .replace(/\n*$/, "\n");
}
