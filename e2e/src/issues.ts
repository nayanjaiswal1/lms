import type { TestDetails } from '@playwright/test';

const ISSUES_URL = 'https://github.com/nayanjaiswal1/lms/issues';

export const OPEN_ISSUES: ReadonlySet<number> = new Set([561, 562, 563, 564, 594, 661]);

export function issue(...numbers: number[]): TestDetails {
  return {
    tag: numbers.map((n) => `@issue-${n}`),
    annotation: numbers.map((n) => ({ type: 'issue', description: `${ISSUES_URL}/${n}` })),
  };
}

export const STILL_OPEN = 'still-open';

export function stillOpen(n: number, part: string): TestDetails {
  return details(issue(n), { annotation: { type: STILL_OPEN, description: part } });
}

export function stillOpenParts(annotations: ReadonlyArray<{ type: string; description?: string }>): string[] {
  return annotations.flatMap((a) => (a.type === STILL_OPEN && a.description ? [a.description] : []));
}

export function issueNumbers(annotations: ReadonlyArray<{ type: string; description?: string }>): number[] {
  return annotations
    .flatMap((a) => (a.type === 'issue' && a.description?.startsWith(ISSUES_URL) ? [Number(a.description.slice(ISSUES_URL.length + 1))] : []));
}

export function details(...parts: TestDetails[]): TestDetails {
  const list = <T>(value: T | T[] | undefined): T[] => (value === undefined ? [] : Array.isArray(value) ? value : [value]);
  return {
    tag: parts.flatMap((p) => list(p.tag)),
    annotation: parts.flatMap((p) => list(p.annotation)),
    lock: parts.flatMap((p) => list(p.lock)),
  };
}
