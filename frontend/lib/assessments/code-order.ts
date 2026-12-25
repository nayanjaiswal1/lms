export interface CodeBlock {
  id: string;
  text: string;
}

export function orderedBlocks(blocks: CodeBlock[], order: string[]): CodeBlock[] {
  const byId = new Map(blocks.map((b) => [b.id, b]));
  const placed = order.flatMap((id) => {
    const block = byId.get(id);
    byId.delete(id);
    return block ? [block] : [];
  });
  return [...placed, ...byId.values()];
}

export function moveBlock(ids: string[], from: number, to: number): string[] {
  if (from === to || from < 0 || to < 0 || from >= ids.length || to >= ids.length) return ids;
  const next = ids.toSpliced(from, 1);
  next.splice(to, 0, ids[from]);
  return next;
}
