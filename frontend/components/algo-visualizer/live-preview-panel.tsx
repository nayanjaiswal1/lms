"use client";

import { BarChart3 } from "lucide-react";
import { useMemo, type ReactNode } from "react";
import { callTreeAt, isRecursive } from "@/lib/algo-visualizer/core/call-stack";
import {
  classifyStructure,
  type StructureKind,
} from "@/lib/algo-visualizer/core/narrate";
import {
  arrayLocals,
  detectPointers,
  type PointerInfo,
  type PrimitiveArrayValue,
} from "@/lib/algo-visualizer/core/pointer-detect";
import type { Step } from "@/lib/algo-visualizer/core/types";
import { cn } from "@/lib/utils";
import { ArraySection, POINTER_BAR_CLASS } from "./array-chart";
import { CallStackView } from "./call-stack-view";
import { StructureView } from "./structure-view";

interface LivePreviewPanelProps {
  steps: Step[];
  stepIndex: number;
  locals: Record<string, unknown>;
  prevLocals: Record<string, unknown> | undefined;
  pointerNames: readonly string[];
  phase: string;
  caption: string;
  /** Rendered pinned to the bottom of the same card (playback controls). */
  footer?: ReactNode;
}

export function LivePreviewPanel({
  steps,
  stepIndex,
  locals,
  prevLocals,
  pointerNames,
  phase,
  caption,
  footer,
}: LivePreviewPanelProps) {
  const colorMap = useMemo(() => {
    const map = new Map<string, PointerInfo["color"]>();
    for (let i = 0; i < stepIndex; i++) {
      detectPointers(steps[i]?.locals ?? {}, pointerNames, map);
    }
    return map;
  }, [steps, stepIndex, pointerNames]);
  const arrays = arrayLocals(locals);
  const recursive = useMemo(() => isRecursive(steps), [steps]);
  const calls = useMemo(
    () => (recursive ? callTreeAt(steps, stepIndex) : []),
    [recursive, steps, stepIndex],
  );

  // Classification looks at the whole run, so it scans every step for array
  // names (not just the current one — a variable like "stack" doesn't exist
  // yet in locals at step 0, so limiting the scan to the current step would
  // permanently miss it). `steps` is a stable reference for the run's
  // lifetime (the parent only replaces it on a new run), so this only
  // recomputes when a new run is loaded.
  const kinds = useMemo(() => {
    const names = new Set<string>();
    for (const step of steps) {
      for (const [name] of arrayLocals(step.locals)) names.add(name);
    }
    const map = new Map<string, StructureKind>();
    for (const name of names) map.set(name, classifyStructure(steps, name));
    return map;
  }, [steps]);

  if (arrays.length === 0 && !recursive) {
    return (
      <div className="live-preview-card flex h-full flex-col gap-3 p-4">
        <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-2 text-center text-muted-foreground">
          <BarChart3 aria-hidden className="h-8 w-8" />
          <p className="text-sm font-medium text-foreground">
            Nothing to draw yet
          </p>
          <p className="max-w-xs text-xs">
            Lists and arrays appear here as bars, stacks or queues once the code
            creates one.
          </p>
        </div>
        {footer && <div className="border-t border-border pt-3">{footer}</div>}
      </div>
    );
  }

  const pointers = detectPointers(locals, pointerNames, new Map(colorMap));
  const prevArrays = prevLocals
    ? new Map(arrayLocals(prevLocals))
    : new Map<string, PrimitiveArrayValue[]>();

  return (
    <div className="live-preview-card flex h-full flex-col gap-3 p-4">
      <div className="flex-between">
        <div className="flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-destructive">
          <span
            aria-hidden
            className="h-1.5 w-1.5 animate-pulse rounded-full bg-destructive motion-reduce:animate-none"
          />
          Live Preview
        </div>
        <span className="rounded-pill bg-muted px-2 py-0.5 font-mono text-xs text-muted-foreground">
          Step {stepIndex + 1} / {steps.length}
        </span>
      </div>

      <div className="flex items-start gap-2 rounded-lg border border-primary/20 bg-primary/5 p-2.5">
        <span className="shrink-0 rounded-sm bg-primary px-1.5 py-0.5 text-xs font-bold uppercase tracking-wide text-primary-foreground">
          {phase}
        </span>
        <p className="min-w-0 text-sm leading-snug text-foreground">
          {caption}
        </p>
      </div>

      {pointers.length > 0 && (
        <ul aria-label="Pointers" className="flex flex-wrap gap-1.5">
          {pointers.map((p) => (
            <li
              className="flex items-center gap-1.5 rounded-pill border border-border bg-card px-2 py-0.5 font-mono text-xs"
              key={p.name}
            >
              <span
                aria-hidden
                className={cn(
                  "h-2 w-2 rounded-full",
                  POINTER_BAR_CLASS[p.color],
                )}
              />
              {p.name} = {p.index}
            </li>
          ))}
        </ul>
      )}

      <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-auto">
        {recursive && (
          <section className="rounded-lg border border-border bg-card/70 p-3">
            <CallStackView nodes={calls} />
          </section>
        )}
        {arrays.map(([name, values]) => {
          const kind = kinds.get(name) ?? "array";
          return (
            <section
              className="flex flex-1 flex-col rounded-lg border border-border bg-card/70 p-3"
              key={name}
            >
              {kind === "array" ? (
                <ArraySection
                  name={name}
                  pointers={pointers}
                  prevValues={prevArrays.get(name)}
                  values={values}
                />
              ) : (
                <StructureView kind={kind} name={name} values={values} />
              )}
            </section>
          );
        })}
      </div>
      {footer && <div className="border-t border-border pt-3">{footer}</div>}
    </div>
  );
}
