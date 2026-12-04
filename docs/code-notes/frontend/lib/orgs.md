# frontend/lib/orgs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## assignments.ts

### `export interface MyAssignment {`

One open assignment on the learner's own dashboard.

### `export function formatDue(due: string | null): string {`

"3 Dec 2026", or "No due date".

### `export function dueFromDateInput(day: string): string | null {`

End of the picked calendar day in the browser's timezone, as an ISO instant; null when empty.

### `export function dateInputFromDue(due: string | null): string {`

The yyyy-mm-dd of a stored due instant in the browser's timezone, for a date input.

## pending-invites.ts

### `export function countPendingInvites(`

Counted outside any component so the render-purity lint does not see the clock read.

## reports.ts

### `export interface ReportFilters {`

The report filters, as the page's search params carry them.

### `export function reportQuery(filters: ReportFilters): string {`

Query string (with leading "?", or "") of the filters that are set.

### `export function formatMinutes(seconds: number): string {`

"1h 05m" / "12m"; assessment time is stored in seconds.

### `export function funnelPercent(count: number, enrolled: number): number {`

Share of `enrolled` that reached a funnel stage, 0 when nobody is enrolled.

## retention.ts

### `const RETENTION_OPTIONS: readonly { label: string; value: string }[] = [`

Retention presets for activity and attempt-event history; null keeps everything (the default).

### `export function retentionValue(days: number | null): string {`

The form value for a saved setting. A custom value set through the API still shows as its own option.

## server.ts

### `export async function getCurrentOrgType(): Promise<string | null> {`

The current session's org_type, or null if unset/unauthenticated — feeds TerminologyProvider.

### `export async function getCurrentOrgBranding(): Promise<OrgBranding> {`

The current org's white-label name/logo override, or nulls if unset/unauthenticated — feeds BrandingProvider.

### `export async function getOrgUsage(): Promise<OrgUsage | null> {`

The org's plan and usage against each plan limit, or null when the caller cannot see it.

### `export async function getLearnerReport(filters: ReportFilters): Promise<Page<LearnerRow...`

One keyset page of the org's learner progress table.

### `export async function getReportOptions(): Promise<ReportOptions> {`

The group and course pickers of the learner report.

### `export async function getAssignments(cursor?: string): Promise<Page<Assignment>> {`

One keyset page of the org's course and path assignments with their progress totals.

### `export async function getAssignmentOptions(): Promise<AssignmentOptions> {`

The group, member, course and path pickers of the assign form.

### `export async function getMyAssignments(): Promise<MyAssignment[]> {`

The signed-in learner's open assignments, soonest due first.

### `export async function getOrgDataExports(): Promise<OrgDataExport[]> {`

The org's most recent data exports, newest first.

## sso-providers.ts

### `export const SSO_PROVIDERS: { value: string; label: string; available?: false }[] = [`

`available: false` = no login flow exists yet; shown disabled, and the API refuses it.

### `export function ssoProviderLabel(value: string): string {`

"oidc" -> "OpenID Connect"; unknown values pass through.

## types.ts

### `export interface AdminOrgSummary {`

Platform admin's cross-tenant org picker row — no membership role.

### `export interface BatchInviteResult {`

Response of POST /api/orgs/{id}/invites/batch — invites are queued and emailed async.

### `export interface ScimConfig {`

The org's SCIM endpoint and live token (never the secret, except in the response that creates it).

### `export interface OrgRetention {`

How long activity and attempt-event history is kept; null keeps everything.

## usage.ts

### `limit: number | null;`

null = unlimited

### `const USAGE_WARN_PERCENT = 80;`

Share of the plan limit at which the upgrade banner appears.

### `export function usagePercent(s: UsageStanding): number {`

Whole-number percent of the limit used, capped at 100; 0 when unlimited.

### `export function nearLimit(usage: UsageStanding[]): UsageStanding[] {`

The standings at or over the warning threshold, fullest first.
