import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PublicPathsCatalog } from "@/components/paths/public-paths-catalog";
import { MyPaths } from "@/components/paths/my-paths";

export type KindPathsSearchParams = Promise<{ layout?: string; discover?: string }>;

interface KindPathsPageProps {
  kind: "list" | "roadmap";
  searchParams: KindPathsSearchParams;
}

/** The /paths tab for one kind. One address for everyone: signed out sees the public catalogue. */
export function KindPathsPage({ kind, searchParams }: KindPathsPageProps) {
  return <ViewerSwitch anonymous={<PublicPathsCatalog />} member={<Member kind={kind} searchParams={searchParams} />} />;
}

async function Member({ kind, searchParams }: KindPathsPageProps) {
  const { layout, discover } = await searchParams;
  return <MyPaths discover={discover} kind={kind} layout={layout} />;
}
