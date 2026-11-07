import type { CallNode } from "@/lib/algo-visualizer/core/call-stack";
import { cn } from "@/lib/utils";

const GAP_X = 64;
const GAP_Y = 56;
const RADIUS = 18;
const PAD = 28;
const MAX_FUNC = 12;

interface CallStackViewProps {
  nodes: CallNode[];
}

interface Placed extends CallNode {
  x: number;
  y: number;
}

// Leaves take consecutive columns, a parent sits centred over its children, depth sets the row.
function layout(nodes: CallNode[]): Placed[] {
  const kids = new Map<number | null, CallNode[]>();
  for (const n of nodes)
    kids.set(n.parentId, [...(kids.get(n.parentId) ?? []), n]);
  const placed: Placed[] = [];
  let column = 0;
  function place(n: CallNode, depth: number): number {
    const children = kids.get(n.id) ?? [];
    let x = column++;
    if (children.length > 0) {
      column--;
      const xs = children.map((c) => place(c, depth + 1));
      x = (xs[0] + xs[xs.length - 1]) / 2;
    }
    placed.push({ ...n, x: PAD + x * GAP_X, y: PAD + depth * GAP_Y });
    return x;
  }
  for (const root of kids.get(null) ?? []) place(root, 0);
  return placed;
}

function short(name: string): string {
  return name.length > MAX_FUNC ? `${name.slice(0, MAX_FUNC - 1)}…` : name;
}

export function CallStackView({ nodes }: CallStackViewProps) {
  const placed = layout(nodes);
  if (placed.length === 0) return null;
  const byId = new Map(placed.map((p) => [p.id, p]));
  const width = Math.max(...placed.map((p) => p.x)) + PAD + GAP_X / 2;
  const height = Math.max(...placed.map((p) => p.y)) + PAD + 14;
  return (
    <div className="flex flex-col gap-2">
      <div className="flex-between">
        <p className="font-mono text-xs font-semibold text-foreground">
          recursion tree
        </p>
        <span className="text-xs text-muted-foreground">
          {nodes.length} calls
        </span>
      </div>
      <div className="overflow-auto">
        <svg
          aria-label="Recursion tree"
          className="mx-auto"
          height={height}
          width={width}
        >
          {placed.map((p) => {
            const parent =
              p.parentId === null ? undefined : byId.get(p.parentId);
            return parent ? (
              <line
                className="stroke-border"
                key={`e${p.id}`}
                strokeWidth={2}
                x1={parent.x}
                x2={p.x}
                y1={parent.y + RADIUS}
                y2={p.y - RADIUS}
              />
            ) : null;
          })}
          {placed.map((p) => (
            <g key={p.id}>
              <circle
                className={cn(
                  "transition-colors duration-normal",
                  p.active
                    ? "fill-primary stroke-primary"
                    : "fill-card stroke-border",
                )}
                cx={p.x}
                cy={p.y}
                r={RADIUS}
                strokeWidth={2}
              />
              <text
                className={cn(
                  "font-mono text-xs font-semibold",
                  p.active ? "fill-primary-foreground" : "fill-foreground",
                )}
                dominantBaseline="central"
                textAnchor="middle"
                x={p.x}
                y={p.y}
              >
                {p.args || "·"}
              </text>
              <text
                className="fill-muted-foreground font-mono text-xs"
                textAnchor="middle"
                x={p.x}
                y={p.y + RADIUS + 12}
              >
                {short(p.func)}
              </text>
            </g>
          ))}
        </svg>
      </div>
    </div>
  );
}
