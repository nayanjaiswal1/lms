import type { Step } from "./types";

export interface CallNode {
  id: number;
  func: string;
  args: string;
  parentId: number | null;
  active: boolean;
}

const MAX_ARGS = 3;

function callArgs(step: Step): string {
  return Object.values(step.locals)
    .filter((v) => typeof v === "number" || typeof v === "string" || typeof v === "boolean")
    .slice(0, MAX_ARGS)
    .map(String)
    .join(",");
}

export function callTreeAt(steps: Step[], index: number): CallNode[] {
  const nodes = new Map<number, CallNode>();
  for (let i = 0; i <= index && i < steps.length; i++) {
    const s = steps[i];
    if (!nodes.has(s.callId)) {
      nodes.set(s.callId, { id: s.callId, func: s.func, args: callArgs(s), parentId: s.parentId, active: false });
    }
  }
  const current = steps[index] as Step | undefined;
  const list = [...nodes.values()];
  if (current) for (const n of list) n.active = n.id === current.callId;
  return list;
}

export interface StackFrame {
  id: number;
  func: string;
  line: number;
}

export function callStackAt(steps: Step[], index: number): StackFrame[] {
  const latest = new Map<number, Step>();
  for (const s of steps.slice(0, index + 1)) latest.set(s.callId, s);
  const frames: StackFrame[] = [];
  for (let s = steps[index] as Step | undefined; s; s = s.parentId === null ? undefined : latest.get(s.parentId)) {
    frames.push({ id: s.callId, func: s.func, line: s.line });
  }
  return frames;
}

export function isRecursive(steps: Step[]): boolean {
  const funcOf = new Map<number, string>();
  const parentOf = new Map<number, number | null>();
  for (const s of steps) {
    if (funcOf.has(s.callId)) continue;
    for (let p = s.parentId; p !== null; p = parentOf.get(p) ?? null) {
      if (funcOf.get(p) === s.func) return true;
    }
    funcOf.set(s.callId, s.func);
    parentOf.set(s.callId, s.parentId);
  }
  return false;
}
