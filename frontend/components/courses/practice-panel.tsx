interface PracticePanelProps {
  header: React.ReactNode;
  children: React.ReactNode;
}

/** One rounded card of the workspace, with LeetCode's slim header strip. */
export function PracticePanel({ header, children }: PracticePanelProps) {
  return (
    <section className="flex h-full min-h-0 flex-col overflow-hidden rounded-lg border border-border bg-card">
      <div className="flex h-9 shrink-0 items-center gap-1 overflow-x-auto bg-muted/50 px-1.5">{header}</div>
      {children}
    </section>
  );
}
