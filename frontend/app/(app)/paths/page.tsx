import type { Metadata } from "next";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PublicPathsCatalog } from "@/components/paths/public-paths-catalog";
import { BuddyGuestInvite } from "@/components/paths/buddy-guest-invite";
import { BuddyJoinDialog } from "@/components/paths/buddy-join-dialog";
import { MyPaths } from "@/components/paths/my-paths";
import { BUDDY_COPY } from "@/lib/constants";
import { peekBuddyLinkAction, previewBuddyLinkAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Paths" };

type SearchParams = Promise<{ layout?: string; discover?: string; buddyToken?: string }>;

export default async function PathsPage({ searchParams }: { searchParams: SearchParams }) {
  return <ViewerSwitch anonymous={<Anonymous searchParams={searchParams} />} member={<Member searchParams={searchParams} />} />;
}

async function Anonymous({ searchParams }: { searchParams: SearchParams }) {
  const { buddyToken } = await searchParams;
  const peek = buddyToken ? await peekBuddyLinkAction(buddyToken) : null;
  return (
    <>
      {buddyToken && peek?.ok && peek.data && <BuddyGuestInvite invite={peek.data} loginHref={`${ROUTES.LOGIN}?next=${encodeURIComponent(`${ROUTES.PATHS}?buddyToken=${encodeURIComponent(buddyToken)}`)}`} />}
      <PublicPathsCatalog />
    </>
  );
}

async function Member({ searchParams }: { searchParams: SearchParams }) {
  const { layout, discover, buddyToken } = await searchParams;
  const preview = buddyToken ? await previewBuddyLinkAction(buddyToken) : null;
  return (
    <>
      {buddyToken && preview?.ok && preview.data && <BuddyJoinDialog preview={preview.data} token={buddyToken} />}
      {preview && !preview.ok && (
        <p className="page-container text-sm text-destructive" role="alert">
          {BUDDY_COPY.tokenInvalid}
        </p>
      )}
      <MyPaths discover={discover} layout={layout} />
    </>
  );
}
