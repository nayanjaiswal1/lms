"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useSwitchRole, type MyRolesState } from "@/components/layout/role-switcher";
import { humanizeKey } from "@/lib/humanize";
import { useI18n } from "@/lib/i18n/context";

export function ActingAsChip({ state }: { state: MyRolesState }) {
  const { t, rich } = useI18n();
  const { pending, reset } = useSwitchRole(state);
  const active = state.roles?.find((r) => r.active);
  if (!active) return null;

  return (
    <span className="inline-flex min-w-0 items-center gap-1 rounded-full border border-border bg-muted px-2.5 py-0.5 text-xs text-muted-foreground">
      <span className="truncate">
        {rich("Viewing as {role}", { role: <span className="font-medium text-foreground" key="role">{humanizeKey(active.name)}</span> })}
      </span>
      <span aria-hidden>·</span>
      <Button className="h-auto p-0 text-xs" disabled={pending} size="sm" variant="link" onClick={reset}>
        {t("Reset")}
      </Button>
    </span>
  );
}
