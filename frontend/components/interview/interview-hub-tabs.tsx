import { InterviewTabs } from "@/components/interview/interview-tabs";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";

export async function InterviewHubTabs() {
  const [held, { entitlements }] = await Promise.all([getMyPermissions(), getFeatureConfig()]);
  const canPractise = held.includes(PERMISSIONS.PRACTICE.USE) && entitlements.includes(FEATURES.PRACTICE_AI) && entitlements.includes(FEATURES.INTERVIEW_PREP);
  const allowed = [
    ...(canPractise ? (["practice"] as const) : []),
    ...(held.includes(PERMISSIONS.CONTENT.INTERVIEW_EXP) && entitlements.includes(FEATURES.INTERVIEW_EXP) ? (["experiences"] as const) : []),
  ];
  return <InterviewTabs allowed={allowed} />;
}
