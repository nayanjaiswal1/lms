# frontend/app/(app)/groups/[groupId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## add-people-panel.tsx

### `function parseNewInviteQuery(query: string): { fullName: string; email: string } | null {`

parseNewInviteQuery pulls a name + email out of one free-typed line, e.g.
"Ravi Kumar ravi@domain" or just "ravi@domain" (name falls back
to the email's local part). Returns null when the text has no email at all.

### `function useAddPeopleForm() {`

useAddPeopleForm owns search text, the checked rows, each row's picked
role, and submit-in-flight — kept in one hook so the component stays
within the 2-useState limit.

### `const [query, setQuery] = useQueryState("q", { defaultValue: "" });`

Top-bar search drives this list (`?q=`).

### `onInteractOutside={(e) => {`

Non-modal: the top-bar search must stay usable while this is open.

## bulk-import-panel.tsx

### `async function goToProgress(newJobId: string) {`

Import just started: put its job id in the URL, then force the server
component to re-render so it fetches the initial job/report status —
nuqs updates the URL shallowly and won't refetch on its own.

## group-breadcrumb.tsx

### `trail: GroupTrailItem[];`

Root-to-current chain; the last entry is the group being viewed.

### `export function GroupBreadcrumb({ trail, rootLabel, testsLabel }: Props) {`

Renders the "Groups / parent / … / group / tab" trail for every route under
this layout, derived from the URL and the parent chain fetched once by the
layout. The one route this can't label (tests/[testId], which needs the
test's own title) renders its own Breadcrumb from the page instead — see
group-name-context.tsx.

### `const items: BreadcrumbItem[] = [`

page renders its own trail with the test title

### `}`

only remaining case: segments[1] === "new"

## group-name-context.tsx

### `const GroupNameContext = createContext<string | null>(null);`

Layout.tsx already fetches the group (name included) for the header,
so this context threads that name down to the one deep page (tests/[testId])
that needs it for its own breadcrumb, instead of re-fetching the group there.

## invite-history.tsx

### `function groupByJob(invitations: GroupInvitation[]): GroupInvitation[][] {`

groupByJob clusters invitations sent by the same batch_import job (a bulk
Excel import, or a single "invite new" — both run through that job) into
one unit. Invitations with no job on record (e.g. the legacy direct-invite
endpoint) each get their own single-item group. Groups sort by their most
recently invited member.

## layout.tsx

### `function parentChain(all: Group[], leaf: Group): GroupTrailItem[] {`

Root-to-leaf chain built from the flat list, which carries the viewer's
ancestors even when they hold no access to them.
