interface PracticeFieldProps {
  label: string;
  text: string;
}

export function PracticeField({ label, text }: PracticeFieldProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <p className="text-sm text-muted-foreground">{label} =</p>
      <pre className="overflow-x-auto whitespace-pre-wrap break-all rounded-lg bg-muted px-3 py-2.5 font-mono text-sm text-foreground">{text}</pre>
    </div>
  );
}
