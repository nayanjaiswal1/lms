import type { ReactNode } from "react";
import { getI18n } from "@/lib/server/i18n";

interface DashboardHeroProps {
  firstName: string;
  subtitle: string;
  roleLabel?: string;
  children?: ReactNode;
}

export async function DashboardHero({ firstName, subtitle, roleLabel, children }: DashboardHeroProps) {
  const { t } = await getI18n();
  return (
    <header className="mb-6 grid gap-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-start">
      <div className="flex min-w-0 flex-col gap-1">
        {roleLabel && <span className="text-xs font-semibold uppercase tracking-wider text-primary">{roleLabel}</span>}
        <h1 className="page-title truncate">{t("Welcome back, {name}", { name: firstName })}</h1>
        <p className="page-description">{subtitle}</p>
      </div>
      {children && <div className="flex gap-2">{children}</div>}
    </header>
  );
}
