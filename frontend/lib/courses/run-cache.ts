import type { RunResult } from "@/lib/assessments/types";

const MAX_ENTRIES = 20;
// These can come from a busy engine rather than from the code, so running again is worth it.
const RETRYABLE = new Set(["runtime_error", "tle"]);

/** Results of earlier sample runs, so running unchanged code costs no request. */
export class RunCache {
  private entries = new Map<string, RunResult>();

  get(problemId: string, language: string, code: string): RunResult | undefined {
    return this.entries.get(JSON.stringify([problemId, language, code]));
  }

  set(problemId: string, language: string, code: string, result: RunResult): void {
    if (result.cases.some((c) => RETRYABLE.has(c.status ?? ""))) return;
    this.entries.set(JSON.stringify([problemId, language, code]), result);
    // A Map keeps insertion order, so the first key is the oldest.
    if (this.entries.size > MAX_ENTRIES) this.entries.delete(this.entries.keys().next().value as string);
  }
}
