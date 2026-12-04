"use client";

import { parseAsString, useQueryState } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";

export function UserSearch() {
  const [search, setSearch] = useQueryState(
    "search",
    parseAsString.withDefault("").withOptions({ shallow: false, throttleMs: 400 }),
  );

  return (
    <Input
      aria-label="Search students"
      className="w-full sm:w-80"
      onChange={(e) => void setSearch(e.target.value || null)}
      placeholder="Search by name or email"
      type="search"
      value={search}
    />
  );
}
