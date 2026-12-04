const BASE_DELAY_MS = 3_000;
const MAX_DELAY_MS = 30_000;

export const POLL_TOTAL_MS = 10 * 60_000;

export function pollDelay(attempt: number): number {
  return Math.min(BASE_DELAY_MS * 2 ** attempt, MAX_DELAY_MS);
}
