/** DOM id of a path item's row: the anchor the finder links to (`/paths/<slug>#<id>`) and the split view scrolls to. */
export function pathRowId(itemId: string): string {
  return `path-row-${itemId}`;
}
