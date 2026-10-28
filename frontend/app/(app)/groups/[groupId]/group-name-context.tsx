"use client";

import { createContext, useContext, type ReactNode } from "react";

// Layout.tsx already fetches the group (name included) for the header,
// so this context threads that name down to the one deep page (tests/[testId])
// that needs it for its own breadcrumb, instead of re-fetching the group there.
const GroupNameContext = createContext<string | null>(null);

export function GroupNameProvider({ name, children }: { name: string; children: ReactNode }) {
  return <GroupNameContext.Provider value={name}>{children}</GroupNameContext.Provider>;
}

export function useGroupName(): string {
  const name = useContext(GroupNameContext);
  if (name === null) {
    throw new Error("useGroupName must be used within GroupNameProvider");
  }
  return name;
}
