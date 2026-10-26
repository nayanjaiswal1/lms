// The panels docked to the viewport's bottom and right edges (LabFixedConsole). Panels on the same
// edge stack in the order they first docked; each edge's total size is published on <html> as
// --lab-console-bottom / --lab-console-right so the page can scroll its content out from under them.

export type DockEdge = "bottom" | "right";

interface Dock {
  edge: DockEdge;
  size: number;
  order: number;
}

const docks = new Map<string, Dock>();
const listeners = new Set<() => void>();
let nextOrder = 0;

const EDGE_VARS: Record<DockEdge, string> = { bottom: "--lab-console-bottom", right: "--lab-console-right" };

function publish(): void {
  const root = document.documentElement;
  for (const edge of Object.keys(EDGE_VARS) as DockEdge[]) {
    const total = [...docks.values()].filter((d) => d.edge === edge).reduce((sum, d) => sum + d.size, 0);
    if (total > 0) root.style.setProperty(EDGE_VARS[edge], `${total}px`);
    else root.style.removeProperty(EDGE_VARS[edge]);
  }
  for (const l of listeners) l();
}

/**
 * Docks (or re-sizes / re-edges) panel id; a no-op when nothing changed, so it is safe to call every render.
 * A panel moved to another edge stacks outermost there, like a newly docked one.
 */
export function setDock(id: string, edge: DockEdge, size: number): void {
  const prev = docks.get(id);
  if (prev && prev.edge === edge && prev.size === size) return;
  docks.set(id, { edge, size, order: prev && prev.edge === edge ? prev.order : nextOrder++ });
  publish();
}

export function removeDock(id: string): void {
  if (docks.delete(id)) publish();
}

export function subscribeDocks(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** How far panel id sits from its edge: the summed sizes of panels docked to that edge before it. */
export function dockOffset(id: string): number {
  const me = docks.get(id);
  if (!me) return 0;
  let offset = 0;
  for (const d of docks.values()) {
    if (d.edge === me.edge && d.order < me.order) offset += d.size;
  }
  return offset;
}
