import { WeakSpotList } from "@/app/(app)/learning/_components/weak-spot-list";
import { ACCESS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import type { WeakSpotView } from "@/lib/server/mistakes";

export type LearningSearchParams = Promise<{ offset?: string }>;

/** Shared body of the three /learning tabs; each page only names its view. */
export async function ViewPage({ view, basePath, searchParams }: { view: WeakSpotView; basePath: string; searchParams: LearningSearchParams }) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  const parsed = Number.parseInt((await searchParams).offset ?? "0", 10);
  return <WeakSpotList basePath={basePath} offset={Number.isFinite(parsed) && parsed > 0 ? parsed : 0} view={view} />;
}
