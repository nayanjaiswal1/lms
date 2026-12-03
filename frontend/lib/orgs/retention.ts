/** Retention presets for activity and attempt-event history; null keeps everything (the default). */
export const RETENTION_OPTIONS: readonly { label: string; value: string }[] = [
  { label: "Keep forever", value: "keep" },
  { label: "90 days", value: "90" },
  { label: "180 days", value: "180" },
  { label: "1 year", value: "365" },
  { label: "2 years", value: "730" },
  { label: "5 years", value: "1825" },
];

/** The form value for a saved setting. A custom value set through the API still shows as its own option. */
export function retentionValue(days: number | null): string {
  return days === null ? "keep" : String(days);
}

export function retentionOptions(days: number | null): readonly { label: string; value: string }[] {
  const v = retentionValue(days);
  return RETENTION_OPTIONS.some((o) => o.value === v) ? RETENTION_OPTIONS : [...RETENTION_OPTIONS, { label: `${v} days`, value: v }];
}

export function retentionDays(value: string): number | null {
  return value === "keep" ? null : Number(value);
}
