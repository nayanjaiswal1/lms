"use client";

import { createContext, useContext } from "react";
import { type Feature, type LockedFeatureInfo } from "@/lib/features";

interface FeatureFlagContextValue {
  orgFeatures:  Set<Feature>;
  entitlements: Set<Feature>;
  lockedInfo:   Partial<Record<Feature, LockedFeatureInfo>>;
}

const FeatureFlagContext = createContext<FeatureFlagContextValue>({
  orgFeatures:  new Set(),
  entitlements: new Set(),
  lockedInfo:   {},
});

interface FeatureFlagProviderProps {
  orgFeatures:  Feature[];
  entitlements: Feature[];
  lockedInfo:   Partial<Record<Feature, LockedFeatureInfo>>;
  children:     React.ReactNode;
}

export function FeatureFlagProvider({
  orgFeatures,
  entitlements,
  lockedInfo,
  children,
}: FeatureFlagProviderProps) {
  return (
    <FeatureFlagContext.Provider
      value={{
        orgFeatures:  new Set(orgFeatures),
        entitlements: new Set(entitlements),
        lockedInfo,
      }}
    >
      {children}
    </FeatureFlagContext.Provider>
  );
}

export function useIsOrgFeatureEnabled(feature: Feature): boolean {
  return useContext(FeatureFlagContext).orgFeatures.has(feature);
}

export function useIsEntitled(feature: Feature): boolean {
  return useContext(FeatureFlagContext).entitlements.has(feature);
}

export function useLockedInfo(feature: Feature): LockedFeatureInfo | undefined {
  return useContext(FeatureFlagContext).lockedInfo[feature];
}

export function useFeatureFlags() {
  return useContext(FeatureFlagContext);
}
