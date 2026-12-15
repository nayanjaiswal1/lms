import { FEATURES } from "@/lib/features";
import { requireAccess } from "@/lib/server/features";

export default async function InterviewPrepLayout({ children }: { children: React.ReactNode }) {
  await requireAccess(FEATURES.INTERVIEW_PREP);
  await requireAccess(FEATURES.PRACTICE_AI);
  return children;
}
