import { notFound } from "next/navigation";
import { RoadmapDetail } from "@/components/paths/roadmap-detail";
import { getPublicRoadmapAnon } from "@/lib/server/paths-public";
import { getPresenceStats } from "@/lib/server/presence";

// Community stats are baked into the page and refreshed at most every 10 minutes: the browser makes no stats request.
export const revalidate = 600;

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const roadmap = await getPublicRoadmapAnon(slug).catch(() => null);
  return { title: roadmap?.path.name ?? "Roadmap" };
}

export default async function PublicRoadmapDetailPage({ params }: Props) {
  const { slug } = await params;
  const roadmap = await getPublicRoadmapAnon(slug).catch(() => null);
  // Only public roadmaps are served anonymously; anything else (a plain path, a private roadmap) is a 404.
  if (!roadmap || roadmap.path.kind !== "roadmap") notFound();

  const stats = await getPresenceStats("path", slug);
  const origin = process.env.NEXT_PUBLIC_APP_URL ?? "http://localhost:3002";

  return <RoadmapDetail intervals={[]} items={roadmap.items} mode="anon" origin={origin} path={roadmap.path} stats={stats} />;
}
