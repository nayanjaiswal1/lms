"use client";

import { createContext, useContext, useState, type ReactNode } from "react";

interface ModuleGateContextValue {
  requiredIds: string[];
  passedIds: Set<string>;
  markPassed: (questionId: string) => void;
  labRequired: boolean;
  labCompleted: boolean;
}

const ModuleGateContext = createContext<ModuleGateContextValue | null>(null);

export function useModuleGate(): ModuleGateContextValue {
  const ctx = useContext(ModuleGateContext);
  if (!ctx) throw new Error("useModuleGate must be used within ModuleGateProvider");
  return ctx;
}

interface ModuleGateProviderProps {
  requiredIds: string[];
  initialPassedIds: string[];
  labRequired?: boolean;
  labCompleted?: boolean;
  children: ReactNode;
}

export function ModuleGateProvider({
  requiredIds,
  initialPassedIds,
  labRequired = false,
  labCompleted = false,
  children,
}: ModuleGateProviderProps) {
  const [passedIds, setPassedIds] = useState<Set<string>>(() => new Set(initialPassedIds));

  const markPassed = (questionId: string) => {
    setPassedIds((prev) => {
      if (prev.has(questionId)) return prev;
      const next = new Set(prev);
      next.add(questionId);
      return next;
    });
  };

  return (
    <ModuleGateContext.Provider value={{ requiredIds, passedIds, markPassed, labRequired, labCompleted }}>
      {children}
    </ModuleGateContext.Provider>
  );
}
