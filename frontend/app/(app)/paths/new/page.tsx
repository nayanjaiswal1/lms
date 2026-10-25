import type { Metadata } from "next";
import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";
import { NewPath } from "@/components/paths/new-path";

export const metadata: Metadata = { title: "Create a path" };

export default async function NewPathPage({ searchParams }: { searchParams: Promise<{ kind?: string }> }) {
  const { kind } = await searchParams;
  // Old `?kind=roadmap` links: the kind is a path segment now.
  if (kind === "roadmap") redirect(ROUTES.ROADMAP_NEW);
  return <NewPath isRoadmap={false} />;
}
