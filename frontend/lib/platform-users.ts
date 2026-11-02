export const USER_SEARCH_MIN_CHARS = 2;
export const USER_BULK_MAX = 200;
export const TIER_REASON_MAX = 500;

export interface PlatformUser {
  id: string;
  email: string;
  name: string;
  tier_id: string;
  tier_name: string;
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

/** Cap check for the bulk toolbar: the first `USER_BULK_MAX` ids, and whether any were dropped. */
export function capSelection(ids: Iterable<string>): { ids: string[]; capped: boolean } {
  const all = Array.from(ids);
  return { ids: all.slice(0, USER_BULK_MAX), capped: all.length > USER_BULK_MAX };
}
