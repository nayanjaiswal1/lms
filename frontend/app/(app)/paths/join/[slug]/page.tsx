import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { ListChecks } from "lucide-react";

import ROUTES from "@/lib/routes";
import { getPathItems, getPathPreview } from "@/lib/server/paths";
import { JoinPathButton } from "@/components/paths/join-path-button";
import { Breadcrumb } from "@/components/shared/breadcrumb";

export const metadata: Metadata = { title: "Join a path" };

export default async function JoinPathPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const preview = await getPathPreview(slug);

  if (preview.is_subscribed) redirect(ROUTES.learningPath(slug));
  const { items } = await getPathItems(slug);

  return (
    <main className="page-container-sm">
      <Breadcrumb items={[{ label: "Paths", href: ROUTES.PATHS }, { label: "Join" }]} />
      <div className="card-base flex flex-col items-center gap-3 p-8 text-center">
        <ListChecks aria-hidden className="h-10 w-10 text-primary" />
        <h1 className="page-title">{preview.name}</h1>
        {preview.description && <p className="text-sm text-muted-foreground">{preview.description}</p>}
        <p className="text-xs text-muted-foreground">
          {preview.item_count} question{preview.item_count === 1 ? "" : "s"}
        </p>
        <JoinPathButton pathId={preview.id} title={preview.name} refs={items.map((i) => i.topic_tag)} slug={slug} />
        <Link className="text-sm text-muted-foreground hover:text-foreground" href={ROUTES.PATHS}>
          Not now — back to my paths
        </Link>
      </div>
    </main>
  );
}
