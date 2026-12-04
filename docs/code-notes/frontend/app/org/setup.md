# frontend/app/org/setup

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function saveStep1Action(`

─── Step 1 — Identity (name, slug, description) ──────────────────────────────

### `export async function saveStep2Action(`

─── Step 2 — Authentication (allowed domains, SSO) ──────────────────────────

### `export async function saveStep3Action(`

─── Step 3 — Plan & Limits (seat limit) ─────────────────────────────────────

### `export async function saveStep4Action(`

─── Step 4 — Team (invite members) ──────────────────────────────────────────

### `const invites: { email: string; role: string }[] = [];`

Collect invite rows: invite_email_0, invite_role_0, invite_email_1, …

### `const errors: string[] = [];`

Send each invite; collect errors

### `const result = await patchOnboarding(orgId, { step: 4 });`

Mark onboarding step 4 complete, then go live. Activation is owner-only
(admin.manage_security); the setup flow is only offered to owners.

### `const activated = await apiAction("POST", '/api/orgs/${orgId}/activate', {});`

An owner's activation is queued for platform approval (202) and an identical
pending one answers 409; both land on settings, where the pending request shows.

## page.tsx

### `const STEPS = ["Identity", "Authentication", "Plan & Limits", "Team"] as const;`

─── Progress indicator ───────────────────────────────────────────────────────

### `interface OrgSetupPageProps {`

─── Page ─────────────────────────────────────────────────────────────────────

## step-1-identity.tsx

### `const SLUG_RE = /^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/;`

─── Schema ───────────────────────────────────────────────────────────────────

### `interface Step1IdentityProps {`

─── Props ────────────────────────────────────────────────────────────────────

### `export function Step1Identity({ orgId, org }: Step1IdentityProps) {`

─── Component ────────────────────────────────────────────────────────────────

## step-3-plan.tsx

### `const schema = z.object({`

─── Schema ───────────────────────────────────────────────────────────────────

## step-4-team.tsx

### `const ROLE_OPTIONS: { value: OrgRole; label: string }[] = [`

─── Role options ──────────────────────────────────────────────────────────────

### `interface InviteRow {`

─── Types ────────────────────────────────────────────────────────────────────

### `interface Step4TeamProps {`

─── Component ────────────────────────────────────────────────────────────────
