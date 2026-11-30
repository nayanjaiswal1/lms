import { InterviewTabs } from "@/components/interview/interview-tabs";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";

// Server wrapper: shows the tabs the caller's permission codes and features allow.
export async function InterviewHubTabs() {
  const [held, { entitlements }] = await Promise.all([getMyPermissions(), getFeatureConfig()]);
  const canPractise = held.includes(PERMISSIONS.PRACTICE.USE) && entitlements.includes(FEATURES.PRACTICE_AI);
  const allowed = [
    ...(canPractise ? (["practice"] as const) : []),
    ...(held.includes(PERMISSIONS.CONTENT.INTERVIEW_EXP) ? (["experiences"] as const) : []),
  ];
  return <InterviewTabs allowed={allowed} />;
}
