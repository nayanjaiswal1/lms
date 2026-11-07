import type { Step } from "./types";

// Rebuilds the live call stack at `index` from the trace: each depth keeps the
// latest step seen there, and a step at a shallower depth pops the deeper frames.
export function callStackAt(steps: Step[], index: number): Step[] {
  const frames: Step[] = [];
  for (let i = 0; i <= index && i < steps.length; i++) {
    const step = steps[i];
    frames.length = Math.min(frames.length, step.depth);
    frames[step.depth] = step;
  }
  return frames;
}

// True when some function runs while an earlier frame of the same function is still on the stack.
export function isRecursive(steps: Step[]): boolean {
  const active: string[] = [];
  for (const step of steps) {
    active.length = step.depth;
    if (active.includes(step.func)) return true;
    active[step.depth] = step.func;
  }
  return false;
}
