import { FEATURES } from "@/lib/features";
import { requireAccess } from "@/lib/server/features";

export default async function InterviewExpLayout({ children }: { children: React.ReactNode }) {
  await requireAccess(FEATURES.INTERVIEW_EXP);
  return children;
}
