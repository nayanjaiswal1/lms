// LeetCode sync — the link/import schemas (shared by the forms and the server actions, mirroring
// backend/internal/leetcode) and the API shapes of /api/leetcode.

import { z } from "zod";

export const LEETCODE_PROFILE_URL = "https://leetcode.com/u/";
const SESSION_PREFIX = "LEETCODE_SESSION=";

export const leetcodeLinkSchema = z.object({
  username: z
    .string()
    .trim()
    .regex(/^[A-Za-z0-9._-]{1,40}$/, "Use your LeetCode username: up to 40 letters, digits, '.', '_' or '-'."),
});
export type LeetcodeLinkInput = z.infer<typeof leetcodeLinkSchema>;

export const leetcodeImportSchema = z.object({
  session: z
    .string()
    .trim()
    .transform((s) => (s.startsWith(SESSION_PREFIX) ? s.slice(SESSION_PREFIX.length) : s))
    .pipe(z.string().regex(/^[A-Za-z0-9._-]{20,4096}$/, "Paste only the value of the LEETCODE_SESSION cookie.")),
});
export type LeetcodeImportInput = z.input<typeof leetcodeImportSchema>;

export interface LeetcodeAccount {
  username: string;
  linked_at: string;
  last_synced_at: string | null;
  last_full_import_at: string | null;
  last_marked: number;
  last_error: string | null;
}

export interface LeetcodeSyncResult {
  checked: number;
  marked: number;
  account: LeetcodeAccount;
}

/** Toast copy for a finished sync. */
export function syncSummary({ checked, marked }: LeetcodeSyncResult): string {
  if (marked === 0) return `Up to date: all ${checked} solved problems LeetCode reported are already marked.`;
  return `Marked ${marked} newly solved problem${marked === 1 ? "" : "s"} done on your sheets.`;
}
