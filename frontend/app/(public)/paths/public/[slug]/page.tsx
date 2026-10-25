import { notFound } from "next/navigation";
import { RoadmapDetail } from "@/components/paths/roadmap-detail";
import { getPublicRoadmapAnon } from "@/lib/server/paths-public";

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

  return <RoadmapDetail intervals={[]} items={roadmap.items} mode="anon" path={roadmap.path} />;
}
