# frontend/lib/auth

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## permission-codes.ts

### `APPROVE:          "content.approve",`

Approve or reject imported course releases before learners are served them.

### `VIEW_REPORTS:       "admin.view_reports",`

Learner progress reports and their CSV export (/org/reports).

### `MANAGE_ASSIGNMENTS: "admin.manage_assignments",`

Assign courses/paths to groups or people with due dates (/org/assignments).

### `MANAGE_SECURITY:    "admin.manage_security",`

Owner-only: domains, sign-in, integrations, activation (org_owner role).

### `CREATE:  "projects.create",`

Project Workspace (corporate-style project lifecycle) — distinct from
the GitLab-assignment VIEW/MANAGE pair above. CREATE grants workspace
creation (becomes owner); OVERSEE lets tenant_admin act as owner on
every workspace in the org without being a member (see 02-auth-security.md §1).

### `LABAUTHOR: {`

Lab-authoring engine (composed labs: block library + recipes). Publishing a
built lab reuses COURSES.PUBLISH.

### `export const ACCESS = {`

Any-of permission sets shared by a nav item and the server guard on the page
it links to, so the two cannot disagree. Mirror the backend route gates.

### `LABS:     [PERMISSIONS.COURSES.EDIT, PERMISSIONS.LABAUTHOR.COMPOSE],`

Labs catalog is author-only; learners reach labs via courses/paths/assignments.

## permission-filter.ts

### `export interface PermissionGated {`

Pure any-of permission checks shared by every nav surface (lib/nav.ts, org
settings nav) so the filter semantics live in one place.

## personas.test.ts

### `const ROLES = {`

Only the persona marker codes per role are copied from
backend/internal/authz/testdata/role_matrix.golden.json (the authoritative
role matrix); the rest of each role's list is irrelevant here. Re-copy when
that file changes.

## personas.ts

### `const PERSONAS = {`

A persona is a dashboard "lens", derived only from permission codes (never
role names). Order below is resolution priority, highest first.

### `export type ResolvedPersona = Persona | "viewer";`

Read-only fallback for users holding no persona marker (courses only).
