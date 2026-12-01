interface PracticeSettingRowProps {
  label: string;
  children: React.ReactNode;
}

export function PracticeSettingRow({ label, children }: PracticeSettingRowProps) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <span className="text-sm font-medium">{label}</span>
      {children}
    </div>
  );
}
