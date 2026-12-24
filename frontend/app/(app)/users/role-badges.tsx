"use client";

import { roleIcon } from "@/lib/auth/role-icons";
import { humanizeKey } from "@/lib/humanize";

const MAX_SHOWN = 3;

interface Props {
  roleNames: string[];
}

export function RoleBadges({ roleNames }: Props) {
  if (roleNames.length === 0) {
    return null;
  }
  const names = roleNames.map(humanizeKey).join(", ");
  const extra = roleNames.length - MAX_SHOWN;

  return (
    <div className="flex items-center gap-1" title={names}>
      {roleNames.slice(0, MAX_SHOWN).map((name) => {
        const Icon = roleIcon(name);
        return (
          <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-muted" key={name}>
            <Icon aria-hidden className="h-3.5 w-3.5 text-muted-foreground" />
          </div>
        );
      })}
      {extra > 0 && (
        <span aria-hidden className="text-xs tabular-nums text-muted-foreground">
          +{extra}
        </span>
      )}
      <span className="sr-only">{names}</span>
    </div>
  );
}
