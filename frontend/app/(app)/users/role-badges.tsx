"use client";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { roleIcon } from "@/lib/auth/role-icons";
import { humanizeKey } from "@/lib/humanize";

const MAX_SHOWN = 3;

interface Props {
  roleNames: string[];
}

export function RoleBadges({ roleNames }: Props) {
  const extra = roleNames.slice(MAX_SHOWN).map(humanizeKey).join(", ");
  return (
    <>
      {roleNames.slice(0, MAX_SHOWN).map((name) => {
        const Icon = roleIcon(name);
        return (
          <Badge className="badge-muted" key={name} variant="outline">
            <Icon aria-hidden className="h-3.5 w-3.5" />
            {humanizeKey(name)}
          </Badge>
        );
      })}
      {extra && (
        <span className="text-xs text-muted-foreground" title={extra}>
          +{roleNames.length - MAX_SHOWN}
          <span className="sr-only"> {extra}</span>
        </span>
      )}
    </>
  );
}
