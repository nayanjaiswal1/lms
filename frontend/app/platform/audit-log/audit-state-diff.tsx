interface AuditStateDiffProps {
  before: Record<string, unknown> | null;
  after: Record<string, unknown> | null;
}

function StateBlock({ label, state }: { label: string; state: Record<string, unknown> }) {
  return (
    <div className="min-w-0 flex-1">
      <p className="text-xs font-medium text-muted-foreground">{label}</p>
      <pre className="mt-1 max-h-40 overflow-auto whitespace-pre-wrap break-all rounded-md bg-muted p-2 font-mono text-xs text-foreground">
        {JSON.stringify(state, null, 2)}
      </pre>
    </div>
  );
}

/** Before/after state of one audit row, collapsed until asked for; nothing renders when the row recorded neither. */
export function AuditStateDiff({ before, after }: AuditStateDiffProps) {
  if (!before && !after) return null;
  return (
    <details className="mt-2">
      <summary className="touch-target cursor-pointer text-xs text-muted-foreground">Details</summary>
      <div className="mt-2 flex flex-col gap-3 sm:flex-row">
        {before && <StateBlock label="Before" state={before} />}
        {after && <StateBlock label="After" state={after} />}
      </div>
    </details>
  );
}
