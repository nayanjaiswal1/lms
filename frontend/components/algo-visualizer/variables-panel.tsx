interface VariablesPanelProps {
  locals: Record<string, unknown>;
}

// Instances arrive as `{ __class__, ...fields }` (see cloneValue in core/values.ts).
function formatInstance({ __class__: cls, ...fields }: Record<string, unknown>): string {
  return `${String(cls)}(${Object.entries(fields).map(([k, x]) => `${k}=${formatValue(x)}`).join(", ")})`;
}

function formatValue(v: unknown): string {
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

export function VariablesPanel({ locals }: VariablesPanelProps) {
  const entries = Object.entries(locals);
  return (
    <div className="card-base h-full overflow-auto">
      <p className="section-title mb-2">Variables</p>
      {entries.length === 0 ? (
        <p className="text-sm text-muted-foreground">No local variables yet.</p>
      ) : (
        <div className="table-responsive">
          <table className="w-full text-sm">
            <tbody>
              {entries.map(([name, value]) => (
                <tr className="whitespace-nowrap border-b border-border last:border-0" key={name}>
                  <td className="py-1.5 pr-3 font-mono font-medium text-foreground">{name}</td>
                  <td className="py-1.5 font-mono text-muted-foreground">{formatValue(value)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
