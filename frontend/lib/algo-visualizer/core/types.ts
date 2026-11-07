import type { Program, Stmt } from "./ast";

export type FunctionDefNode = Extract<Stmt, { type: "FunctionDef" }>;

export interface Step {
  line: number;
  func: string;
  // Call depth of the running frame (0 = module level) — lets the UI rebuild the call stack.
  depth: number;
  // Unique id of the running call and of its caller (null at module level) — lets the UI draw the recursion tree.
  callId: number;
  parentId: number | null;
  locals: Record<string, unknown>;
  // Number of stdout lines emitted so far, as of this step — lets the UI
  // reveal output progressively instead of dumping it all at once.
  outputLen: number;
}

export interface TraceResult {
  steps: Step[];
  output: string;
  outputLines: string[];
  error: string | null;
}

export type LanguageId = "python" | "javascript";

export type PyInstance = { __instance_of__: string; fields: Record<string, PyValue> };
export type PyValue = number | string | boolean | null | PyValue[] | PyInstance;

export interface ClassInfo {
  name: string;
  base: string | null;
  methods: Map<string, FunctionDefNode>;
}

export interface ParseResult {
  program: Program;
  functions: Map<string, FunctionDefNode>;
  classes: Map<string, ClassInfo>;
}

export interface LanguageFrontend {
  id: LanguageId;
  label: string;
  monacoLanguage: string;
  // Python's `%` floors toward -infinity; JS's `%` truncates toward zero.
  floorMod: boolean;
  parse(code: string): ParseResult;
}

export class ParseError extends Error {
  constructor(
    message: string,
    public line: number,
  ) {
    super(message);
  }
}
