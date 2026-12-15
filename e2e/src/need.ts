import { test } from '@playwright/test';

export function need<T>(value: T | null | undefined, reason: string): T {
  if (value === null || value === undefined) {
    test.skip(true, reason);
    throw new Error(reason);
  }
  return value;
}
