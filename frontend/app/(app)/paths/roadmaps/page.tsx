import type { Metadata } from "next";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PublicPathsCatalog } from "@/components/paths/public-paths-catalog";
import { MyPaths } from "@/components/paths/my-paths";

export const metadata: Metadata = { title: "Paths: Roadmaps" };

type SearchParams = Promise<{ layout?: string; discover?: string }>;

// One address for everyone: signed out sees the public catalogue.
export default function Page({ searchParams }: { searchParams: SearchParams }) {
  return <ViewerSwitch anonymous={<PublicPathsCatalog />} member={<Member searchParams={searchParams} />} />;
}

async function Member({ searchParams }: { searchParams: SearchParams }) {
  const { layout, discover } = await searchParams;
  return <MyPaths discover={discover} kind="roadmap" layout={layout} />;
}
