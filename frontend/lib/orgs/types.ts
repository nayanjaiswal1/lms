type OrgStatus =
  | "pending_verification"
  | "onboarding"
  | "active"
  | "suspended"
  | "archived";

export type OrgRole = "owner" | "admin" | "mentor" | "instructor" | "learner";

type MemberStatus = "active" | "suspended" | "removed";

export interface Org {
  id: string;
  slug: string;
  name: string;
  logo_url: string | null;
  description: string | null;
  org_type: string | null;
  status: OrgStatus;
  seat_limit: number | null;
  active_member_count: number;
  onboarding_step: number;
  onboarding_completed_at: string | null;
  activated_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface OrgSummary {
  id: string;
  slug: string;
  name: string;
  role: OrgRole;
}

/** Platform admin's cross-tenant org picker row — no membership role. */
export interface AdminOrgSummary {
  id: string;
  slug: string;
  name: string;
  status: OrgStatus;
  tier_id: string;
}

export interface Member {
  id: string;
  user_id: string;
  name: string;
  email: string;
  avatar_url: string | null;
  role: OrgRole;
  status: MemberStatus;
  joined_at: string;
}

export interface MemberPage {
  members: Member[];
  next_cursor?: string;
}

export interface Invite {
  id: string;
  org_id: string;
  email: string;
  role: OrgRole;
  invited_by: string;
  expires_at: string;
  accepted_at: string | null;
  revoked_at: string | null;
  created_at: string;
  email_status: "pending" | "sent" | "failed";
  email_error?: string | null;
}

export interface InvitePage {
  invites: Invite[];
  next_cursor?: string;
  total: number;
}

interface SkippedInvite {
  email: string;
  reason: "invalid_email" | "duplicate" | "already_member";
}

/** Response of POST /api/orgs/{id}/invites/batch — invites are queued and emailed async. */
export interface BatchInviteResult {
  queued: number;
  job_count: number;
  skipped: SkippedInvite[];
}

export interface Domain {
  id: string;
  org_id: string;
  domain: string;
  verified: boolean;
  verification_method: string | null;
  verification_token: string;
  verified_at: string | null;
  auto_join_enabled: boolean;
  created_at: string;
}

interface AuditLog {
  id: number;
  actor_id: string | null;
  actor_name: string | null;
  actor_email: string | null;
  action: string;
  entity_type: string | null;
  entity_id: string;
  created_at: string;
}

export interface AuditLogPage {
  entries: AuditLog[];
  total: number;
}

export interface OrgAuthConfig {
  org_id: string;
  sso_enabled: boolean;
  sso_provider: string | null;
  password_policy: Record<string, unknown>;
  allowed_domains: string[];
}

export interface OrgSecurityPolicy {
  require_mfa: boolean;
  mfa_grace_days: number;
  mfa_required_since: string | null;
  mfa_deadline: string | null;
  session_max_minutes: number | null;
  session_idle_minutes: number | null;
  ip_allowlist: string[];
  members_without_mfa: number;
  your_ip: string;
}

export interface ScimToken {
  prefix: string;
  created_at: string;
  last_used_at: string | null;
}

/** The org's SCIM endpoint and live token (never the secret, except in the response that creates it). */
export interface ScimConfig {
  base_url: string;
  token: ScimToken | null;
  secret?: string;
}

export interface OrgAIConnectorConfig {
  enabled: boolean;
}

export interface OnboardingState {
  step: number;
  onboarding_completed_at: string | null;
  org: Org | null;
  auth_config: OrgAuthConfig | null;
}

type OrgDataExportStatus = "queued" | "running" | "ready" | "failed" | "expired";

export interface OrgDataExport {
  id: string;
  status: OrgDataExportStatus;
  size_bytes: number | null;
  created_at: string;
  completed_at: string | null;
  expires_at: string | null;
  requested_by_name: string;
  downloadable: boolean;
}

/** How long activity and attempt-event history is kept; null keeps everything. */
export interface OrgRetention {
  history_days: number | null;
}
