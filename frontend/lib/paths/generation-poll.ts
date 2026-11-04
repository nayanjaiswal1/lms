const BASE_DELAY_MS = 3_000;
const MAX_DELAY_MS = 30_000;

/** Give up polling a generating roadmap after this long (WCAG 2.2.1: no endless auto-refresh). */
export const POLL_TOTAL_MS = 10 * 60_000;

/** Wait before refresh number `attempt` (0-based): 3s, 6s, 12s, 24s, then 30s. */
export function pollDelay(attempt: number): number {
  return Math.min(BASE_DELAY_MS * 2 ** attempt, MAX_DELAY_MS);
}
