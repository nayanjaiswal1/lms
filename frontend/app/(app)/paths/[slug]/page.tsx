import { nullIfMissing } from "@/lib/server/api";
import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { getPublicPathAnon } from "@/lib/server/paths-public";
import { getPresenceStats } from "@/lib/server/presence";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { getBuddyProgress, getDailyLog, getPathBuddies, getPathCohort, getPathItems, getPathPreferences, getUserPaths, type PathPreferences } from "@/lib/server/paths";
import { getPlacement } from "@/lib/adaptive/server";
import { PlacementPanel } from "@/components/paths/placement-panel";
import { getPathMistakes } from "@/lib/server/mistakes";
import { PathDetail } from "@/components/paths/path-detail";

const NO_BUDDIES = { buddies: [], link: { enabled: false } };

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  if (await getCurrentUser()) {
    const own = await getPathItems(slug).catch(() => null);
    return { title: own?.path.name ?? "Path" };
  }
  const pub = await getPublicPathAnon(slug).catch(() => null);
  if (!pub) return { title: "Page not found" };
  const { name, description } = pub.path;
  return { title: name, description: description ?? undefined, openGraph: { type: "website", title: name, description: description ?? undefined } };
}

const ORIGIN = process.env.NEXT_PUBLIC_APP_URL ?? "http://localhost:3002";

export default async function PathDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  return <ViewerSwitch anonymous={<GuestPathPage slug={slug} />} member={<MemberPathPage slug={slug} />} />;
}

async function GuestPathPage({ slug }: { slug: string }) {
  const pub = await getPublicPathAnon(slug).catch(() => null);
  if (!pub) notFound();
  const stats = await getPresenceStats("path", slug);
  return <PathDetail access="guest" dismissedNotices={[]} intervals={[]} items={pub.items} origin={ORIGIN} path={pub.path} saved={null} stats={stats} />;
}

async function MemberPathPage({ slug }: { slug: string }) {
  const [userPaths, itemsResponse, saved] = await Promise.all([
    getUserPaths(),
    getPathItems(slug).catch(nullIfMissing),
    getPathPreferences().catch((): PathPreferences => ({ view: null, group_by: null, index_view: null, show_buddies: null, dismissed_notices: [] })),
  ]);
  if (!itemsResponse) notFound();
  const { path, items, revision_intervals } = itemsResponse;
  const mine = userPaths.find((p) => p.slug === slug);
  if (!mine && !path.is_public) redirect(ROUTES.pathJoin(slug));
  if (!mine) {
    const stats = await getPresenceStats("path", slug);
    return <PathDetail access="viewer" dismissedNotices={saved.dismissed_notices} intervals={[]} items={items} origin={ORIGIN} path={path} saved={null} stats={stats} />;
  }
  const [dailyLog, buddyData, mistakes, placement, cohort] = await Promise.all([
    getDailyLog(path.id).catch(() => ""),
    getPathBuddies(path.id).catch(() => NO_BUDDIES),
    getPathMistakes(path.id).catch(() => []),
    getPlacement(path.id).catch(() => null),
    getPathCohort(path.id).catch(() => null),
  ]);
  const { buddies, link } = buddyData;
  const buddyProgress = buddies.some((b) => b.status === "accepted") ? await getBuddyProgress(path.id).catch(() => []) : [];
  return (
    <PathDetail
      placement={placement && <PlacementPanel pathId={path.id} status={placement} />}
      access={mine.role === "owner" ? "owner" : "subscriber"}
      buddies={buddies}
      buddyLink={link}
      buddyProgress={buddyProgress}
      dailyLog={dailyLog}
      cohort={cohort}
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
