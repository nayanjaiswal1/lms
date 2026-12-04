export function tidyCode(code: string, tabSize: number): string | null {
  if (/'''|"""|`/.test(code)) return null;
  return code
    .split("\n")
    .map((line) => line.replace(/^[ \t]+/, (indent) => indent.replaceAll("\t", " ".repeat(tabSize))).replace(/[ \t\r]+$/, ""))
    .join("\n")
    .replace(/\n*$/, "\n");
}
