import type { Metadata } from "next";
import { KindPathsPage, type KindPathsSearchParams } from "@/components/paths/kind-paths-page";

export const metadata: Metadata = { title: "Paths: Roadmaps" };

export default function Page({ searchParams }: { searchParams: KindPathsSearchParams }) {
  return <KindPathsPage kind="roadmap" searchParams={searchParams} />;
}
