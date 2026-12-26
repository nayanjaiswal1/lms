"use client";

import { parseAsInteger, useQueryState } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useI18n } from "@/lib/i18n/context";

interface LoadMoreButtonProps {
  hasMore: boolean;
  defaultLimit: number;
  step: number;
  max: number;
  param?: string;
}

export function LoadMoreButton({ hasMore, defaultLimit, step, max, param = "limit" }: LoadMoreButtonProps) {
  const { t } = useI18n();
  const [limit, setLimit] = useQueryState(
    param,
    parseAsInteger.withDefault(defaultLimit).withOptions({ shallow: false }),
  );

  if (!hasMore || limit >= max) return null;

  return (
    <div className="flex justify-center pt-4">
      <Button variant="outline" onClick={() => void setLimit(Math.min(limit + step, max))}>
        {t("Load more")}
      </Button>
    </div>
  );
}
