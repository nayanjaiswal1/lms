import type { Metadata } from "next";
import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PublicPathsCatalog } from "@/components/paths/public-paths-catalog";
import { MyPaths } from "@/components/paths/my-paths";

export const metadata: Metadata = { title: "Paths" };

// Old `?kind=` links: the kind is a path segment now.
const LEGACY_KIND_ROUTES: Record<string, string> = { list: ROUTES.PATHS_LISTS, roadmap: ROUTES.ROADMAPS };

type SearchParams = Promise<{ kind?: string; layout?: string; discover?: string }>;

// One address for everyone: signed out sees the public catalogue.
export default async function PathsPage({ searchParams }: { searchParams: SearchParams }) {
  const { kind } = await searchParams;
  const legacy = kind ? LEGACY_KIND_ROUTES[kind] : undefined;
  if (legacy) redirect(legacy);
  return <ViewerSwitch anonymous={<PublicPathsCatalog />} member={<Member searchParams={searchParams} />} />;
}

async function Member({ searchParams }: { searchParams: SearchParams }) {
  const { layout, discover } = await searchParams;
  return <MyPaths discover={discover} kind="all" layout={layout} />;
}
