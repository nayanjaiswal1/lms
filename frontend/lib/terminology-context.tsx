"use client";

import { createContext, useContext } from "react";
import { resolveTerminology, type Terminology } from "@/lib/terminology";

const TerminologyContext = createContext<Terminology>(resolveTerminology(null));

interface TerminologyProviderProps {
  orgType:  string | null;
  children: React.ReactNode;
}

export function TerminologyProvider({ orgType, children }: TerminologyProviderProps) {
  return (
    <TerminologyContext.Provider value={resolveTerminology(orgType)}>
      {children}
    </TerminologyContext.Provider>
  );
}

export function useTerminology(): Terminology {
  return useContext(TerminologyContext);
}
