function RowSample({ label, rows }: { label: string; rows: string[][] }) {
  return (
    <figure className="flex min-w-0 flex-col gap-1">
      <figcaption className="text-xs font-medium text-muted-foreground">{label}</figcaption>
      {rows.length === 0 ? (
        <p className="text-xs text-muted-foreground">No rows</p>
      ) : (
        <div className="overflow-x-auto rounded border border-border">
          <table className="w-full font-mono text-xs">
            <tbody>
              {rows.map((row, i) => (
                <tr className="border-b border-border last:border-0" key={i}>
                  {row.map((cell, j) => (
                    <td className="whitespace-nowrap px-2 py-1" key={j}>
                      {cell}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </figure>
  );
}

export function SqlResultCompare({ expected, actual }: { expected: string[][]; actual: string[][] }) {
  return (
    <div className="mt-2 grid gap-3 sm:grid-cols-2">
      <RowSample label="Expected (first rows)" rows={expected} />
      <RowSample label="Your result (first rows)" rows={actual} />
    </div>
  );
}
