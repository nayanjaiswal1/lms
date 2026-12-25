import type { Program, Stmt } from "./ast";

export type FunctionDefNode = Extract<Stmt, { type: "FunctionDef" }>;

export interface OpCounts {
  compares: number;
  writes: number;
  swaps: number;
}

export interface Step {
  line: number;
  func: string;
  depth: number;
  callId: number;
  parentId: number | null;
  locals: Record<string, unknown>;
  outputLen: number;
  ops: OpCounts;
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
