"use client";

import { createContext, useContext, type ReactNode } from "react";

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
