export interface FieldChange {
  field: string;
  before: string;
  after: string;
}

const HIDDEN_FIELDS = new Set(["id", "org_id", "user_id", "created_at", "updated_at"]);
const ISO_DATE = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/;
const MAX_VALUE = 120;

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function formatStateValue(value: unknown): string | null {
  if (value === null || value === undefined || value === "") return null;
  if (typeof value === "string") {
    if (value.startsWith("0001-01-01")) return null;
    if (ISO_DATE.test(value)) {
      const date = new Date(value);
      if (!Number.isNaN(date.getTime())) return date.toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" });
    }
    return value.length > MAX_VALUE ? `${value.slice(0, MAX_VALUE)}…` : value;
  }
  if (typeof value === "number" || typeof value === "boolean") return String(value);
  if (Array.isArray(value) && value.length === 0) return null;
  if (isRecord(value) && Object.keys(value).length === 0) return null;
  const json = JSON.stringify(value);
  return json.length > MAX_VALUE ? `${json.slice(0, MAX_VALUE)}…` : json;
}

function fieldLabel(key: string): string {
  const words = key.replace(/_/g, " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

export function stateChanges(before: unknown, after: unknown): FieldChange[] {
  const b = isRecord(before) ? before : {};
  const a = isRecord(after) ? after : {};
  const keys = [...new Set([...Object.keys(a), ...Object.keys(b)])].filter((k) => !HIDDEN_FIELDS.has(k));
  const changes: FieldChange[] = [];
  for (const key of keys) {
    const was = formatStateValue(b[key]);
    const now = formatStateValue(a[key]);
    if (was === now) continue;
    changes.push({ field: fieldLabel(key), before: was ?? "—", after: now ?? "—" });
  }
  return changes;
}
