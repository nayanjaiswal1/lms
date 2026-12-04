import type { RunResult } from "@/lib/assessments/types";

const MAX_ENTRIES = 20;
const RETRYABLE = new Set(["runtime_error", "tle"]);

export class RunCache {
  private entries = new Map<string, RunResult>();

  get(problemId: string, language: string, code: string): RunResult | undefined {
    return this.entries.get(JSON.stringify([problemId, language, code]));
  }

  set(problemId: string, language: string, code: string, result: RunResult): void {
    if (result.cases.some((c) => RETRYABLE.has(c.status ?? ""))) return;
    this.entries.set(JSON.stringify([problemId, language, code]), result);
    if (this.entries.size > MAX_ENTRIES) this.entries.delete(this.entries.keys().next().value as string);
  }
}
