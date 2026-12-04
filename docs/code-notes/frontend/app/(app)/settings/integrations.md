# frontend/app/(app)/settings/integrations

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function disconnectGitlabAction(): Promise<ActionResult<undefined>> {`

─── GitLab: personal connection (any org member) ────────────────────────────

### `interface GitlabInstallationPutResponse {`

─── GitLab: org installation pool (admin-only) ───────────────────────────────

### `id?: string;`

Present when auth_kind="pat": the install completed synchronously.

### `authorize_url?: string;`

Present when auth_kind="oauth": redirect the admin's browser here next.

### `function revalidateLeetcode() {`

─── LeetCode sync (marks solved problems done on every path) ────────────────

### `export async function importLeetcodeAction(input: LeetcodeImportInput): Promise<ActionR...`

The session cookie passes straight through to the backend, which uses it once; nothing here keeps it.

## page.tsx

### `interface GitlabStatusResponse {`

GET /api/gitlab/status's real response shape (backend gitlab.StatusView) —
always 200, an empty installations array and Connected:false on connection
when nothing is set up yet.

### `const canTrackPaths = (await getMyPermissions()).includes(PERMISSIONS.CONTENT.PATHS);`

The LeetCode card writes path progress, so it needs content.paths like the backend route.
