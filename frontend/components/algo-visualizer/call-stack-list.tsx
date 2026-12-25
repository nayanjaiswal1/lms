import type { StackFrame } from "@/lib/algo-visualizer/core/call-stack";
import { cn } from "@/lib/utils";

export function CallStackList({ frames }: { frames: StackFrame[] }) {
  if (frames.length === 0) return <p className="text-sm text-terminal-muted-foreground">Nothing is running yet.</p>;
  return (
    <ol className="flex flex-col gap-1">
      {frames.map((frame, i) => (
        <li
          className={cn(
            "flex items-center justify-between gap-3 rounded-md border border-terminal-border px-3 py-1.5 font-mono text-sm",
            i === 0 ? "bg-terminal-chrome text-terminal-foreground" : "text-terminal-muted-foreground",
          )}
          key={frame.id}
        >
          <span className="min-w-0 truncate">{frame.func === "<module>" ? "main program" : `${frame.func}()`}</span>
          <span className="shrink-0 text-xs">line {frame.line}</span>
        </li>
      ))}
    </ol>
  );
}
