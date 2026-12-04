# frontend/app/(app)/org/settings/integrations

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `async function fetchGitlabOrgConfig(): Promise<GitlabOrgConfig> {`

GET /api/gitlab/org-config 404s (ErrNotFound) for an org that's never set
a policy — normalized to the column's own default here rather than
throwing to error.tsx, matching org/settings/page.tsx's fetchOrg
try/catch pattern.
