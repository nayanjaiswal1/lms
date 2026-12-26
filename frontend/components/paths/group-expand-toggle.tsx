"use client";

import { ChevronsDownUp, ChevronsUpDown } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useGroupExpandSignal } from "@/components/paths/group-expand-context";
import { useI18n } from "@/lib/i18n/context";

export function GroupExpandToggle() {
  const { t } = useI18n();
  const { expandAll, collapseAll } = useGroupExpandSignal();

  return (
    <div className="inline-flex items-center">
      <Button className="text-muted-foreground" size="sm" type="button" variant="ghost" onClick={expandAll}>
        <ChevronsUpDown aria-hidden className="h-4 w-4" />
        {t("Expand all")}
      </Button>
      <Button className="text-muted-foreground" size="sm" type="button" variant="ghost" onClick={collapseAll}>
        <ChevronsDownUp aria-hidden className="h-4 w-4" />
        {t("Collapse all")}
      </Button>
    </div>
  );
}
