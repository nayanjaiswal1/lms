import type { ReactNode } from "react";

interface DashboardHeroProps {
  firstName: string;
  /** Persona-specific one-liner under the greeting. */
  subtitle: string;
  /** Persona label chip, e.g. "Teach". */
  roleLabel: string;
  /** Right-hand quick actions. */
  children?: ReactNode;
}

// Single greeting banner for every role dashboard, so tone and spacing can't drift.
export function DashboardHero({ firstName, subtitle, roleLabel, children }: DashboardHeroProps) {
  return (
    <header className="mb-6 flex flex-col gap-4 sm:flex-row sm:items-stretch sm:justify-between">
      <div className="flex min-w-0 flex-col justify-center gap-1">
        <span className="text-xs font-semibold uppercase tracking-wider text-primary">{roleLabel}</span>
        <h1 className="page-title truncate">Welcome back, {firstName}</h1>
        <p className="page-description">{subtitle}</p>
      </div>
      {children && <div className="flex gap-2 sm:shrink-0">{children}</div>}
    </header>
  );
}
