"use client";

import { createContext, useContext } from "react";
import { ORG_TYPE } from "@/lib/constants";
import { resolveTerminology, type Terminology } from "@/lib/terminology";

const TerminologyContext = createContext<Terminology>(resolveTerminology(null));
const TutorOrgContext = createContext(false);

interface TerminologyProviderProps {
  orgType:  string | null;
  children: React.ReactNode;
}

export function TerminologyProvider({ orgType, children }: TerminologyProviderProps) {
  return (
    <TerminologyContext.Provider value={resolveTerminology(orgType)}>
      <TutorOrgContext.Provider value={orgType === ORG_TYPE.TUTOR}>{children}</TutorOrgContext.Provider>
    </TerminologyContext.Provider>
  );
}

export function useTerminology(): Terminology {
  return useContext(TerminologyContext);
}

export function useIsTutorOrg(): boolean {
  return useContext(TutorOrgContext);
}
