import type { LanguageId } from "./types";

const MARKER: Record<LanguageId, string> = { python: "# auto-added: call with random input", javascript: "// auto-added: call with random input" };
const LIST_LEN = 6;
const SKIP_PREFIX: Record<LanguageId, RegExp> = {
  python: /^(def |async def |class |import |from |@|#|"""|'''|[)\]}])/,
  javascript: /^(function |async function |class |import |export |\/\/|\/\*|\*|[)\]}])/,
};
const LIST_NAMES = /^(nums\d*|arr|array|a|b|lst|list|items|values|data|nodes|heights|prices|candidates|intervals)$/;
const STR_NAMES = /^(s|t|str|string|word|words|text|pattern|p)$/;

interface Param {
  name: string;
  hint: string;
}

interface Target {
  className: string | null;
  name: string;
  params: Param[];
  ctorParams: Param[];
  returnsNone: boolean;
}

const randInt = (lo: number, hi: number) => lo + Math.floor(Math.random() * (hi - lo + 1));

// Split on commas that are not inside brackets/parens.
function splitParams(raw: string): string[] {
  const out: string[] = [];
  let depth = 0;
  let cur = "";
  for (const ch of raw) {
    if ("([{".includes(ch)) depth++;
    else if (")]}".includes(ch)) depth--;
    if (ch === "," && depth === 0) {
      out.push(cur);
      cur = "";
    } else cur += ch;
  }
  if (cur.trim()) out.push(cur);
  return out;
}

// Required parameters only (no default), minus self/cls.
function parseParams(raw: string): Param[] {
  return splitParams(raw)
    .map((p) => p.trim())
    .filter((p) => p && !p.includes("=") && !/^(self|cls)\b/.test(p))
    .map((p) => {
      const [name, ...hint] = p.split(":");
      return { name: name.trim().replace(/^\*+/, ""), hint: hint.join(":").trim() };
    });
}

function literal(hint: string, name: string, language: LanguageId): string {
  const h = hint.replace(/\s/g, "").replace(/^Optional\[(.*)\]$/, "$1");
  const py = language === "python";
  const inner = /^(?:list|List|Sequence|tuple|Tuple)\[(.*)\]$/.exec(h)?.[1];
  if (inner !== undefined) {
    const rows = /^(?:list|List)\[/.test(inner) ? 3 : LIST_LEN;
    return `[${Array.from({ length: rows }, () => literal(inner, name, language)).join(", ")}]`;
  }
  if (/^(int|number)$/.test(h)) return String(randInt(1, 9));
  if (/^(float)$/.test(h)) return (randInt(10, 99) / 10).toString();
  if (/^(bool|boolean)$/.test(h)) return Math.random() < 0.5 ? (py ? "True" : "true") : py ? "False" : "false";
  if (/^(str|string)$/.test(h)) return `"${Array.from({ length: LIST_LEN }, () => "abc"[randInt(0, 2)]).join("")}"`;
  if (/^(dict|Dict)/.test(h)) return "{}";
  if (!h && LIST_NAMES.test(name)) return `[${Array.from({ length: LIST_LEN }, () => randInt(0, 9)).join(", ")}]`;
  if (!h && STR_NAMES.test(name)) return literal("str", name, language);
  return String(randInt(1, 9));
}

const isList = (hint: string, name: string) => /^(list|List|Sequence)\[/.test(hint.replace(/\s/g, "")) || (!hint && LIST_NAMES.test(name));

function findPythonTarget(code: string): Target | null {
  const cls = /^class\s+(\w+)[^\n]*:\s*$/m.exec(code);
  const scope = cls ? code.slice(cls.index + cls[0].length) : code;
  const sig = cls ? /^[ \t]+(?:async\s+)?def\s+(?!__)(\w+)\s*\(([^)]*(?:\([^)]*\)[^)]*)*)\)\s*(?:->\s*([^:\n]+))?:/m : /^(?:async\s+)?def\s+(\w+)\s*\(([^)]*(?:\([^)]*\)[^)]*)*)\)\s*(?:->\s*([^:\n]+))?:/m;
  const m = sig.exec(scope);
  if (!m) return null;
  const init = cls ? /^[ \t]+def\s+__init__\s*\(([^)]*)\)/m.exec(scope) : null;
  return {
    className: cls?.[1] ?? null,
    name: m[1],
    params: parseParams(m[2]),
    ctorParams: init ? parseParams(init[1]) : [],
    returnsNone: m[3]?.trim() === "None",
  };
}

function findJsTarget(code: string): Target | null {
  const m = /^(?:async\s+)?function\s+(\w+)\s*\(([^)]*)\)/m.exec(code);
  return m ? { className: null, name: m[1], params: parseParams(m[2]), ctorParams: [], returnsNone: false } : null;
}

// A run needs something that calls the code: any top-level statement with a call counts.
function hasDriver(code: string, language: LanguageId): boolean {
  return code.split("\n").some((row) => {
    if (!row || /^\s/.test(row) || SKIP_PREFIX[language].test(row)) return false;
    if (language === "javascript" && (row.includes("=>") || row.includes("function"))) return false;
    return row.includes("(");
  });
}

// Custom code with no call would run to nothing: append a driver that builds the class and calls the
// first method (or function) with random arguments chosen from its type hints / parameter names.
export function withDriver(code: string, language: LanguageId): string {
  if (!code.trim() || hasDriver(code, language)) return code;
  const target = language === "python" ? findPythonTarget(code) : findJsTarget(code);
  if (!target) return code;
  const py = language === "python";
  const decl = (p: Param) => (py ? `${p.name} = ${literal(p.hint, p.name, language)}` : `const ${p.name} = ${literal(p.hint, p.name, language)};`);
  const argList = (ps: Param[]) => ps.map((p) => p.name).join(", ");
  const ctorArgs = target.ctorParams.map((p) => literal(p.hint, p.name, language)).join(", ");
  const rows = [MARKER[language], ...target.params.map(decl)];
  let call = `${target.name}(${argList(target.params)})`;
  if (target.className) {
    const obj = target.className[0].toLowerCase() + target.className.slice(1);
    rows.push(`${obj} = ${target.className}(${ctorArgs})`);
    call = `${obj}.${call}`;
  }
  const lists = target.params.filter((p) => isList(p.hint, p.name));
  if (target.returnsNone && lists.length) {
    rows.push(py ? call : `${call};`, ...lists.map((p) => `print(${p.name})`));
  } else {
    rows.push(py ? `print(${call})` : `console.log(${call});`);
  }
  const body = py ? rows : rows.map((r) => r.replace(/^print\((.*)\)$/, "console.log($1);"));
  return `${code.replace(/\s+$/, "")}\n\n\n${body.join("\n")}\n`;
}
