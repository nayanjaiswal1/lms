import type { Metadata } from "next";
import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";
import { MyPaths } from "@/components/paths/my-paths";

export const metadata: Metadata = { title: "Paths" };

// Old `?kind=` links: the kind is a path segment now.
const LEGACY_KIND_ROUTES: Record<string, string> = { list: ROUTES.PATHS_LISTS, roadmap: ROUTES.ROADMAPS };

export default async function PathsPage({ searchParams }: { searchParams: Promise<{ kind?: string }> }) {
  const { kind } = await searchParams;
  const legacy = kind ? LEGACY_KIND_ROUTES[kind] : undefined;
  if (legacy) redirect(legacy);
  return <MyPaths kind="all" />;
}
