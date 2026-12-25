"use client";

import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { useI18n } from "@/lib/i18n/context";

export function PageSkeleton() {
  const { t } = useI18n();
  return (
    <output aria-label={t("Loading page")} className="page-container flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <Skeleton className="h-8 w-64 max-w-full" />
        <Skeleton className="h-5 w-96 max-w-full" />
      </div>
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
        <Skeleton className="h-32" />
        <Skeleton className="h-32" />
        <Skeleton className="h-32" />
      </div>
      <Skeleton className="h-64" />
    </output>
  );
}
