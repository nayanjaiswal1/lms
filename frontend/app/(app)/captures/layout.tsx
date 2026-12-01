import { FEATURES } from "@/lib/features";
import { requireAccess } from "@/lib/server/features";

export default async function CapturesLayout({ children }: { children: React.ReactNode }) {
  await requireAccess(FEATURES.CAPTURES);
  return children;
}
