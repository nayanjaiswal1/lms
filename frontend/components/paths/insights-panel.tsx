import type { ReactNode } from "react";

interface InsightsPanelProps {
  title: string;
  /** One line that states what the chart shows, so the answer is readable without the chart. */
  caption: string;
  children: ReactNode;
}

export function InsightsPanel({ title, caption, children }: InsightsPanelProps) {
  return (
    <section className="card-base flex flex-col gap-4 p-5">
      <div className="flex flex-col gap-0.5">
        <h3 className="text-sm font-semibold text-foreground">{title}</h3>
        <p className="text-xs text-muted-foreground">{caption}</p>
      </div>
      {children}
    </section>
  );
}
