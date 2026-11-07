// Instances arrive as `{ __class__, ...fields }` (see cloneValue in core/values.ts).
function formatInstance({ __class__: cls, ...fields }: Record<string, unknown>): string {
  return `${String(cls)}(${Object.entries(fields).map(([k, x]) => `${k}=${formatValue(x)}`).join(", ")})`;
}

export function formatValue(v: unknown): string {
  switch (typeof v) {
    case "string":
      return `'${v}'`;
    case "boolean":
      return v ? "True" : "False";
    case "number":
    case "bigint":
      return String(v);
    case "undefined":
      return "None";
    case "object":
      if (v === null) return "None";
      if (Array.isArray(v)) return `[${v.map(formatValue).join(", ")}]`;
      return formatInstance(v as Record<string, unknown>);
    default:
      return `<${typeof v}>`;
  }
}
