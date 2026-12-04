# frontend/app/(app)/groups

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `interface UpdateGroupInput {`

PATCH replaces name, description, level label and dates in one write.

### `export async function importParseAction(`

─── Bulk student import ────────────────────────────────────────────────────

### `export async function getImportJobStatusAction(groupId: string, jobId: string): Promise...`

getImportJobStatusAction lets the bulk-import dialog check on a running
job without a full page navigation — the wizard fetches this once up
front (server-rendered) and again on demand via a "Check status" click.

### `export async function listGroupInvitationsAction(groupId: string, cursor: string): Prom...`

─── Group invitations ──────────────────────────────────────────────────────
listGroupInvitationsAction loads the next (older) page of the invite history dialog.

### `interface EnterOfflineTestScoresInput {`

─── Classroom Test Assessment Engine ───────────────────────────────────────

### `max_score: number;`

YYYY-MM-DD

### `template_id?: string;`

Reusable template (see createTestTemplateAction) this test was created
from, if the teacher picked one — purely informational, doesn't change
test_name/max_score, which are still sent explicitly above.

## page.tsx

### `const canManage = permissions.includes(PERMISSIONS.GROUPS.MANAGE);`

Managers see and edit the whole hierarchy; mentors only the groups they mentor (and their sub-groups).

### `const shown = filter ? scoped.filter(matches[filter]) : scoped;`

Stats always describe the full set; the filter only narrows the list below.

### `const tree = buildGroupTree(shown);`

A filter shows only matching groups, so their parents are dropped from the
tree: matches then list as roots rather than disappear.
