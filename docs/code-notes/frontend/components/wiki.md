# frontend/components/wiki

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## wiki-comment-row.tsx

### `export function WikiCommentRow({`

Pure presentational row — no hooks of its own. Reply/edit "open" state and
form submission both live in the parent panel, kept to its 2-useState
budget by collapsing reply+edit into one `activeAction` value; `pending`
(a third value, not a third hook) disables every action here while any
comment mutation in the thread is in flight.

## wiki-comments-panel.tsx

### `const [pending, setPending] = useState(false);`

One shared busy flag rather than per-comment state — simplest way to
block a double-submit (new comment, reply, edit, or delete firing twice
before the first request returns) without a state entry per comment.

## wiki-editor.tsx

### `const WikiEditorInner = dynamic(`

TipTap is a heavy client-only dependency — dynamically imported per
frontend/CLAUDE.md's "Heavy Dependencies" rule (same treatment as Monaco).

## wiki-sidebar-drawer.tsx

### `export function WikiSidebarDrawer({ currentTitle, ...treeProps }: WikiSidebarDrawerProp...`

Mobile equivalent of WikiSidebarTree — same right-anchored drawer shell as
components/courses/course-sidebar-drawer.tsx. WikiSidebarTree itself stays
visible unconditionally on lg+ via the wrapping div in each wiki page.

## wiki-sidebar-tree.tsx

### `onNavigate?: () => void;`

Closes the mobile drawer after a page link is clicked.

## wiki-tree-node.tsx

### `depth: number;`

ancestor slugs, not including this node

### `onNavigate?: () => void;`

Closes the mobile drawer after a page link is clicked.

### `<div className="flex shrink-0 items-center gap-0.5">`

Always rendered, not group-hover-gated — hover has no equivalent
on touch devices, which would make these controls unreachable there.
