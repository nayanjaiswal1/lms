import { nullIfMissing } from "@/lib/server/api";
import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { getPublicPathAnon } from "@/lib/server/paths-public";
import { getPresenceStats } from "@/lib/server/presence";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { getBuddyProgress, getDailyLog, getPathBuddies, getPathItems, getPathPreferences, getUserPaths, type PathPreferences } from "@/lib/server/paths";
import { getPathMistakes } from "@/lib/server/mistakes";
import { PathDetail } from "@/components/paths/path-detail";

const NO_BUDDIES = { buddies: [], link: { enabled: false } };

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  if (await getCurrentUser()) return { title: "Paths" };
  const { slug } = await params;
  const pub = await getPublicPathAnon(slug).catch(() => null);
  if (!pub) return { title: "Paths" };
  const { name, description } = pub.path;
  return { title: name, description: description ?? undefined, openGraph: { type: "website", title: name, description: description ?? undefined } };
}

const ORIGIN = process.env.NEXT_PUBLIC_APP_URL ?? "http://localhost:3002";

// One page for everyone: signed out, signed in but not tracking, and tracking all see the same layout (PathDetail).
// Layout, grouping and filters live in the URL (read in the browser), so this page only decides who the viewer is.
export default async function PathDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  return <ViewerSwitch anonymous={<GuestPathPage slug={slug} />} member={<MemberPathPage slug={slug} />} />;
}

// Signed out: a public path, local progress, community stats. Anything not public keeps the login wall.
async function GuestPathPage({ slug }: { slug: string }) {
  const pub = await getPublicPathAnon(slug).catch(() => null);
  if (!pub) redirect(`${ROUTES.LOGIN}?next=${encodeURIComponent(ROUTES.learningPath(slug))}`);
  const stats = await getPresenceStats("path", slug);
  return <PathDetail access="guest" dismissedNotices={[]} intervals={[]} items={pub.items} origin={ORIGIN} path={pub.path} saved={null} stats={stats} />;
}

async function MemberPathPage({ slug }: { slug: string }) {
  // Parallel: items don't depend on the path list. A slug the user can't read makes getPathItems fail, swallowed
  // here so notFound() still wins.
  const [userPaths, itemsResponse, saved] = await Promise.all([
    getUserPaths(),
    getPathItems(slug).catch(nullIfMissing),
    getPathPreferences().catch((): PathPreferences => ({ view: null, group_by: null, index_view: null, show_buddies: null, dismissed_notices: [] })),
  ]);
  if (!itemsResponse) notFound();
  const { path, items, revision_intervals } = itemsResponse;
  const mine = userPaths.find((p) => p.slug === slug);
  // A private list opened from a shared link: subscribe first.
  if (!mine && !path.is_public) redirect(ROUTES.pathJoin(slug));
  if (!mine) {
    // Public but not tracked: anyone may look around without starting it.
    const stats = await getPresenceStats("path", slug);
    return <PathDetail access="viewer" dismissedNotices={saved.dismissed_notices} intervals={[]} items={items} origin={ORIGIN} path={path} saved={null} stats={stats} />;
  }
  // the mistakes need practice access: without it the notes view just shows none
  const [dailyLog, buddyData, mistakes] = await Promise.all([
    getDailyLog(path.id).catch(() => ""),
    getPathBuddies(path.id).catch(() => NO_BUDDIES),
    getPathMistakes(path.id).catch(() => []),
  ]);
  const { buddies, link } = buddyData;
  const buddyProgress = buddies.some((b) => b.status === "accepted") ? await getBuddyProgress(path.id).catch(() => []) : [];
  return (
    <PathDetail
      access={mine.role === "owner" ? "owner" : "subscriber"}
      buddies={buddies}
      buddyLink={link}
      buddyProgress={buddyProgress}
      dailyLog={dailyLog}
      mistakes={mistakes}
      dismissedNotices={saved.dismissed_notices}
      intervals={revision_intervals}
      items={items}
      origin={ORIGIN}
      path={path}
      saved={saved}
      stats={null}
    />
  );
}
