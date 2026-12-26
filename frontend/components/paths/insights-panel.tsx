import type { ReactNode } from "react";

interface InsightsPanelProps {
  title: string;
  caption: string;
  children: ReactNode;
}

export function InsightsPanel({ title, caption, children }: InsightsPanelProps) {
  return (
    <section className="card-base flex flex-col gap-4">
      <div className="flex flex-col gap-0.5">
        <h3 className="subsection-title">{title}</h3>
        <p className="text-xs text-muted-foreground">{caption}</p>
      </div>
      {children}
    </section>
  );
}
