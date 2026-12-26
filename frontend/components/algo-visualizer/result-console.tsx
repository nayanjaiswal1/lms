import { AlertTriangle, CheckCircle2, Circle, PencilLine } from "lucide-react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@nayanjaiswal1/kit/ui/tabs";
import { formatValue } from "@/lib/algo-visualizer/core/format";
import type { StackFrame } from "@/lib/algo-visualizer/core/call-stack";
import type { OpCounts } from "@/lib/algo-visualizer/core/types";
import type { Sample } from "@/lib/algo-visualizer/samples";
import { humanizeKey } from "@/lib/humanize";
import { cn } from "@/lib/utils";
import { CallStackList } from "./call-stack-list";

type RunStatus = "idle" | "edited" | "error" | "ready" | "finished";

const STATUS: Record<
  RunStatus,
  { label: string; tone: string; Icon: typeof Circle }
> = {
  idle: {
    label: "Not run",
    tone: "text-terminal-muted-foreground",
    Icon: Circle,
  },
  edited: {
    label: "Edited, run to refresh",
    tone: "text-warning",
    Icon: PencilLine,
  },
  error: {
    label: "Runtime error",
    tone: "text-destructive",
    Icon: AlertTriangle,
  },
  ready: { label: "Ready to play", tone: "text-terminal-muted-foreground", Icon: Circle },
  finished: { label: "Finished", tone: "text-success", Icon: CheckCircle2 },
};

interface ResultConsoleProps {
  error: string | null;
  dirty: boolean;
  total: number;
  atEnd: boolean;
  linesRun: number;
  lines: string[];
  printed: number;
  locals: Record<string, unknown>;
  ops: OpCounts;
  stack: StackFrame[];
  sample?: Sample;
}

function Block({
  label,
  children,
  tone,
}: {
  label: string;
  children: React.ReactNode;
  tone?: string;
}) {
  return (
    <div className="flex flex-col gap-1">
      <p className="text-xs font-medium text-terminal-muted-foreground">
        {label}
      </p>
      <div
        className={cn(
          "whitespace-pre-wrap rounded-md border border-terminal-border bg-terminal-chrome px-3 py-2 font-mono text-sm text-terminal-foreground",
          tone,
        )}
      >
        {children}
      </div>
    </div>
  );
}

export function ResultConsole({
  error,
  dirty,
  total,
  atEnd,
  linesRun,
  lines,
  printed,
  locals,
  ops,
  stack,
  sample,
}: ResultConsoleProps) {
  const status: RunStatus = error
    ? "error"
    : dirty
      ? "edited"
      : total === 0
        ? "idle"
        : atEnd
          ? "finished"
          : "ready";
  const { label, tone, Icon } = STATUS[status];
  const stats = [
    ["Lines run", String(linesRun)],
    ["Comparisons", String(ops.compares)],
    ["Writes", String(ops.writes)],
    ["Swaps", String(ops.swaps)],
    ["Output", status === "finished" ? `${lines.length} ${lines.length === 1 ? "line" : "lines"}` : `${printed} of ${lines.length} lines`],
  ];
  const entries = Object.entries(locals);
  return (
    <Tabs
      className="flex h-full flex-col gap-0 overflow-hidden rounded-lg border border-terminal-border bg-terminal"
      defaultValue="result"
    >
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 whitespace-nowrap border-b border-terminal-border px-3 py-2 text-xs">
        <p
          aria-live="polite"
          className={cn(
            "flex shrink-0 items-center gap-1.5 text-sm font-semibold",
            tone,
          )}
        >
          <Icon aria-hidden className="h-4 w-4" /> {label}
        </p>
        <dl className="flex flex-wrap gap-x-4 gap-y-1">
          {stats.map(([name, value]) => (
            <div className="flex gap-1.5" key={name}>
              <dt className="text-terminal-muted-foreground">{name}</dt>
              <dd className="font-mono font-medium text-terminal-foreground">
                {value}
              </dd>
            </div>
          ))}
        </dl>
        {sample && (
          <>
            <span className="shrink-0 rounded-pill border border-terminal-border bg-terminal-chrome px-2 py-0.5 font-medium text-terminal-foreground">
              {humanizeKey(sample.tag.toLowerCase())}
            </span>
            <p
              className="min-w-48 flex-1 whitespace-normal text-terminal-muted-foreground"
            >
              {sample.description}
            </p>
            <span className="shrink-0 font-mono text-terminal-foreground">
              <span className="text-terminal-muted-foreground">Time</span>{" "}
              {sample.timeComplexity}
            </span>
            <span className="shrink-0 font-mono text-terminal-foreground">
              <span className="text-terminal-muted-foreground">Space</span>{" "}
              {sample.spaceComplexity}
            </span>
          </>
        )}
      </div>
      <TabsList className="h-auto w-full justify-start gap-4 rounded-none bg-transparent p-0 px-3 sm:w-full">
        {[
          ["result", "Result"],
          ["variables", `Variables (${entries.length})`],
          ["stack", `Call stack (${stack.length})`],
        ].map(([value, text]) => (
          <TabsTrigger
            className="flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-terminal-muted-foreground data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:text-terminal-foreground data-[state=active]:shadow-none"
            key={value}
            value={value}
          >
            {text}
          </TabsTrigger>
        ))}
      </TabsList>
      <TabsContent
        className="min-h-0 flex-1 overflow-auto px-3 py-2"
        value="result"
      >
        <div className="flex flex-col gap-2">
          {error && (
            <Block label="Error" tone="border-destructive text-destructive">
              {error}
            </Block>
          )}
          <Block label="Output">
            {lines.length === 0 ? (
              <span className="text-terminal-muted-foreground">
                This code prints nothing.
              </span>
            ) : (
              lines.map((line, i) => (
                <div
                  className={i >= printed ? "opacity-70" : undefined}
                  key={i}
                >
                  {line || " "}
                </div>
              ))
            )}
          </Block>
        </div>
      </TabsContent>
      <TabsContent
        className="min-h-0 flex-1 overflow-auto px-3 py-2"
        value="variables"
      >
        {entries.length === 0 ? (
          <p className="text-sm text-terminal-muted-foreground">
            No local variables yet.
          </p>
        ) : (
          <table className="w-full text-sm">
            <tbody>
              {entries.map(([name, value]) => (
                <tr
                  className="border-b border-terminal-border last:border-0"
                  key={name}
                >
                  <td className="py-1.5 pr-3 align-top font-mono font-medium text-terminal-foreground">
                    {name}
                  </td>
                  <td className="break-all py-1.5 font-mono text-terminal-muted-foreground">
                    {formatValue(value)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </TabsContent>
      <TabsContent className="min-h-0 flex-1 overflow-auto px-3 py-2" value="stack">
        <CallStackList frames={stack} />
      </TabsContent>
    </Tabs>
  );
}
