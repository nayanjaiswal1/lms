import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PublicPathsCatalog } from "@/components/paths/public-paths-catalog";
import { MyPaths } from "@/components/paths/my-paths";
import { BUDDY_COPY } from "@/lib/constants";
import { acceptBuddyTokenAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";
import { getUserPaths } from "@/lib/server/paths";

export const metadata: Metadata = { title: "Paths" };

type SearchParams = Promise<{ layout?: string; discover?: string; buddyToken?: string }>;

// One address for everyone: signed out sees the public catalogue.
export default async function PathsPage({ searchParams }: { searchParams: SearchParams }) {
  return <ViewerSwitch anonymous={<PublicPathsCatalog />} member={<Member searchParams={searchParams} />} />;
}

async function Member({ searchParams }: { searchParams: SearchParams }) {
  const { layout, discover, buddyToken } = await searchParams;
  // an invite link lands here: redeem it, then open the path
  const accepted = buddyToken ? await acceptBuddyTokenAction(buddyToken) : null;
  if (accepted?.ok && accepted.data) {
    // accepting also subscribes, so the path is in the caller's list
    const { path_id } = accepted.data;
    const slug = (await getUserPaths()).find((p) => p.id === path_id)?.slug;
    redirect(slug ? ROUTES.learningPath(slug) : ROUTES.PATHS);
  }
  return (
    <>
      {accepted && (
        <p className="page-container text-sm text-destructive" role="alert">
          {BUDDY_COPY.tokenInvalid}
        </p>
      )}
      <MyPaths discover={discover} kind="all" layout={layout} />
    </>
  );
}
