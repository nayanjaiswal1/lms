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

// Every call seen up to `index`, in call order; the call running at `index` is marked active.
// Args come from the call's first step, so they show the arguments rather than later locals.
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

// True when a call starts while an earlier call of the same function is one of its ancestors.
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
