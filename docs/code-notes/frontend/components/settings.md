# frontend/components/settings

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## ai-connector-nudge.tsx

### `export function AIConnectorNudge({ hasConnection }: AIConnectorNudgeProps) {`

A one-click nudge for students who have never connected an AI: the pill copies a setup prompt for their AI tool (same button as Settings →
Integrations). Only relevant when the org has the AI Connector feature on
(AccessGate) and the student hasn't connected one yet. Dismissal is
per-render only (no persistence) — it naturally stops showing the moment
the student actually connects, which is the state that matters; a
localStorage-backed "never show again" would need a client-only read that
mismatches server-rendered HTML on first paint, not worth it for a nudge.

## ai-consent-card.tsx

### `export function AiConsentCard({ initialConsent }: AiConsentCardProps) {`

Per-user consent for sending diary and capture content to the AI provider
(DPDP s.6). Off by default; diary AI tools and captures refuse without it.

## change-password-card.tsx

### `const SERVER_FIELDS = { current_password: "currentPassword", new_password: "newPassword...`

Backend field keys -> form field names.

## format-optional-date.ts

### `export function formatOptionalDate(iso: string | null | undefined): string {`

Locale date for an optional API timestamp; "Never" when the field is unset.

## gitlab-connection-manager.tsx

### `async function handleDisconnect() {`

Full page navigation to the OAuth-redirect route (like
social-login-buttons.tsx's Google/GitHub buttons) — a raw <a>, not
next/link. Same-origin /api/... so it rides next.config.ts's rewrites()
proxy to the backend instead of a cross-site NEXT_PUBLIC_API_URL fetch
(SameSite=Lax would drop the auth cookie cross-site).

## gitlab-installation-form.tsx

### `personalAccessToken: z.string(),`

Plain (non-optional) strings, not `.optional().default("")` — that pair
makes z.infer's input type differ from its output type (input optional,
output required), which zodResolver's Resolver<TFieldValues> can't
reconcile with useForm<InstallFormData>. defaultValues below already
supplies "" for each, and superRefine enforces which ones are truly
required per authKind.

## leetcode-import-form.tsx

### `export function LeetcodeImportForm() {`

One-shot full-history import with the user's LEETCODE_SESSION cookie. The field is a password input,
is cleared after every attempt, and the backend uses the value once without storing it.

## leetcode-link-form.tsx

### `defaultUsername?: string;`

The linked username when changing it; empty when linking for the first time.

### `export function LeetcodeLinkForm({ defaultUsername = "", onDone }: LeetcodeLinkFormProp...`

Links a LeetCode username and imports its recent solves.

## leetcode-sync-card.tsx

### `export function LeetcodeSyncCard({ account }: LeetcodeSyncCardProps) {`

Settings card: link a LeetCode account so problems solved there are marked done on every path.

## mcp-connections-manager.tsx

### `const [revokeTargets, setRevokeTargets] = useState<McpConnection[]>([]);`

Connections queued for the confirm dialog: one (row menu) or the checked set (bulk bar).

### `const liveSelected = connections.filter((c) => selected.has(c.id));`

Drop ids that no longer exist (revoked, or the list refreshed) so the count never goes stale.

## mcp-onboard-button.tsx

### `export function McpOnboardButton({ className }: McpOnboardButtonProps) {`

No client lets a pasted message silently add a connector: granting account
access stays a manual consent step. So the user pastes one line into their
AI coding tool, which fetches the full instructions from /agent-setup.md,
registers the server itself and hands the OAuth approval back to the user.

## mfa-recovery-regenerate.tsx

### `export function MfaRecoveryRegenerate({ onDone }: MfaRecoveryRegenerateProps) {`

Issues a fresh recovery-code set (old ones stop working). The new codes are
shown once, here, and dropped from state when the user continues.

## nominee-card.tsx

### `export function NomineeCard({ nominee }: NomineeCardProps) {`

Nominee who may exercise the user's data rights on their behalf (DPDP s.14).
Saving all three fields blank clears the nominee.

## passkey-manager.tsx

### `type ActiveDialog =`

Rename and delete are mutually exclusive dialogs, so one discriminated-union
state slot covers both — keeps this component at 2 useState calls total.

### `const finish = await registerPasskeyFinishAction(`

Backend defaults to "Passkey" — renaming afterward is one click away.

### `key={dialog?.type === "rename" ? dialog.credential.id : "none"}`

Remounts fresh whenever the target changes, so the input's initial
value always starts at that credential's current nickname.

## privacy-settings.tsx

### `if (result?.error) {`

A successful call redirects server-side and never returns here.

## view-as-history-card.tsx

### `export function ViewAsHistoryCard({ entries }: { entries: ViewAsHistoryEntry[] }) {`

Past times platform support viewed this account read-only. Hidden when there are none.
