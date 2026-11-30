import { FEATURES } from "@/lib/features";
import { requireAccess } from "@/lib/server/features";

export default async function PracticeLayout({ children }: { children: React.ReactNode }) {
  await requireAccess(FEATURES.PRACTICE_AI);
  return children;
}
