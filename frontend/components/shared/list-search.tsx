"use client";

import { useTransition } from "react";
import { Search } from "lucide-react";
import { debounce, parseAsInteger, parseAsString, useQueryStates } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { LIST_SEARCH_DEBOUNCE_MS, LIST_SEARCH_MAX } from "@/lib/constants";
import { cn } from "@/lib/utils";

interface ListSearchProps {
  label: string;
  param?: string;
  refresh?: boolean;
  className?: string;
}

export function ListSearch({ label, param = "q", refresh = true, className }: ListSearchProps) {
  const [pending, startTransition] = useTransition();
  const [{ value }, setQuery] = useQueryStates(
    { value: parseAsString.withDefault(""), page: parseAsInteger },
    { urlKeys: { value: param }, shallow: !refresh, startTransition },
  );

  return (
    <search aria-busy={pending} className={cn("relative w-full sm:w-72", className)}>
      <Search aria-hidden className="pointer-events-none absolute start-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
      <Input
        aria-label={label}
        className="ps-9"
        maxLength={LIST_SEARCH_MAX}
        placeholder={label}
        type="search"
        value={value}
        onChange={(e) =>
          void setQuery(
            { value: e.target.value || null, page: null },
            e.target.value ? { limitUrlUpdates: debounce(LIST_SEARCH_DEBOUNCE_MS) } : undefined,
          )
        }
      />
    </search>
  );
}
