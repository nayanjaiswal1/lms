"use client";

import { createContext, useContext } from "react";

export interface Branding {
  name: string;
  logoUrl: string | null;
}

const DEFAULT_BRANDING: Branding = { name: "MindForge", logoUrl: null };

const BrandingContext = createContext<Branding>(DEFAULT_BRANDING);

interface BrandingProviderProps {
  name: string | null;
  logoUrl: string | null;
  children: React.ReactNode;
}

export function BrandingProvider({ name, logoUrl, children }: BrandingProviderProps) {
  const value: Branding = { name: name || DEFAULT_BRANDING.name, logoUrl };
  return <BrandingContext.Provider value={value}>{children}</BrandingContext.Provider>;
}

export function useBranding(): Branding {
  return useContext(BrandingContext);
}
