import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";

interface PracticeNumberSelectProps {
  label: string;
  value: number;
  options: readonly number[];
  unit: string;
  onChange: (value: number) => void;
}

export function PracticeNumberSelect({ label, value, options, unit, onChange }: PracticeNumberSelectProps) {
  return (
    <Select value={String(value)} onValueChange={(v) => onChange(Number(v))}>
      <SelectTrigger aria-label={label} className="w-36">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {options.map((o) => (
          <SelectItem key={o} value={String(o)}>{o} {unit}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
