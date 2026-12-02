export const USER_SEARCH_MIN_CHARS = 2;
export const USER_BULK_MAX = 200;
export const TIER_REASON_MAX = 500;
// Mirrors auth.MinLoginSessions / auth.MaxLoginSessions in the backend.
export const SESSION_LIMIT_MIN = 1;
export const SESSION_LIMIT_MAX = 100;

export interface PlatformUser {
  id: string;
  email: string;
  name: string;
  tier_id: string;
  tier_name: string;
  /** null = the user follows their plan's device limit. */
  session_limit_override: number | null;
}

export interface TierChange {
  old_tier_id: string;
  new_tier_id: string;
  old_tier_name: string;
  new_tier_name: string;
  reason: string;
  changed_by_name: string;
  changed_at: string;
}

/** Device-limit input: blank means "use the plan" (null); undefined means invalid. */
export function parseSessionLimit(raw: string): number | null | undefined {
  if (raw.trim() === "") return null;
  const n = Number(raw);
  return Number.isInteger(n) && n >= SESSION_LIMIT_MIN && n <= SESSION_LIMIT_MAX ? n : undefined;
}

/** Cap check for the bulk toolbar: the first `USER_BULK_MAX` ids, and whether any were dropped. */
export function capSelection(ids: Iterable<string>): { ids: string[]; capped: boolean } {
  const all = Array.from(ids);
  return { ids: all.slice(0, USER_BULK_MAX), capped: all.length > USER_BULK_MAX };
}

export const STATUS_REASON_MAX = 500;

export interface UserPasskey {
  id: string;
  nickname: string;
  created_at: string;
  last_used_at: string | null;
}

export interface UserMembership {
  org_id: string;
  org_name: string;
  role: string;
  status: string;
  joined_at: string;
}

export interface UserAuthEvent {
  event: string;
  ip: string | null;
  ts: string;
}

/** `GET /api/admin/platform/users/{id}`: the owner's support view of one account. */
export interface PlatformUserDetail {
  id: string;
  email: string;
  name: string;
  platform_role: string;
  status: "active" | "suspended" | "deactivated";
  status_reason: string | null;
  status_changed_at: string | null;
  email_verified: boolean;
  tier_id: string;
  created_at: string | null;
  last_active_at: string | null;
  active_sessions: number;
  mfa: { enabled: boolean; recovery_codes_remaining: number };
  passkeys: UserPasskey[];
  memberships: UserMembership[];
  tier_history: TierChange[];
  auth_events: UserAuthEvent[];
}

/** An account that asked for deletion; erasure is immediate, so only the id and time remain. */
export interface ErasedAccount {
  id: string;
  erased_at: string;
}
