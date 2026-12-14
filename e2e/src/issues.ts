import type { TestDetails } from '@playwright/test';

const ISSUES_URL = 'https://github.com/nayanjaiswal1/lms/issues';

export const OPEN_ISSUES: ReadonlySet<number> = new Set([560, 561, 562, 563, 564, 581, 593, 594, 642, 661]);

export function issue(...numbers: number[]): TestDetails {
  return {
    tag: numbers.map((n) => `@issue-${n}`),
    annotation: numbers.map((n) => ({ type: 'issue', description: `${ISSUES_URL}/${n}` })),
  };
}

export function issueNumbers(annotations: ReadonlyArray<{ type: string; description?: string }>): number[] {
  return annotations
    .filter((a) => a.type === 'issue' && a.description?.startsWith(ISSUES_URL))
    .map((a) => Number(a.description!.slice(ISSUES_URL.length + 1)));
}

export function details(...parts: TestDetails[]): TestDetails {
  const list = <T>(value: T | T[] | undefined): T[] => (value === undefined ? [] : Array.isArray(value) ? value : [value]);
  return {
    tag: parts.flatMap((p) => list(p.tag)),
    annotation: parts.flatMap((p) => list(p.annotation)),
    lock: parts.flatMap((p) => list(p.lock)),
  };
}
