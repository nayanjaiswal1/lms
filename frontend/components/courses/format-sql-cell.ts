import type { SqlValue } from "sql.js";

export function formatSqlCell(value: SqlValue): string {
  if (value === null) return "NULL";
  if (value instanceof Uint8Array) return "[blob]";
  return String(value);
}
