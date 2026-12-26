"use client";

import { useRouter, usePathname } from "next/navigation";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import type { LeaderboardScope } from "@/components/rewards/scope-tabs";
import { useI18n } from "@/lib/i18n/context";

interface ScopeOption {
  scope: LeaderboardScope;
  label: string;
  scopeId?: string;
}

interface ScopeSelectProps {
  options: ScopeOption[];
  activeScope: LeaderboardScope;
  activeScopeId?: string;
}

const keyOf = (o: { scope: string; scopeId?: string }) => `${o.scope}:${o.scopeId ?? ""}`;

export function ScopeSelect({ options, activeScope, activeScopeId }: ScopeSelectProps) {
  const { t } = useI18n();
  const router = useRouter();
  const pathname = usePathname();

  function handleChange(key: string) {
    const option = options.find((o) => keyOf(o) === key);
    if (!option) return;
    const params = new URLSearchParams({ scope: option.scope });
    if (option.scopeId) params.set("scope_id", option.scopeId);
    router.push(`${pathname}?${params.toString()}`);
  }

  return (
    <Select value={keyOf({ scope: activeScope, scopeId: activeScopeId })} onValueChange={handleChange}>
      <SelectTrigger aria-label={t("Leaderboard scope")} className="h-9 rounded-lg border-0 bg-muted/50 px-3 font-medium hover:bg-muted">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {options.map((o) => (
          <SelectItem key={keyOf(o)} value={keyOf(o)}>{o.label}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
