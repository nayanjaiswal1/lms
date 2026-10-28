import { InterviewTabs } from "@/components/interview/interview-tabs";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";

// Server wrapper: shows the tabs the caller's permission codes allow.
export async function InterviewHubTabs() {
  const held = await getMyPermissions();
  const allowed = [
    ...(held.includes(PERMISSIONS.PRACTICE.USE) ? (["practice"] as const) : []),
    ...(held.includes(PERMISSIONS.CONTENT.INTERVIEW_EXP) ? (["experiences"] as const) : []),
  ];
  return <InterviewTabs allowed={allowed} />;
}
