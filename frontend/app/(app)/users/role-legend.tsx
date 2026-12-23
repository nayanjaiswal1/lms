"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Info } from "lucide-react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import { ROLE_ICONS } from "@/app/(app)/users/role-badges";
import { humanizeKey } from "@/lib/humanize";

export function RoleLegend() {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Button aria-label="Role icon legend" className="text-muted-foreground hover:text-foreground" type="button" variant="unstyled">
          <Info aria-hidden className="h-3 w-3" />
        </Button>
      </TooltipTrigger>
      <TooltipContent align="start" className="flex flex-col gap-1.5">
        {Object.entries(ROLE_ICONS).map(([name, Icon]) => (
          <div className="flex items-center gap-2" key={name}>
            <Icon aria-hidden className="h-3.5 w-3.5" />
            {humanizeKey(name)}
          </div>
        ))}
      </TooltipContent>
    </Tooltip>
  );
}
