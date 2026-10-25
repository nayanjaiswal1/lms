import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { ListChecks } from "lucide-react";

import ROUTES from "@/lib/routes";
import { getPathPreview } from "@/lib/server/paths";
import { joinPathAction } from "@/lib/paths/actions";
import { Button } from "@/components/ui/button";
import { Breadcrumb } from "@/components/shared/breadcrumb";

export const metadata: Metadata = { title: "Join a path" };

interface JoinPathPageProps {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ error?: string }>;
}

export default async function JoinPathPage({ params, searchParams }: JoinPathPageProps) {
  const { slug } = await params;
  const { error } = await searchParams;
  const preview = await getPathPreview(slug);

  if (preview.is_subscribed) redirect(ROUTES.learningPath(slug));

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
        {error && <p className="text-sm text-destructive">Couldn&apos;t join this path. Please try again.</p>}
        <form action={joinPathAction.bind(null, preview.id, slug)}>
          <Button type="submit">Subscribe &amp; open</Button>
        </form>
        <Link className="text-sm text-muted-foreground hover:text-foreground" href={ROUTES.PATHS}>
          Not now — back to my paths
        </Link>
      </div>
    </main>
  );
}
